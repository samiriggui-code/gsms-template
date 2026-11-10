package sharepoint

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"sort"
	"strings"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

// checkpointEvery bounds how many cursor mutations may be lost on a crash.
const checkpointEvery = 50

// syncRun holds the state of one FetchStream / FetchFullStream execution.
type syncRun struct {
	ctx     context.Context
	client  *client
	h       datasource.StreamHandler
	cur     cursor
	driveID string
	// label is frozen in the cursor on the first run so folder names stay
	// stable when the library or its site is renamed.
	label string
	limit int64
	// seen records every supported file listed this run; anything known to
	// the cursor but not seen is a deletion candidate.
	seen    map[string]bool
	unsaved int
}

func (c *Connector) runSync(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
	h datasource.StreamHandler, forceFull bool,
) (*types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	driveID, roots, err := collapseRoots(ds.ResourceIDs)
	if err != nil {
		return nil, err
	}
	cur, changed, err := prepareCursor(old, driveID, forceFull)
	if err != nil {
		return nil, err
	}
	r := &syncRun{ctx: ctx, client: newClient(cfg), h: h, cur: cur, driveID: driveID, seen: make(map[string]bool)}
	if changed {
		r.unsaved++
	}

	// Nothing has been fetched yet, so failures here return without saving:
	// a cursor must not bind to a library that was never confirmed to exist.
	d, err := r.client.getDrive(ctx, driveID)
	if err != nil {
		return nil, r.canceledOr(mapDriveError(err, driveID))
	}
	if r.cur.DriveName == "" {
		r.cur.DriveName = libraryLabel(d)
		r.unsaved++
	}
	r.label = r.cur.DriveName
	r.limit = utils.GetMaxFileSize()

	for _, root := range roots {
		if err := r.scanRoot(root); err != nil {
			return nil, err
		}
	}
	if err := r.reconcile(); err != nil {
		return nil, err
	}
	logger.Infof(ctx, "[SharePoint] sync finished: %d files in scope, %d tracked", len(r.seen), len(r.cur.Files))
	return r.cur.toSyncCursor(), nil
}

// canceledOr reports cancellation as ErrSyncCanceled and passes other errors
// through unchanged.
func (r *syncRun) canceledOr(err error) error {
	if cause := r.ctx.Err(); cause != nil {
		return errors.Join(datasource.ErrSyncCanceled, cause)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(datasource.ErrSyncCanceled, err)
	}
	return err
}

func (r *syncRun) canceled() error {
	if cause := r.ctx.Err(); cause != nil {
		return errors.Join(datasource.ErrSyncCanceled, cause)
	}
	return nil
}

// abort saves unsaved progress while the context is still valid, then
// returns the source error.
func (r *syncRun) abort(err error) error {
	if canceled := r.canceledOr(err); canceled != err {
		return canceled
	}
	if r.unsaved > 0 {
		if checkpointErr := r.checkpoint(); checkpointErr != nil {
			return errors.Join(err, checkpointErr)
		}
	}
	return err
}

func (r *syncRun) checkpoint() error {
	if err := r.canceled(); err != nil {
		return err
	}
	if err := r.h.Checkpoint(r.ctx, r.cur.toSyncCursor()); err != nil {
		return err
	}
	r.unsaved = 0
	return nil
}

func (r *syncRun) mutated() error {
	r.unsaved++
	if r.unsaved >= checkpointEvery {
		return r.checkpoint()
	}
	return nil
}

func (r *syncRun) emit(item types.FetchedItem) error {
	if err := r.canceled(); err != nil {
		return err
	}
	if err := r.h.Emit(r.ctx, item); err != nil {
		return r.canceledOr(err)
	}
	return nil
}

func (r *syncRun) listChildren(p string) ([]driveItem, error) {
	if err := r.canceled(); err != nil {
		return nil, err
	}
	items, err := r.client.listChildren(r.ctx, r.driveID, p)
	if err != nil {
		return nil, r.canceledOr(err)
	}
	return items, nil
}

// scanRoot classifies a selected root by its current type: a folder is
// traversed, a file listed by its parent is synced alone, anything else is
// gone.
func (r *syncRun) scanRoot(root string) error {
	items, err := r.listChildren(root)
	if err == nil {
		return r.walkFolder(root, items)
	}
	if statusOf(err) != http.StatusNotFound || root == "/" {
		return r.abort(mapFolderError(err, root))
	}
	parent := parentPath(root)
	items, err = r.listChildren(parent)
	if err != nil {
		return r.abort(mapFolderError(err, parent))
	}
	if err := validateListing(parent, items); err != nil {
		return r.abort(err)
	}
	for _, it := range items {
		if it.Name != path.Base(root) || !it.isFile() {
			continue
		}
		if !utils.IsSupportedImportExtension(path.Ext(it.Name)) {
			return nil
		}
		return r.syncFile(root, it)
	}
	return r.abort(fmt.Errorf("%w: SharePoint path %s", datasource.ErrResourceNotFound, root))
}

// validateListing rejects entries the traversal cannot trust; a bad listing
// is a folder failure so the run emits no deletions. Packages such as
// OneNote notebooks are neither files nor folders and are ignored.
func validateListing(dir string, items []driveItem) error {
	names := make(map[string]bool, len(items))
	for _, it := range items {
		key := strings.ToLower(it.Name) // SharePoint names are case-insensitive
		bad := !validEntryName(it.Name) || names[key] || it.ID == "" ||
			(it.isFile() && (it.Size == nil || *it.Size < 0))
		if bad {
			return fmt.Errorf("%w: %w: folder listing %s", datasource.ErrFetchFailed, errInvalidResponse, dir)
		}
		names[key] = true
	}
	return nil
}

// walkFolder traverses root depth-first with an explicit stack of paths. Each
// level is listed once; files are synced before descending into
// sub-folders, both in name order.
func (r *syncRun) walkFolder(root string, rootItems []driveItem) error {
	stack := []string{root}
	for len(stack) > 0 {
		dir := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		items := rootItems
		if dir != root {
			var err error
			if items, err = r.listChildren(dir); err != nil {
				if statusOf(err) == http.StatusNotFound {
					return r.abort(fmt.Errorf("%w: SharePoint folder %s disappeared during the scan",
						datasource.ErrFetchFailed, dir))
				}
				return r.abort(mapFolderError(err, dir))
			}
		}
		if err := validateListing(dir, items); err != nil {
			return r.abort(err)
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		for _, it := range items {
			if it.isFile() && utils.IsSupportedImportExtension(path.Ext(it.Name)) {
				if err := r.syncFile(path.Join(dir, it.Name), it); err != nil {
					return err
				}
			}
		}
		for i := len(items) - 1; i >= 0; i-- {
			if items[i].isFolder() {
				stack = append(stack, path.Join(dir, items[i].Name))
			}
		}
	}
	return nil
}

// syncFile downloads and emits one file unless its fingerprint is unchanged.
// Every caller validated the listing, so it.Size is non-nil. The fingerprint
// is stored only after Emit succeeds.
func (r *syncRun) syncFile(p string, it driveItem) error {
	if err := r.canceled(); err != nil {
		return err
	}
	if r.seen[p] {
		return nil
	}
	r.seen[p] = true
	size := *it.Size
	fp := fingerprint(it)
	if previous := r.cur.Files[p]; previous != "" && previous == fp {
		return nil
	}
	if size > r.limit {
		return r.failFile(p, it, reasonFileTooLarge, 0)
	}
	if it.DownloadURL == "" {
		return r.failFile(p, it, reasonInvalidResponse, 0)
	}
	body, err := r.client.download(r.ctx, it.DownloadURL, size, r.limit)
	if err != nil {
		return r.fetchError(p, it, err, downloadReason(err))
	}
	if err := r.emit(r.buildItem(p, it, body)); err != nil {
		return err
	}
	r.cur.Files[p] = fp
	return r.mutated()
}

func downloadReason(err error) string {
	switch {
	case errors.Is(err, errSSRFBlocked):
		return reasonSSRFBlocked
	case errors.Is(err, errTooLarge):
		return reasonFileTooLarge
	case errors.Is(err, errEmptyFile):
		return reasonEmptyFile
	case errors.Is(err, errSourceChanged):
		return reasonSourceChanged
	case errors.Is(err, errInvalidResponse):
		return reasonInvalidResponse
	case statusOf(err) == http.StatusForbidden || statusOf(err) == http.StatusUnauthorized:
		return reasonPermissionDenied
	case statusOf(err) == http.StatusNotFound:
		return reasonNotFound
	default:
		return reasonFetchFailed
	}
}

// fetchError isolates a per-file failure as an error item, except for
// cancellation and an over-long Retry-After, which end the run. Client
// errors carry only the operation and status, so logging them is safe.
func (r *syncRun) fetchError(p string, it driveItem, err error, code string) error {
	if canceled := r.canceledOr(err); canceled != err {
		return canceled
	}
	if errors.Is(err, errRetryAfterTooLong) {
		return r.abort(err)
	}
	logger.Warnf(r.ctx, "[SharePoint] fetch failed: path=%s code=%s: %v", p, code, err)
	return r.failFile(p, it, code, statusOf(err))
}

func (r *syncRun) failFile(p string, it driveItem, code string, status int) error {
	if err := r.emit(r.errorItem(p, it, code, status)); err != nil {
		return err
	}
	return r.markFailed(p)
}

// markFailed keeps a known path alive with an empty fingerprint so it is
// retried next run and still reconciled if it disappears.
func (r *syncRun) markFailed(p string) error {
	value, known := r.cur.Files[p]
	_, inBaseline := r.cur.FullSyncBaseline[p]
	if (known && value != "") || (!known && inBaseline) {
		r.cur.Files[p] = ""
		return r.mutated()
	}
	return nil
}

// reconcile emits deletions for every known path not seen this run. It only
// runs after every root enumerated successfully.
func (r *syncRun) reconcile() error {
	if err := r.canceled(); err != nil {
		return err
	}
	missing := make(map[string]bool)
	for p := range r.cur.Files {
		if !r.seen[p] {
			missing[p] = true
		}
	}
	if r.cur.FullSync {
		for p := range r.cur.FullSyncBaseline {
			if !r.seen[p] {
				missing[p] = true
			}
		}
	}
	paths := make([]string, 0, len(missing))
	for p := range missing {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	if len(paths) > 0 && r.unsaved > 0 {
		if err := r.checkpoint(); err != nil {
			return err
		}
	}
	for _, p := range paths {
		if err := r.emit(r.deletedItem(p)); err != nil {
			return err
		}
		delete(r.cur.Files, p)
		delete(r.cur.FullSyncBaseline, p)
		if err := r.mutated(); err != nil {
			return err
		}
	}
	if r.cur.FullSync {
		r.cur.FullSync = false
		r.cur.FullSyncBaseline = nil
		r.unsaved++
	}
	if r.unsaved > 0 {
		return r.checkpoint()
	}
	return nil
}

func (r *syncRun) identity(p string, it driveItem) types.FetchedItem {
	return types.FetchedItem{
		ExternalID:       externalID(r.driveID, p),
		Title:            r.label + "/" + strings.TrimPrefix(p, "/"),
		FileName:         knowledgeFileName(r.label, p),
		URL:              it.WebURL,
		UpdatedAt:        it.LastModifiedDateTime.UTC(),
		CreatedAt:        it.CreatedDateTime.UTC(),
		SourceResourceID: encodeResourceID(r.driveID, "/"),
	}
}

func (r *syncRun) buildItem(p string, it driveItem, body []byte) types.FetchedItem {
	item := r.identity(p, it)
	item.Content = body
	item.ContentType = http.DetectContentType(body)
	item.Metadata = map[string]string{
		"channel":             types.ChannelOneDrive,
		"source_type":         "sharepoint",
		"sharepoint_drive_id": r.driveID,
		"sharepoint_library":  r.label,
		"sharepoint_path":     p,
		"sharepoint_item_id":  it.ID,
		"sharepoint_size":     formatInt(*it.Size),
	}
	return item
}

// errorItem follows the service contract for failed fetches: no content, a
// stable reason code and English fallback text. The text is fixed so
// credentials and signed links never reach sync logs.
func (r *syncRun) errorItem(p string, it driveItem, code string, status int) types.FetchedItem {
	item := r.identity(p, it)
	item.Metadata = map[string]string{
		"channel":           types.ChannelOneDrive,
		"source_type":       "sharepoint",
		"sharepoint_path":   p,
		"error":             errorReason(code),
		"error_reason_code": code,
		"error_reason":      errorReason(code),
	}
	if status > 0 {
		item.Metadata["error_reason_code_value"] = formatInt(int64(status))
	}
	return item
}

func (r *syncRun) deletedItem(p string) types.FetchedItem {
	return types.FetchedItem{
		ExternalID:       externalID(r.driveID, p),
		Title:            r.label + "/" + strings.TrimPrefix(p, "/"),
		IsDeleted:        true,
		SourceResourceID: encodeResourceID(r.driveID, "/"),
		Metadata:         map[string]string{"channel": types.ChannelOneDrive, "sharepoint_path": p},
	}
}

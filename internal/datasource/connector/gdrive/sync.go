package gdrive

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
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
	ctx    context.Context
	client *client
	h      datasource.StreamHandler
	cur    cursor
	limit  int64
	// seen records every importable file listed this run; anything known to
	// the cursor but not seen is a deletion candidate.
	seen map[string]bool
	// visited guards against folders reachable twice (a folder can have
	// several parents in legacy My Drive data).
	visited map[string]bool
	unsaved int
}

type queued struct {
	id   string
	path []string
}

func (c *Connector) runSync(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
	h datasource.StreamHandler, forceFull bool,
) (*types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	if len(ds.ResourceIDs) == 0 {
		return nil, fmt.Errorf("%w: google drive requires at least one selected folder or file",
			datasource.ErrInvalidConfig)
	}
	if err := validateSelection(ds.ResourceIDs); err != nil {
		return nil, err
	}
	cur, changed, err := prepareCursor(old, forceFull)
	if err != nil {
		return nil, err
	}
	r := &syncRun{
		ctx: ctx, client: newClient(cfg), h: h, cur: cur, limit: utils.GetMaxFileSize(),
		seen: make(map[string]bool), visited: make(map[string]bool),
	}
	if changed {
		r.unsaved++
	}
	roots := append([]string(nil), ds.ResourceIDs...)
	sort.Strings(roots)
	for _, root := range roots {
		if err := r.scanRoot(root); err != nil {
			return nil, err
		}
	}
	if err := r.reconcile(); err != nil {
		return nil, err
	}
	logger.Infof(ctx, "[GoogleDrive] sync finished: %d files in scope, %d tracked", len(r.seen), len(r.cur.Files))
	return r.cur.toSyncCursor(), nil
}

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

// scanRoot syncs one selected item: a folder (or shared drive) is walked
// breadth-first, a file is synced alone. A root that is gone or unreadable
// stops the run before any deletion is emitted.
func (r *syncRun) scanRoot(root string) error {
	if err := r.canceled(); err != nil {
		return err
	}
	f, err := r.client.getFile(r.ctx, root)
	if err != nil {
		return r.abort(r.canceledOr(mapFileError(err, root)))
	}
	if !f.isFolder() {
		if f.MimeType == mimeShortcut {
			return nil
		}
		name, ok := importName(f)
		if !ok {
			return nil
		}
		return r.syncFile(f, []string{name})
	}
	queue := []queued{{id: f.ID, path: []string{cleanName(f.Name)}}}
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		if r.visited[next.id] {
			continue
		}
		r.visited[next.id] = true
		if err := r.canceled(); err != nil {
			return err
		}
		children, err := r.client.listChildren(r.ctx, next.id)
		if err != nil {
			return r.abort(r.canceledOr(mapFileError(err, next.id)))
		}
		for _, child := range children {
			if !validFileID(child.ID) {
				return r.abort(fmt.Errorf("%w: %w: folder listing %s",
					datasource.ErrFetchFailed, errInvalidResponse, next.id))
			}
			if child.isFolder() {
				queue = append(queue, queued{id: child.ID, path: appendPath(next.path, cleanName(child.Name))})
				continue
			}
			name, ok := importName(child)
			if !ok {
				continue
			}
			if err := r.syncFile(child, appendPath(next.path, name)); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendPath(base []string, name string) []string {
	out := make([]string, len(base), len(base)+1)
	copy(out, base)
	return append(out, name)
}

// syncFile downloads or exports one file unless its fingerprint is
// unchanged. The fingerprint is stored only after Emit succeeds.
func (r *syncRun) syncFile(f driveFile, segments []string) error {
	if err := r.canceled(); err != nil {
		return err
	}
	if r.seen[f.ID] {
		return nil
	}
	r.seen[f.ID] = true
	fp := fingerprint(f)
	if previous := r.cur.Files[f.ID]; previous != "" && previous == fp {
		return nil
	}
	if size, err := strconv.ParseInt(f.Size, 10, 64); err == nil && size > r.limit {
		return r.failFile(f, segments, reasonFileTooLarge, 0)
	}
	var body []byte
	var err error
	if format, ok := exportFormats[f.MimeType]; ok {
		body, err = r.client.export(r.ctx, f.ID, format.mime, r.limit)
	} else {
		body, err = r.client.download(r.ctx, f.ID, r.limit)
	}
	if err != nil {
		return r.fetchError(f, segments, err)
	}
	if err := r.emit(r.buildItem(f, segments, body)); err != nil {
		return err
	}
	r.cur.Files[f.ID] = fp
	return r.mutated()
}

func fetchReason(f driveFile, err error) string {
	switch {
	case errors.Is(err, errTooLarge):
		return reasonFileTooLarge
	case errors.Is(err, errEmptyFile):
		return reasonEmptyFile
	case errors.Is(err, errInvalidResponse):
		return reasonInvalidResponse
	case statusOf(err) == http.StatusForbidden && f.isGoogleApp():
		// Drive answers 403 exportSizeLimitExceeded for documents over 10 MB.
		return reasonExportFailed
	case statusOf(err) == http.StatusForbidden || statusOf(err) == http.StatusUnauthorized:
		return reasonPermissionDenied
	case statusOf(err) == http.StatusNotFound:
		return reasonNotFound
	default:
		return reasonFetchFailed
	}
}

// fetchError isolates a per-file failure as an error item, except for
// cancellation and an over-long Retry-After, which end the run.
func (r *syncRun) fetchError(f driveFile, segments []string, err error) error {
	if canceled := r.canceledOr(err); canceled != err {
		return canceled
	}
	if errors.Is(err, errRetryAfterTooLong) {
		return r.abort(err)
	}
	code := fetchReason(f, err)
	logger.Warnf(r.ctx, "[GoogleDrive] fetch failed: file=%s code=%s: %v", f.ID, code, err)
	return r.failFile(f, segments, code, statusOf(err))
}

func (r *syncRun) failFile(f driveFile, segments []string, code string, status int) error {
	if err := r.emit(r.errorItem(f, segments, code, status)); err != nil {
		return err
	}
	value, known := r.cur.Files[f.ID]
	_, inBaseline := r.cur.FullSyncBaseline[f.ID]
	if (known && value != "") || (!known && inBaseline) {
		r.cur.Files[f.ID] = ""
		return r.mutated()
	}
	return nil
}

// reconcile emits deletions for every known file not seen this run. It only
// runs after every root was walked successfully.
func (r *syncRun) reconcile() error {
	if err := r.canceled(); err != nil {
		return err
	}
	missing := make(map[string]bool)
	for id := range r.cur.Files {
		if !r.seen[id] {
			missing[id] = true
		}
	}
	if r.cur.FullSync {
		for id := range r.cur.FullSyncBaseline {
			if !r.seen[id] {
				missing[id] = true
			}
		}
	}
	ids := make([]string, 0, len(missing))
	for id := range missing {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) > 0 && r.unsaved > 0 {
		if err := r.checkpoint(); err != nil {
			return err
		}
	}
	for _, id := range ids {
		if err := r.emit(types.FetchedItem{
			ExternalID: externalID(id),
			IsDeleted:  true,
			Metadata:   map[string]string{"channel": types.ChannelGoogleDrive, "gdrive_file_id": id},
		}); err != nil {
			return err
		}
		delete(r.cur.Files, id)
		delete(r.cur.FullSyncBaseline, id)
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

func (r *syncRun) identity(f driveFile, segments []string) types.FetchedItem {
	return types.FetchedItem{
		ExternalID:       externalID(f.ID),
		Title:            strings.Join(segments, "/"),
		FileName:         knowledgeFileName(segments),
		URL:              f.WebViewLink,
		UpdatedAt:        f.ModifiedTime.UTC(),
		CreatedAt:        f.CreatedTime.UTC(),
		SourceResourceID: f.DriveID,
	}
}

func (r *syncRun) buildItem(f driveFile, segments []string, body []byte) types.FetchedItem {
	item := r.identity(f, segments)
	item.Content = body
	item.ContentType = http.DetectContentType(body)
	item.Metadata = map[string]string{
		"channel":        types.ChannelGoogleDrive,
		"source_type":    "google_drive",
		"gdrive_file_id": f.ID,
		"gdrive_mime":    f.MimeType,
		"gdrive_version": f.Version,
	}
	return item
}

// errorItem follows the service contract for failed fetches: no content, a
// stable reason code and English fallback text.
func (r *syncRun) errorItem(f driveFile, segments []string, code string, status int) types.FetchedItem {
	item := r.identity(f, segments)
	item.Metadata = map[string]string{
		"channel":           types.ChannelGoogleDrive,
		"source_type":       "google_drive",
		"gdrive_file_id":    f.ID,
		"error":             errorReason(code),
		"error_reason_code": code,
		"error_reason":      errorReason(code),
	}
	if status > 0 {
		item.Metadata["error_reason_code_value"] = strconv.Itoa(status)
	}
	return item
}

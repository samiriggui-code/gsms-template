package gdrive

import (
	"context"
	"fmt"
	"net/http"
	"sort"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

var (
	_ datasource.Connector              = (*Connector)(nil)
	_ datasource.StreamingConnector     = (*Connector)(nil)
	_ datasource.FullStreamingConnector = (*Connector)(nil)
)

// maxAncestorDepth bounds the parent walk of ResolveResourceAncestors.
const maxAncestorDepth = 32

// Connector is stateless: every data source carries its own service account
// key in its encrypted credentials.
type Connector struct{}

// NewConnector creates the Google Drive connector registered in the container.
func NewConnector() *Connector { return &Connector{} }

// Type returns the connector type key stored on data sources.
func (*Connector) Type() string { return types.ConnectorTypeGoogleDrive }

// Validate parses the key, obtains a token, reads the account and, when
// resources are selected, confirms each of them is still reachable.
func (*Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	if err := validateSelection(ds.ResourceIDs); err != nil {
		return err
	}
	c := newClient(cfg)
	if err := c.ping(ctx); err != nil {
		return err
	}
	for _, id := range ds.ResourceIDs {
		if _, err := c.getFile(ctx, id); err != nil {
			return mapFileError(err, id)
		}
	}
	return nil
}

func validateSelection(ids []string) error {
	for _, id := range ids {
		if !validFileID(id) {
			return fmt.Errorf("%w: google drive resource ids must be Drive file or shared drive ids",
				datasource.ErrInvalidConfig)
		}
	}
	return nil
}

func mapFileError(err error, id string) error {
	switch statusOf(err) {
	case http.StatusNotFound:
		return fmt.Errorf("%w: Google Drive item %s", datasource.ErrResourceNotFound, id)
	case http.StatusForbidden:
		return fmt.Errorf("%w: %s: Google Drive item %s", datasource.ErrFetchFailed, reasonPermissionDenied, id)
	default:
		return err
	}
}

// ListResources returns the shared drives and the items shared with the
// account for an empty parent, and one folder level otherwise.
func (*Connector) ListResources(
	ctx context.Context, ds *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	c := newClient(cfg)
	if parentID == "" {
		return listTopLevel(ctx, c)
	}
	if !validFileID(parentID) {
		return nil, fmt.Errorf("%w: invalid Google Drive folder id", datasource.ErrInvalidConfig)
	}
	children, err := c.listChildren(ctx, parentID)
	if err != nil {
		return nil, mapFileError(err, parentID)
	}
	out := make([]types.Resource, 0, len(children))
	for _, f := range children {
		if r, ok := toResource(f, parentID); ok {
			out = append(out, r)
		}
	}
	sortResources(out)
	return out, nil
}

func listTopLevel(ctx context.Context, c *client) ([]types.Resource, error) {
	drives, err := c.listSharedDrives(ctx)
	if err != nil {
		return nil, credentialError(err)
	}
	shared, err := c.listSharedWithMe(ctx)
	if err != nil {
		return nil, credentialError(err)
	}
	out := make([]types.Resource, 0, len(drives)+len(shared))
	for _, d := range drives {
		if !validFileID(d.ID) {
			continue
		}
		out = append(out, types.Resource{
			ExternalID: d.ID, Name: d.Name, Type: "shared_drive", HasChildren: true,
		})
	}
	sortResources(out)
	files := make([]types.Resource, 0, len(shared))
	for _, f := range shared {
		if r, ok := toResource(f, ""); ok {
			files = append(files, r)
		}
	}
	sortResources(files)
	return append(out, files...), nil
}

func toResource(f driveFile, parentID string) (types.Resource, bool) {
	if !validFileID(f.ID) {
		return types.Resource{}, false
	}
	r := types.Resource{
		ExternalID: f.ID,
		Name:       f.Name,
		URL:        f.WebViewLink,
		ParentID:   parentID,
		ModifiedAt: f.ModifiedTime.UTC(),
	}
	if f.isFolder() {
		r.Type = "directory"
		r.HasChildren = true
		return r, true
	}
	name, ok := importName(f)
	if !ok {
		return types.Resource{}, false
	}
	r.Name = name
	r.Type = "file"
	return r, true
}

func sortResources(rs []types.Resource) {
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].HasChildren != rs[j].HasChildren {
			return rs[i].HasChildren
		}
		if rs[i].Name != rs[j].Name {
			return rs[i].Name < rs[j].Name
		}
		return rs[i].ExternalID < rs[j].ExternalID
	})
}

// ResolveResourceAncestors walks each selection's parents so a lazily
// loaded picker can reveal it. An ancestor the account cannot read ends the
// walk for that selection.
func (*Connector) ResolveResourceAncestors(
	ctx context.Context, ds *types.DataSourceConfig, ids []string,
) ([]string, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	c := newClient(cfg)
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, id := range ids {
		current := id
		for range maxAncestorDepth {
			if !validFileID(current) {
				break
			}
			f, err := c.getFile(ctx, current)
			if err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				break
			}
			if len(f.Parents) == 0 {
				break
			}
			parent := f.Parents[0]
			if seen[parent] {
				break
			}
			seen[parent] = true
			out = append(out, parent)
			current = parent
		}
	}
	sort.Strings(out)
	return out, nil
}

// collector adapts the streaming engine to the collecting Connector methods.
type collector struct{ items []types.FetchedItem }

func (h *collector) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (*collector) Checkpoint(context.Context, *types.SyncCursor) error { return nil }

// FetchAll collects a fresh sync of the given resources without a cursor.
func (c *Connector) FetchAll(
	ctx context.Context, ds *types.DataSourceConfig, resourceIDs []string,
) ([]types.FetchedItem, error) {
	if ds == nil {
		return nil, datasource.ErrInvalidConfig
	}
	dsCopy := *ds
	dsCopy.ResourceIDs = resourceIDs
	items, _, err := c.FetchIncremental(ctx, &dsCopy, nil)
	return items, err
}

// FetchIncremental collects one streaming run into memory.
func (c *Connector) FetchIncremental(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	h := &collector{}
	next, err := c.FetchStream(ctx, ds, old, h)
	return h.items, next, err
}

// FetchStream is the production sync path.
func (c *Connector) FetchStream(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	return c.runSync(ctx, ds, old, h, false)
}

// FetchFullStream re-downloads every file while keeping the old cursor as a
// deletion baseline until the run completes.
func (c *Connector) FetchFullStream(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	return c.runSync(ctx, ds, old, h, true)
}

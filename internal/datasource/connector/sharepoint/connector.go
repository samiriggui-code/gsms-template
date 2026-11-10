package sharepoint

import (
	"context"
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

var (
	_ datasource.Connector              = (*Connector)(nil)
	_ datasource.StreamingConnector     = (*Connector)(nil)
	_ datasource.FullStreamingConnector = (*Connector)(nil)
)

// Connector is stateless: every data source carries its own tenant and
// application credentials in its encrypted credentials.
type Connector struct{}

// NewConnector creates the SharePoint connector registered in the container.
func NewConnector() *Connector { return &Connector{} }

// Type returns the connector type key stored on data sources.
func (*Connector) Type() string { return types.ConnectorTypeOneDrive }

// Validate checks the selection locally, obtains a token, lists one site to
// prove the Sites.Read.All consent and, when resources are selected,
// confirms their library still exists.
func (*Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	var driveID string
	if len(ds.ResourceIDs) > 0 {
		if driveID, _, err = collapseRoots(ds.ResourceIDs); err != nil {
			return err
		}
	}
	c := newClient(cfg)
	if err := c.ping(ctx); err != nil {
		return err
	}
	if driveID == "" {
		return nil
	}
	_, err = c.getDrive(ctx, driveID)
	return mapDriveError(err, driveID)
}

func mapDriveError(err error, driveID string) error {
	if err == nil {
		return nil
	}
	if statusOf(err) == http.StatusNotFound {
		return fmt.Errorf("%w: SharePoint document library %s", datasource.ErrResourceNotFound, driveID)
	}
	return credentialError(err)
}

// ListResources returns every document library of the tenant for an empty
// parent and one folder level otherwise. Files with unsupported extensions
// are omitted so the picker only offers what a sync would import.
func (*Connector) ListResources(
	ctx context.Context, ds *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	c := newClient(cfg)
	var out []types.Resource
	if parentID == "" {
		out, err = listLibraries(ctx, c)
	} else {
		out, err = listFolder(ctx, c, parentID)
	}
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ExternalID < out[j].ExternalID
	})
	return out, nil
}

// listLibraries flattens sites and their document libraries into one level:
// a small business has a few dozen libraries, and one data source binds to
// exactly one of them. A site whose libraries cannot be listed is skipped so
// the picker stays usable.
func listLibraries(ctx context.Context, c *client) ([]types.Resource, error) {
	sites, err := c.listSites(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	out := make([]types.Resource, 0, len(sites))
	for _, s := range sites {
		drives, err := c.listSiteDrives(ctx, s.ID)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			logger.Warnf(ctx, "[SharePoint] skipping site libraries: %v", err)
			continue
		}
		siteName := strings.TrimSpace(s.DisplayName)
		if siteName == "" {
			siteName = s.Name
		}
		for _, d := range drives {
			if seen[d.ID] || !driveIDPattern.MatchString(d.ID) || d.DriveType != "documentLibrary" {
				continue
			}
			seen[d.ID] = true
			name := d.Name
			if siteName != "" {
				name = siteName + " - " + d.Name
			}
			out = append(out, types.Resource{
				ExternalID:  encodeResourceID(d.ID, "/"),
				Name:        name,
				Type:        "document_library",
				Description: s.WebURL,
				URL:         d.WebURL,
				HasChildren: true,
			})
		}
	}
	return out, nil
}

func listFolder(ctx context.Context, c *client, parentID string) ([]types.Resource, error) {
	driveID, dir, err := parseResourceID(parentID)
	if err != nil {
		return nil, err
	}
	items, err := c.listChildren(ctx, driveID, dir)
	if err != nil {
		return nil, mapFolderError(err, dir)
	}
	out := make([]types.Resource, 0, len(items))
	for _, it := range items {
		if !validEntryName(it.Name) {
			continue
		}
		var kind string
		switch {
		case it.isFolder():
			kind = "directory"
		case it.isFile():
			if !utils.IsSupportedImportExtension(path.Ext(it.Name)) {
				continue
			}
			kind = "file"
		default:
			continue
		}
		out = append(out, types.Resource{
			ExternalID:  encodeResourceID(driveID, path.Join(dir, it.Name)),
			Name:        it.Name,
			Type:        kind,
			URL:         it.WebURL,
			ParentID:    parentID,
			HasChildren: it.isFolder(),
			ModifiedAt:  it.LastModifiedDateTime.UTC(),
		})
	}
	return out, nil
}

// mapFolderError classifies a folder listing failure: 404 means the resource
// is gone, 403 is a permission scoping problem rather than a bad secret.
func mapFolderError(err error, p string) error {
	switch statusOf(err) {
	case http.StatusNotFound:
		return fmt.Errorf("%w: SharePoint path %s", datasource.ErrResourceNotFound, p)
	case http.StatusForbidden:
		return fmt.Errorf("%w: %s: SharePoint path %s", datasource.ErrFetchFailed, reasonPermissionDenied, p)
	default:
		return err
	}
}

// ResolveResourceAncestors derives ancestors from the IDs alone; no request
// is made and unparsable IDs contribute nothing.
func (*Connector) ResolveResourceAncestors(
	_ context.Context, _ *types.DataSourceConfig, ids []string,
) ([]string, error) {
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, id := range ids {
		for _, ancestor := range ancestorIDs(id) {
			if !seen[ancestor] {
				seen[ancestor] = true
				out = append(out, ancestor)
			}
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

// FetchStream is the production sync path: it scans the selected scope,
// emits changed files as they are downloaded and checkpoints the cursor so
// an interrupted run resumes instead of restarting.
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

// Package sharepoint implements the data source connector for Microsoft
// SharePoint document libraries (including the files of Microsoft Teams
// channels) through Microsoft Graph. It authenticates as an Entra ID
// application with the client credentials flow (application permission
// Sites.Read.All, read only). A data source selects nodes of a single
// document library; the connector scans the selected scope one folder level
// at a time, downloads files through Graph's pre-authenticated download URLs
// and reconciles deletions against a per-file fingerprint cursor.
package sharepoint

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

// config is the parsed credential set. The selection lives entirely in
// resource_ids, so Settings carry no connector-specific keys.
type config struct {
	tenantID     string
	clientID     string
	clientSecret string
}

var (
	// A tenant is a GUID or a verified domain such as contoso.onmicrosoft.com.
	tenantPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$`)
	guidPattern   = regexp.MustCompile(`^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$`)
	// Graph drive ids are opaque base64url-like strings ("b!…" for SharePoint).
	driveIDPattern = regexp.MustCompile(`^[A-Za-z0-9!_\-]{1,256}$`)
)

func credential(ds *types.DataSourceConfig, key string) string {
	raw, _ := ds.Credentials[key].(string)
	return strings.TrimSpace(raw)
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: sharepoint config is nil", datasource.ErrInvalidConfig)
	}
	cfg := config{
		tenantID:     credential(ds, "tenant_id"),
		clientID:     credential(ds, "client_id"),
		clientSecret: credential(ds, "client_secret"),
	}
	if !tenantPattern.MatchString(cfg.tenantID) {
		return config{}, fmt.Errorf("%w: tenant_id must be the directory (tenant) ID or its primary domain",
			datasource.ErrInvalidConfig)
	}
	if !guidPattern.MatchString(cfg.clientID) {
		return config{}, fmt.Errorf("%w: client_id must be the application (client) ID",
			datasource.ErrInvalidConfig)
	}
	if cfg.clientSecret == "" || strings.ContainsFunc(cfg.clientSecret, unicode.IsControl) {
		return config{}, fmt.Errorf("%w: client_secret is required", datasource.ErrInvalidConfig)
	}
	return cfg, nil
}

// Resource IDs are "<drive_id>:<absolute path>"; the library root is
// "<drive_id>:/". The split happens at the first colon so paths may contain
// colons. IDs are never URL-decoded.

func parseResourceID(id string) (driveID, p string, err error) {
	driveID, rawPath, ok := strings.Cut(id, ":")
	if !ok || !driveIDPattern.MatchString(driveID) {
		return "", "", fmt.Errorf("%w: sharepoint resource id must be <drive_id>:<absolute path>",
			datasource.ErrInvalidConfig)
	}
	p, err = normalizePath(rawPath)
	if err != nil {
		return "", "", err
	}
	return driveID, p, nil
}

func encodeResourceID(driveID, p string) string {
	return driveID + ":" + p
}

// normalizePath collapses repeated slashes, strips the trailing slash (except
// for the root) and rejects dot segments, backslashes and control characters.
func normalizePath(p string) (string, error) {
	if !strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.ContainsFunc(p, unicode.IsControl) {
		return "", fmt.Errorf("%w: sharepoint path must be absolute without backslashes or control characters",
			datasource.ErrInvalidConfig)
	}
	segments := make([]string, 0, 8)
	for _, segment := range strings.Split(p, "/") {
		switch segment {
		case "":
			continue
		case ".", "..":
			return "", fmt.Errorf("%w: sharepoint path must not contain dot segments", datasource.ErrInvalidConfig)
		}
		segments = append(segments, segment)
	}
	return "/" + strings.Join(segments, "/"), nil
}

// collapseRoots dedupes and sorts the selection, requires a single library
// and drops every path whose ancestor folder is also selected. "/a" does not
// cover "/ab".
func collapseRoots(ids []string) (driveID string, roots []string, err error) {
	if len(ids) == 0 {
		return "", nil, fmt.Errorf("%w: sharepoint requires at least one selected resource",
			datasource.ErrInvalidConfig)
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		drive, p, err := parseResourceID(id)
		if err != nil {
			return "", nil, err
		}
		if driveID != "" && drive != driveID {
			return "", nil, fmt.Errorf("%w: sharepoint selections must belong to one document library",
				datasource.ErrInvalidConfig)
		}
		driveID = drive
		selected[p] = true
	}
	sorted := make([]string, 0, len(selected))
	for p := range selected {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)
	for _, p := range sorted {
		if !hasSelectedAncestor(p, selected) {
			roots = append(roots, p)
		}
	}
	return driveID, roots, nil
}

func hasSelectedAncestor(p string, selected map[string]bool) bool {
	for p != "/" {
		p = parentPath(p)
		if selected[p] {
			return true
		}
	}
	return false
}

// parentPath returns the parent of a normalized absolute path ("/" for
// top-level entries).
func parentPath(p string) string {
	if i := strings.LastIndex(p, "/"); i > 0 {
		return p[:i]
	}
	return "/"
}

// ancestorIDs lists the resource IDs a lazy picker must expand to reveal id:
// "<drive>:/a/b/c" yields "<drive>:/", "<drive>:/a", "<drive>:/a/b".
func ancestorIDs(id string) []string {
	driveID, p, err := parseResourceID(id)
	if err != nil || p == "/" {
		return nil
	}
	out := []string{encodeResourceID(driveID, "/")}
	for i := 1; i < len(p); i++ {
		if p[i] == '/' {
			out = append(out, encodeResourceID(driveID, p[:i]))
		}
	}
	return out
}

// site is one row of GET /sites?search=*.
type site struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	WebURL      string `json:"webUrl"`
}

// drive is a document library.
type drive struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	DriveType string `json:"driveType"`
	WebURL    string `json:"webUrl"`
}

// driveItem is one child of a folder. Only file items carry File, only
// folders carry Folder; OneNote notebooks and other packages carry neither.
type driveItem struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Size                 *int64    `json:"size"`
	ETag                 string    `json:"eTag"`
	CTag                 string    `json:"cTag"`
	WebURL               string    `json:"webUrl"`
	LastModifiedDateTime time.Time `json:"lastModifiedDateTime"`
	CreatedDateTime      time.Time `json:"createdDateTime"`
	DownloadURL          string    `json:"@microsoft.graph.downloadUrl"`
	File                 *struct {
		MimeType string `json:"mimeType"`
	} `json:"file"`
	Folder *struct {
		ChildCount int `json:"childCount"`
	} `json:"folder"`
}

func (i driveItem) isFile() bool   { return i.File != nil && i.Folder == nil }
func (i driveItem) isFolder() bool { return i.Folder != nil }

// Error reason codes surfaced on error items; the frontend localises them via
// datasource.syncError.<code>.
const (
	reasonPermissionDenied = "sharepoint_permission_denied"
	reasonNotFound         = "sharepoint_not_found"
	reasonFileTooLarge     = "sharepoint_file_too_large"
	reasonEmptyFile        = "sharepoint_empty_file"
	reasonSourceChanged    = "sharepoint_source_changed"
	reasonInvalidResponse  = "sharepoint_invalid_response"
	reasonSSRFBlocked      = "sharepoint_ssrf_blocked"
	reasonFetchFailed      = "sharepoint_fetch_failed"
)

var reasonText = map[string]string{
	reasonPermissionDenied: "Permission to access the SharePoint resource was denied",
	reasonNotFound:         "The SharePoint resource was not found",
	reasonFileTooLarge:     "The SharePoint file exceeds the configured size limit",
	reasonEmptyFile:        "The SharePoint file is empty",
	reasonSourceChanged:    "The SharePoint file changed while it was being fetched",
	reasonInvalidResponse:  "Microsoft Graph returned an unexpected response",
	reasonSSRFBlocked:      "The SharePoint download URL was blocked by the SSRF policy",
	reasonFetchFailed:      "Failed to fetch the file from SharePoint",
}

// errorReason returns the English fallback text for a reason code.
func errorReason(code string) string {
	if text, ok := reasonText[code]; ok {
		return text
	}
	return reasonText[reasonFetchFailed]
}

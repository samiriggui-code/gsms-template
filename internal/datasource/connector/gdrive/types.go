// Package gdrive implements the data source connector for Google Drive
// through the Drive API v3. It authenticates as a Google Cloud service
// account (read-only scope drive.readonly): the service account sees the
// shared drives it is a member of and the folders and files shared with
// its address. With domain-wide delegation configured by a Workspace admin,
// it may instead act as one user of the domain.
//
// Drive is ID-based: names are not unique inside a folder, so resource IDs
// are Drive file IDs and the cursor tracks a fingerprint per file ID.
package gdrive

import (
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

// config is the parsed credential set.
type config struct {
	clientEmail string
	keyID       string
	privateKey  *rsa.PrivateKey
	// subject, when set, is the domain user impersonated through
	// domain-wide delegation.
	subject string
}

// serviceAccountKey is the subset of a service account JSON key file the
// connector reads. token_uri is deliberately ignored: the token endpoint is
// fixed so a crafted key cannot redirect the signed assertion.
type serviceAccountKey struct {
	Type         string `json:"type"`
	ClientEmail  string `json:"client_email"`
	PrivateKeyID string `json:"private_key_id"`
	PrivateKey   string `json:"private_key"`
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: google drive config is nil", datasource.ErrInvalidConfig)
	}
	raw, _ := ds.Credentials["service_account_json"].(string)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return config{}, fmt.Errorf("%w: service_account_json is required", datasource.ErrInvalidConfig)
	}
	var key serviceAccountKey
	if err := json.Unmarshal([]byte(raw), &key); err != nil {
		return config{}, fmt.Errorf("%w: service_account_json is not valid JSON", datasource.ErrInvalidConfig)
	}
	if key.Type != "service_account" || key.ClientEmail == "" || key.PrivateKey == "" {
		return config{}, fmt.Errorf("%w: service_account_json must be a service account key file",
			datasource.ErrInvalidConfig)
	}
	pk, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(key.PrivateKey))
	if err != nil {
		return config{}, fmt.Errorf("%w: service account private key is unreadable", datasource.ErrInvalidConfig)
	}
	cfg := config{clientEmail: key.ClientEmail, keyID: key.PrivateKeyID, privateKey: pk}
	if subject, _ := ds.Credentials["impersonate_email"].(string); strings.TrimSpace(subject) != "" {
		addr, err := mail.ParseAddress(strings.TrimSpace(subject))
		if err != nil || addr.Address != strings.TrimSpace(subject) {
			return config{}, fmt.Errorf("%w: impersonate_email must be a plain email address",
				datasource.ErrInvalidConfig)
		}
		cfg.subject = addr.Address
	}
	return cfg, nil
}

// Drive file IDs (and shared drive IDs) are URL-safe base64-like strings.
var fileIDPattern = regexp.MustCompile(`^[A-Za-z0-9_\-]{1,256}$`)

func validFileID(id string) bool { return fileIDPattern.MatchString(id) }

const (
	mimeFolder   = "application/vnd.google-apps.folder"
	mimeShortcut = "application/vnd.google-apps.shortcut"
	mimeDoc      = "application/vnd.google-apps.document"
	mimeSheet    = "application/vnd.google-apps.spreadsheet"
	mimeSlides   = "application/vnd.google-apps.presentation"
)

// export maps a Google editor format to the Office format it is exported
// as, with the extension the knowledge base needs to parse it.
var exportFormats = map[string]struct{ mime, ext string }{
	mimeDoc:    {"application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".docx"},
	mimeSheet:  {"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", ".xlsx"},
	mimeSlides: {"application/vnd.openxmlformats-officedocument.presentationml.presentation", ".pptx"},
}

// driveFile is one entry of files.list / files.get.
type driveFile struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	MimeType     string    `json:"mimeType"`
	Size         string    `json:"size"`
	MD5          string    `json:"md5Checksum"`
	Version      string    `json:"version"`
	ModifiedTime time.Time `json:"modifiedTime"`
	CreatedTime  time.Time `json:"createdTime"`
	WebViewLink  string    `json:"webViewLink"`
	Parents      []string  `json:"parents"`
	DriveID      string    `json:"driveId"`
}

func (f driveFile) isFolder() bool { return f.MimeType == mimeFolder }

// isGoogleApp reports a native Google format (Docs, Sheets, forms…) that
// has no bytes of its own.
func (f driveFile) isGoogleApp() bool {
	return strings.HasPrefix(f.MimeType, "application/vnd.google-apps.")
}

// sharedDrive is one entry of drives.list.
type sharedDrive struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Error reason codes surfaced on error items; the frontend localises them via
// datasource.syncError.<code>.
const (
	reasonPermissionDenied = "gdrive_permission_denied"
	reasonNotFound         = "gdrive_not_found"
	reasonFileTooLarge     = "gdrive_file_too_large"
	reasonEmptyFile        = "gdrive_empty_file"
	reasonExportFailed     = "gdrive_export_failed"
	reasonInvalidResponse  = "gdrive_invalid_response"
	reasonFetchFailed      = "gdrive_fetch_failed"
)

var reasonText = map[string]string{
	reasonPermissionDenied: "Permission to access the Google Drive file was denied",
	reasonNotFound:         "The Google Drive file was not found",
	reasonFileTooLarge:     "The Google Drive file exceeds the configured size limit",
	reasonEmptyFile:        "The Google Drive file is empty",
	reasonExportFailed:     "The Google document could not be exported (exports are limited to 10 MB)",
	reasonInvalidResponse:  "Google Drive returned an unexpected response",
	reasonFetchFailed:      "Failed to fetch the file from Google Drive",
}

// errorReason returns the English fallback text for a reason code.
func errorReason(code string) string {
	if text, ok := reasonText[code]; ok {
		return text
	}
	return reasonText[reasonFetchFailed]
}

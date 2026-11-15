package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
)

// The command-line client is built into the server image for each platform
// (docker/Dockerfile.app) and served from here, so a workspace downloads the
// CLI that matches its own server rather than upstream's. The binaries hold
// no secret, which is why both routes are public: a terminal can fetch them
// with curl before it has any credential.

// cliPlatforms are the platforms the image builds, with their file names.
var cliPlatforms = []struct {
	ID   string `json:"id"`
	File string `json:"file"`
}{
	{"windows-amd64", "gsknora-windows-amd64.exe"},
	{"darwin-arm64", "gsknora-darwin-arm64"},
	{"darwin-amd64", "gsknora-darwin-amd64"},
	{"linux-amd64", "gsknora-linux-amd64"},
	{"linux-arm64", "gsknora-linux-arm64"},
}

// cliDistDir is where the image puts the binaries; CLI_DIST_DIR overrides it.
func cliDistDir() string {
	if dir := strings.TrimSpace(os.Getenv("CLI_DIST_DIR")); dir != "" {
		return dir
	}
	return "cli-dist"
}

// ListCLIDownloads reports which platforms have a binary on this server.
func ListCLIDownloads(c *gin.Context) {
	type platform struct {
		ID   string `json:"id"`
		File string `json:"file"`
		Size int64  `json:"size"`
	}
	available := []platform{}
	for _, p := range cliPlatforms {
		if info, err := os.Stat(filepath.Join(cliDistDir(), p.File)); err == nil && info.Mode().IsRegular() {
			available = append(available, platform{ID: p.ID, File: p.File, Size: info.Size()})
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": available})
}

// DownloadCLI serves the binary of one platform (?platform=linux-amd64).
func DownloadCLI(c *gin.Context) {
	want := c.Query("platform")
	for _, p := range cliPlatforms {
		if p.ID != want {
			continue
		}
		path := filepath.Join(cliDistDir(), p.File)
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			_ = c.Error(apperrors.NewNotFoundError("this server has no CLI binary for " + p.ID))
			return
		}
		c.FileAttachment(path, p.File)
		return
	}
	_ = c.Error(apperrors.NewBadRequestError("unknown platform"))
}

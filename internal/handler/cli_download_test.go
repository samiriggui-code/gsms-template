package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/middleware"
)

func cliRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ErrorHandler())
	r.GET("/api/v1/cli/downloads", ListCLIDownloads)
	r.GET("/api/v1/cli/download", DownloadCLI)
	return r
}

func TestCLIDownloadsServeBuiltBinaries(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLI_DIST_DIR", dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "gsknora-linux-amd64"), []byte("ELF-binary"), 0o755))
	r := cliRouter()

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/cli/downloads", nil))
	require.Equal(t, http.StatusOK, w.Code)
	var list struct {
		Data []struct {
			ID   string `json:"id"`
			Size int64  `json:"size"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list.Data, 1, "only built platforms are listed")
	assert.Equal(t, "linux-amd64", list.Data[0].ID)
	assert.Equal(t, int64(10), list.Data[0].Size)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/cli/download?platform=linux-amd64", nil))
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "ELF-binary", w.Body.String())
	assert.Contains(t, w.Header().Get("Content-Disposition"), `filename="gsknora-linux-amd64"`)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/cli/download?platform=darwin-arm64", nil))
	assert.Equal(t, http.StatusNotFound, w.Code, "a platform not built on this server")

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/cli/download?platform=../../etc/passwd", nil))
	assert.Equal(t, http.StatusBadRequest, w.Code, "only known platforms, never a path")
}

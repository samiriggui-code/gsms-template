package service

import (
	"bytes"
	"context"
	stderrors "errors"
	"io"
	"mime/multipart"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// fakeFileService keeps saved bytes in memory.
type fakeFileService struct {
	saved     map[string][]byte
	saveErr   error
	seq       int
	tenantIDs []uint64
}

func (f *fakeFileService) CheckConnectivity(context.Context) error { return nil }

func (f *fakeFileService) SaveFile(context.Context, *multipart.FileHeader, uint64, string) (string, error) {
	panic("unexpected SaveFile")
}

func (f *fakeFileService) SaveBytes(_ context.Context, data []byte, tenantID uint64, fileName string, _ bool) (string, error) {
	if f.saveErr != nil {
		return "", f.saveErr
	}
	if f.saved == nil {
		f.saved = map[string][]byte{}
	}
	f.seq++
	key := "fake://tenant-" + fileName
	f.saved[key] = append([]byte(nil), data...)
	f.tenantIDs = append(f.tenantIDs, tenantID)
	return key, nil
}

func (f *fakeFileService) GetFile(_ context.Context, filePath string) (io.ReadCloser, error) {
	if data, ok := f.saved[filePath]; ok {
		return io.NopCloser(strings.NewReader(string(data))), nil
	}
	return nil, stderrors.New("fake file service: not found: " + filePath)
}

func (f *fakeFileService) GetFileURL(context.Context, string) (string, error) {
	panic("unexpected GetFileURL")
}

func (f *fakeFileService) DeleteFile(context.Context, string) error { return nil }

func (f *fakeFileService) CopyFile(context.Context, string, uint64, string) (string, error) {
	panic("unexpected CopyFile")
}

// bindCall records one Bind invocation for assertions.
type bindCall struct {
	ref       string
	ownerType string
	ownerID   string
	relation  string
}

// fakeCatalog captures Bind and Release calls; the other ResourceCatalog
// methods are no-op stubs.
type fakeCatalog struct {
	binds   []bindCall
	bindErr error
	// releaseRemaining maps a reference to the binding count left after the
	// release; a missing entry answers -1 ("not a catalog handle").
	releaseRemaining map[string]int64
	releaseErr       error
	releases         []string
	ownerRefs        map[string][]string
	listErr          error
}

var _ interfaces.ResourceCatalog = (*fakeCatalog)(nil)

func (c *fakeCatalog) Register(context.Context, uint64, string, interfaces.ResourceRegistration) (string, error) {
	return "", nil
}

func (c *fakeCatalog) ReuseByContentHash(context.Context, uint64, string) (string, bool, error) {
	return "", false, nil
}

func (c *fakeCatalog) Resolve(context.Context, string) (*types.StoredResource, error) {
	return nil, nil
}

func (c *fakeCatalog) ResolvePath(_ context.Context, v string) (string, *types.StoredResource, error) {
	return v, nil, nil
}

func (c *fakeCatalog) Bind(_ context.Context, ref, ownerType, ownerID, relation string) error {
	c.binds = append(c.binds, bindCall{ref, ownerType, ownerID, relation})
	return c.bindErr
}

func (c *fakeCatalog) MarkDeleted(context.Context, string) error { return nil }

func (c *fakeCatalog) Release(_ context.Context, ref, ownerType, ownerID string) (int64, error) {
	c.releases = append(c.releases, ref+"|"+ownerType+"|"+ownerID)
	if c.releaseErr != nil {
		return -1, c.releaseErr
	}
	if remaining, ok := c.releaseRemaining[ref]; ok {
		return remaining, nil
	}
	return -1, nil
}

func (c *fakeCatalog) ListReferencesByOwner(_ context.Context, _ string, ownerIDs ...string) ([]string, error) {
	if c.listErr != nil {
		return nil, c.listErr
	}
	var out []string
	for _, id := range ownerIDs {
		out = append(out, c.ownerRefs[id]...)
	}
	return out, nil
}

func (c *fakeCatalog) CreateAccessGrant(context.Context, string, time.Duration) (string, error) {
	return "", nil
}

func (c *fakeCatalog) ResolveAccessGrant(context.Context, string) (*types.StoredResource, error) {
	return nil, nil
}

// stagingFileService serves preloaded files and counts reads.
type stagingFileService struct {
	files    map[string][]byte
	getCalls map[string]int
}

func (f *stagingFileService) CheckConnectivity(context.Context) error { return nil }

func (f *stagingFileService) SaveFile(context.Context, *multipart.FileHeader, uint64, string) (string, error) {
	panic("unexpected SaveFile")
}

func (f *stagingFileService) SaveBytes(context.Context, []byte, uint64, string, bool) (string, error) {
	panic("unexpected SaveBytes")
}

func (f *stagingFileService) GetFile(_ context.Context, filePath string) (io.ReadCloser, error) {
	if f.getCalls == nil {
		f.getCalls = make(map[string]int)
	}
	f.getCalls[filePath]++
	return io.NopCloser(bytes.NewReader(f.files[filePath])), nil
}

func (f *stagingFileService) GetFileURL(context.Context, string) (string, error) {
	panic("unexpected GetFileURL")
}

func (f *stagingFileService) DeleteFile(context.Context, string) error { return nil }

func (f *stagingFileService) CopyFile(context.Context, string, uint64, string) (string, error) {
	panic("unexpected CopyFile")
}

// stagingTempDocDB opens an in-memory database with temporary documents.
func stagingTempDocDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.TemporaryDocument{}))
	return db
}

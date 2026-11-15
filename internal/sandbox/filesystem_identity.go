package sandbox

import (
	"context"
	"io"
	"strings"
)

// Only the server's skill installer may select the maintenance identity.
// Ordinary filesystem operations use the same account as shell/script exec.
type maintenanceFilesystemKey struct{}

func withMaintenanceFilesystem(ctx context.Context) context.Context {
	return context.WithValue(ctx, maintenanceFilesystemKey{}, true)
}

func remoteFileUser(ctx context.Context) string {
	if maintenance, _ := ctx.Value(maintenanceFilesystemKey{}).(bool); maintenance {
		return "root"
	}
	return DefaultSandboxExecUser
}

// cancelOnCloseBody releases a per-request timeout once the caller has
// finished reading the response body.
type cancelOnCloseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelOnCloseBody) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}

func isFilesystemContentRPC(path string) bool {
	if path == envdFilesRoute {
		return true
	}
	name, ok := strings.CutPrefix(path, "/filesystem.Filesystem/")
	if !ok {
		return false
	}
	return strings.HasPrefix(name, "Read") || strings.HasPrefix(name, "Write")
}

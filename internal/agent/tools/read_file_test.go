package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// read_file reads only capability-scoped addresses. A host path, a relative
// path or a retired skill:// address must be refused without touching disk.
func TestReadFileRefusesHostAndRetiredAddresses(t *testing.T) {
	secret := filepath.Join(t.TempDir(), "private.txt")
	require.NoError(t, os.WriteFile(secret, []byte("host secret"), 0o600))

	registry := NewToolRegistry()
	registry.RegisterTool(NewReadFileTool())
	for _, address := range []string{
		secret, "input/file.txt", "/workspace/output/report.md", "skill://allowed/SKILL.md", "sandbox:report.md",
	} {
		args, err := json.Marshal(ReadFileInput{Path: address})
		require.NoError(t, err)
		result, err := registry.ExecuteTool(context.Background(), ToolReadFile, args)
		require.NoError(t, err)
		require.False(t, result.Success, address)
		require.NotContains(t, result.Output, "host secret", address)
		require.NotContains(t, result.Error, "host secret", address)
	}
}

func TestReadFileWithoutSourcesExplainsEachScheme(t *testing.T) {
	tool := NewReadFileTool()
	for address, want := range map[string]string{
		"web://page-1":        "web page storage is unavailable",
		"attachment://doc-1":  "no readable attachments",
		"":                    "path is required",
		"resource://file-123": "",
	} {
		args, err := json.Marshal(ReadFileInput{Path: address})
		require.NoError(t, err)
		result, err := tool.Execute(context.Background(), args)
		require.NoError(t, err)
		require.False(t, result.Success, address)
		if want != "" {
			require.Contains(t, result.Error, want, address)
		}
	}
}

package workingcopygit

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func gitRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, exec.Command("git", "-C", dir, "init", "-q").Run())
	return dir
}

func TestRootAndRemote(t *testing.T) {
	ctx := context.Background()
	w := New()
	root := gitRepo(t)
	nested := filepath.Join(root, "cmd", "app")
	require.NoError(t, os.MkdirAll(nested, 0o755))

	got, err := w.Root(ctx, nested)
	require.NoError(t, err)
	assert.Equal(t, root, got)

	_, err = w.RemoteURL(ctx, root)
	require.ErrorIs(t, err, entities.ErrNoRepositoryRemote)

	require.NoError(t, exec.Command("git", "-C", root, "remote", "add", "origin", "https://gitlab.example.com/team/api.git").Run())
	remote, err := w.RemoteURL(ctx, root)
	require.NoError(t, err)
	assert.Equal(t, "https://gitlab.example.com/team/api.git", remote)

	_, err = w.Root(ctx, t.TempDir())
	require.ErrorIs(t, err, entities.ErrNotGitRepository)
}

// Существующий файл не перезаписывается.
func TestWriteFileKeepsExisting(t *testing.T) {
	ctx := context.Background()
	w := New()
	root := t.TempDir()
	file := entities.SetupFile{Path: ".github/workflows/stapel.yml", Content: "name: stapel\n"}

	_, found, err := w.ReadFile(ctx, root, file.Path)
	require.NoError(t, err)
	assert.False(t, found)

	require.NoError(t, w.WriteFile(ctx, root, file))
	content, found, err := w.ReadFile(ctx, root, file.Path)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, file.Content, content)

	require.Error(t, w.WriteFile(ctx, root, entities.SetupFile{Path: file.Path, Content: "other"}))
	content, _, _ = w.ReadFile(ctx, root, file.Path)
	assert.Equal(t, file.Content, content)
}

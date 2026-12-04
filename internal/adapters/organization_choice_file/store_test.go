package organizationchoicefile

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func withTempConfigDir(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir, err := os.UserConfigDir()
	require.NoError(t, err)
	return dir
}

func TestStore_SaveLoadClear(t *testing.T) {
	withTempConfigDir(t)
	store := New()
	ctx := context.Background()

	got, err := store.Load(ctx)
	require.NoError(t, err)
	assert.Nil(t, got)

	choice := entities.OrganizationChoice{ID: "id-nomad", Name: "NomadVisa"}
	require.NoError(t, store.Save(ctx, choice))
	got, err = store.Load(ctx)
	require.NoError(t, err)
	assert.Equal(t, &choice, got)

	require.NoError(t, store.Clear(ctx))
	require.NoError(t, store.Clear(ctx))
	got, err = store.Load(ctx)
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestStore_Load_BrokenFileIsAnError(t *testing.T) {
	dir := withTempConfigDir(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "paas-cli"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "paas-cli", "organization"), []byte("not json"), 0o600))

	_, err := New().Load(context.Background())

	assert.ErrorContains(t, err, "stapel org use")
}

// Package workingcopygit — выходной адаптер: рабочая копия репозитория на
// диске для команды init (TRA-586). Корень и адрес origin спрашивает у git.
package workingcopygit

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	servicefile "github.com/TraumTech/paas-cli/internal/adapters/service_file"
	"github.com/TraumTech/paas-cli/internal/entities"
)

type WorkingCopy struct{}

func New() *WorkingCopy { return &WorkingCopy{} }

func (w *WorkingCopy) Root(ctx context.Context, dir string) (string, error) {
	out, err := git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", entities.ErrNotGitRepository
	}
	return out, nil
}

func (w *WorkingCopy) RemoteURL(ctx context.Context, root string) (string, error) {
	out, err := git(ctx, root, "remote", "get-url", "origin")
	if err != nil || out == "" {
		return "", entities.ErrNoRepositoryRemote
	}
	return out, nil
}

func (w *WorkingCopy) ReadFile(_ context.Context, root, path string) (string, bool, error) {
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(content), true, nil
}

func (w *WorkingCopy) ServiceFile(root string) (string, bool) {
	return servicefile.Resolve(root)
}

// WriteFile не перезаписывает существующий файл: O_EXCL ловит и появившийся
// между планом и записью.
func (w *WorkingCopy) WriteFile(_ context.Context, root string, file entities.SetupFile) error {
	target := filepath.Join(root, filepath.FromSlash(file.Path))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(file.Content); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

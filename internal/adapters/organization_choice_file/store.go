// Package organizationchoicefile — выбор организации, сохранённый `stapel org
// use` (TRA-588): файл рядом с сохранённым входом
// (<UserConfigDir>/paas-cli/organization), JSON {"id","name"}.
package organizationchoicefile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/TraumTech/paas-cli/internal/entities"
)

type Store struct{}

func New() *Store {
	return &Store{}
}

func (s *Store) Save(_ context.Context, choice entities.OrganizationChoice) error {
	path, err := choicePath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("создание каталога %s: %w", dir, err)
	}
	payload, err := json.Marshal(choice)
	if err != nil {
		return fmt.Errorf("подготовка выбора организации: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".organization-*.tmp")
	if err != nil {
		return fmt.Errorf("создание временного файла: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(append(payload, '\n')); err != nil {
		tmp.Close()
		return fmt.Errorf("запись выбора организации: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("закрытие временного файла: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("сохранение выбора организации в %s: %w", path, err)
	}
	return nil
}

// Load возвращает nil без ошибки, когда выбора нет; нечитаемый файл — ошибка,
// чтобы команды не ушли молча в личную организацию.
func (s *Store) Load(_ context.Context) (*entities.OrganizationChoice, error) {
	path, err := choicePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("чтение выбора организации из %s: %w", path, err)
	}
	var choice entities.OrganizationChoice
	if err := json.Unmarshal(data, &choice); err != nil || choice.ID == "" {
		return nil, fmt.Errorf("выбор организации в %s не разбирается — выберите заново: `stapel org use <имя>`", path)
	}
	return &choice, nil
}

func (s *Store) Clear(_ context.Context) error {
	path, err := choicePath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("удаление выбора организации %s: %w", path, err)
	}
	return nil
}

func choicePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("конфиг-директория пользователя недоступна: %w", err)
	}
	return filepath.Join(dir, "paas-cli", "organization"), nil
}

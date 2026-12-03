package usecases

import (
	"context"

	"github.com/TraumTech/paas-cli/internal/entities"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=dependencies_init_mock_test.go -package=usecases github.com/TraumTech/paas-cli/internal/usecases WorkingCopy,RepositoryHosting,ServiceRegistrar

// WorkingCopy — рабочая копия репозитория, в которой запущен init (TRA-586).
type WorkingCopy interface {
	// Root — корень репозитория; entities.ErrNotGitRepository вне его.
	Root(ctx context.Context, dir string) (string, error)
	// RemoteURL — адрес origin; entities.ErrNoRepositoryRemote, когда его нет.
	RemoteURL(ctx context.Context, root string) (string, error)
	// ReadFile — файл от корня; found=false, когда файла нет.
	ReadFile(ctx context.Context, root, path string) (content string, found bool, err error)
	// ServiceFile — файл сервиса корня (stapel.toml или прежний paas.toml).
	ServiceFile(root string) (path string, found bool)
	WriteFile(ctx context.Context, root string, file entities.SetupFile) error
}

// RepositoryHosting — что организация подключила на хостингах кода.
type RepositoryHosting interface {
	Repositories(ctx context.Context) ([]entities.HostedRepository, error)
	Connections(ctx context.Context) ([]entities.HostingConnection, error)
}

// ServiceRegistrar заводит сервис поверх своего репозитория без ветки
// подготовки: файлы в рабочую копию кладёт сам init.
type ServiceRegistrar interface {
	// CreateFromRepository возвращает entities.ErrServiceNameTaken, когда имя занято.
	CreateFromRepository(ctx context.Context, name, repository string) (*entities.RegisteredService, error)
	// ServiceByRepository — имя сервиса, к которому привязан репозиторий; пусто — не найден.
	ServiceByRepository(ctx context.Context, repositoryURL string) (string, error)
}

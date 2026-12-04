package usecases

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// InitServiceUseCase подключает готовый репозиторий к платформе из терминала
// (TRA-586): заводит сервис поверх него и кладёт в рабочую копию файл сервиса
// и конвейер сборки. Существующие файлы не перезаписывает.
type InitServiceUseCase struct {
	workingCopy WorkingCopy
	manifests   ManifestReader
	hosting     RepositoryHosting
	registrar   ServiceRegistrar
	// apiURL — адрес платформы для конвейера GitLab.
	apiURL string
	// signedIn — выполнен ли вход: без него команда на платформу не ходит.
	signedIn bool
}

func NewInitService(w WorkingCopy, m ManifestReader, h RepositoryHosting, r ServiceRegistrar, apiURL string, signedIn bool) *InitServiceUseCase {
	return &InitServiceUseCase{workingCopy: w, manifests: m, hosting: h, registrar: r, apiURL: apiURL, signedIn: signedIn}
}

type InitServiceInput struct {
	Dir string
	// Name — имя сервиса; пусто — из файла сервиса, а без него — имя репозитория.
	Name string
	// ListenPort — порт сервиса; 0 — из EXPOSE в Dockerfile, без него 8080.
	ListenPort int
}

// InitServicePlan — что команда создаст; показывается до подтверждения.
type InitServicePlan struct {
	Repository entities.RepositoryRemote
	Service    string
	// ListenPort и PortFromDockerfile — только когда создаётся файл сервиса.
	ListenPort         int
	PortFromDockerfile bool
	Files              []entities.SetupFile
	// Kept — файлы, которые уже есть и остаются как есть.
	Kept []string
	// PipelineKept — конвейер хостинга уже есть: шаги платформы в него
	// владелец добавляет сам.
	PipelineKept bool
}

type InitServiceConfirmFunc func(plan InitServicePlan) (bool, error)

type InitServiceResult struct {
	// AlreadyConnected — репозиторий уже привязан к сервису: ничего не менялось.
	AlreadyConnected bool
	// Service при AlreadyConnected несёт только имя, и то если оно нашлось.
	Service entities.RegisteredService
	Plan    InitServicePlan
}

func (uc *InitServiceUseCase) Execute(ctx context.Context, in InitServiceInput, confirm InitServiceConfirmFunc) (*InitServiceResult, error) {
	root, err := uc.workingCopy.Root(ctx, in.Dir)
	if err != nil {
		return nil, err
	}
	dockerfile, found, err := uc.workingCopy.ReadFile(ctx, root, entities.DockerfileName)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, entities.ErrDockerfileMissing
	}
	if !uc.signedIn {
		return nil, entities.ErrNoSession
	}
	rawRemote, err := uc.workingCopy.RemoteURL(ctx, root)
	if err != nil {
		return nil, err
	}
	remote, err := entities.ParseRepositoryRemote(rawRemote)
	if err != nil {
		return nil, err
	}

	hosted, err := uc.findHosted(ctx, remote)
	if err != nil {
		return nil, err
	}
	if hosted.Attached {
		name, err := uc.registrar.ServiceByRepository(ctx, hosted.URL)
		if err != nil {
			return nil, err
		}
		return &InitServiceResult{AlreadyConnected: true, Service: entities.RegisteredService{Name: name}, Plan: InitServicePlan{Repository: remote}}, nil
	}

	plan, err := uc.plan(ctx, root, remote, dockerfile, in)
	if err != nil {
		return nil, err
	}
	ok, err := confirm(*plan)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, entities.ErrInitCancelled
	}

	service, err := uc.registrar.CreateFromRepository(ctx, plan.Service, remote.FullName)
	if err != nil {
		return nil, err
	}
	for _, file := range plan.Files {
		if err := uc.workingCopy.WriteFile(ctx, root, file); err != nil {
			return nil, fmt.Errorf("сервис %s заведён, но файл %s записать не удалось: %w", service.Name, file.Path, err)
		}
	}
	return &InitServiceResult{Service: *service, Plan: *plan}, nil
}

// findHosted ищет репозиторий среди видимых платформе; не найден — объясняет,
// что подключить (AC-6).
func (uc *InitServiceUseCase) findHosted(ctx context.Context, remote entities.RepositoryRemote) (*entities.HostedRepository, error) {
	repositories, err := uc.hosting.Repositories(ctx)
	if err != nil {
		return nil, err
	}
	for _, repository := range repositories {
		if repository.Is(remote) {
			return &repository, nil
		}
	}
	connections, err := uc.hosting.Connections(ctx)
	if err != nil {
		return nil, err
	}
	return nil, entities.NewRepositoryNotVisibleError(remote, connections)
}

func (uc *InitServiceUseCase) plan(ctx context.Context, root string, remote entities.RepositoryRemote, dockerfile string, in InitServiceInput) (*InitServicePlan, error) {
	if in.ListenPort < 0 || in.ListenPort > 65535 {
		return nil, entities.ErrInvalidListenPort
	}
	plan := &InitServicePlan{Repository: remote, Service: in.Name}

	serviceFile, hasServiceFile := uc.workingCopy.ServiceFile(root)
	if hasServiceFile {
		manifest, err := uc.manifests.Read(ctx, serviceFile)
		if err != nil {
			return nil, err
		}
		declared, err := manifest.ServiceName()
		if err != nil {
			return nil, err
		}
		if plan.Service != "" && plan.Service != declared {
			return nil, fmt.Errorf("в файле сервиса %s имя %q, а флагом --name задано %q — оставьте одно", serviceFile, declared, plan.Service)
		}
		plan.Service = declared
		plan.Kept = append(plan.Kept, filepath.Base(serviceFile))
	}
	if plan.Service == "" {
		plan.Service = entities.ServiceNameFromRepository(remote.Name())
	}
	if err := entities.ValidateServiceName(plan.Service); err != nil {
		return nil, err
	}
	if !hasServiceFile {
		plan.ListenPort = in.ListenPort
		if plan.ListenPort == 0 {
			plan.ListenPort, plan.PortFromDockerfile = entities.DockerfileListenPort(dockerfile)
		}
		plan.Files = append(plan.Files, entities.NewServiceFile(plan.Service, plan.ListenPort))
	}

	pipeline := entities.NewPipelineFile(remote, uc.apiURL)
	_, hasPipeline, err := uc.workingCopy.ReadFile(ctx, root, pipeline.Path)
	if err != nil {
		return nil, err
	}
	if hasPipeline {
		plan.Kept = append(plan.Kept, pipeline.Path)
		plan.PipelineKept = true
	} else {
		plan.Files = append(plan.Files, pipeline)
	}
	return plan, nil
}

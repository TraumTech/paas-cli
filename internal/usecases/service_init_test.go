package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
)

const (
	initRoot   = "/work/shop"
	initOrigin = "git@github.com:acme/shop-backend.git"
	initAPIURL = "https://api.stapel.sh"
)

type initFixture struct {
	workingCopy *MockWorkingCopy
	manifests   *MockManifestReader
	hosting     *MockRepositoryHosting
	registrar   *MockServiceRegistrar
	// plans — что команда показала на подтверждение.
	plans   []InitServicePlan
	confirm bool
}

func newInitFixture(t *testing.T) *initFixture {
	t.Helper()
	ctrl := gomock.NewController(t)
	return &initFixture{
		workingCopy: NewMockWorkingCopy(ctrl),
		manifests:   NewMockManifestReader(ctrl),
		hosting:     NewMockRepositoryHosting(ctrl),
		registrar:   NewMockServiceRegistrar(ctrl),
		confirm:     true,
	}
}

func (f *initFixture) run(signedIn bool, in InitServiceInput) (*InitServiceResult, error) {
	uc := NewInitService(f.workingCopy, f.manifests, f.hosting, f.registrar, initAPIURL, signedIn)
	in.Dir = "."
	return uc.Execute(context.Background(), in, func(plan InitServicePlan) (bool, error) {
		f.plans = append(f.plans, plan)
		return f.confirm, nil
	})
}

func (f *initFixture) repository(dockerfile string) {
	f.workingCopy.EXPECT().Root(gomock.Any(), ".").Return(initRoot, nil)
	f.workingCopy.EXPECT().ReadFile(gomock.Any(), initRoot, "Dockerfile").Return(dockerfile, true, nil)
}

func (f *initFixture) visible(attached bool) {
	f.workingCopy.EXPECT().RemoteURL(gomock.Any(), initRoot).Return(initOrigin, nil)
	f.hosting.EXPECT().Repositories(gomock.Any()).Return([]entities.HostedRepository{
		{FullName: "acme/other", URL: "https://github.com/acme/other"},
		{FullName: "acme/shop-backend", URL: "https://github.com/acme/shop-backend", Attached: attached},
	}, nil)
}

func (f *initFixture) cleanWorkingCopy() {
	f.workingCopy.EXPECT().ServiceFile(initRoot).Return(initRoot+"/stapel.toml", false)
	f.workingCopy.EXPECT().ReadFile(gomock.Any(), initRoot, ".github/workflows/stapel.yml").Return("", false, nil)
}

// TRA-586/AC-1, AC-2: план показан до изменений; после согласия сервис заведён,
// файлы созданы, порт взят из EXPOSE.
func TestInitService_CreatesServiceAndFiles(t *testing.T) {
	f := newInitFixture(t)
	f.repository("FROM node:22\nEXPOSE 3000\nCMD [\"node\", \"server.js\"]\n")
	f.visible(false)
	f.cleanWorkingCopy()
	var written []entities.SetupFile
	created := f.registrar.EXPECT().CreateFromRepository(gomock.Any(), "shop-backend", "acme/shop-backend").
		Return(&entities.RegisteredService{ID: "01a2", Name: "shop-backend"}, nil)
	f.workingCopy.EXPECT().WriteFile(gomock.Any(), initRoot, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, file entities.SetupFile) error {
			written = append(written, file)
			return nil
		}).Times(2).After(created)

	result, err := f.run(true, InitServiceInput{})

	require.NoError(t, err)
	require.Len(t, f.plans, 1)
	plan := f.plans[0]
	assert.Equal(t, "shop-backend", plan.Service)
	assert.Equal(t, 3000, plan.ListenPort)
	assert.True(t, plan.PortFromDockerfile)
	require.Len(t, written, 2)
	assert.Equal(t, "stapel.toml", written[0].Path)
	assert.Contains(t, written[0].Content, `name = "shop-backend"`)
	assert.Contains(t, written[0].Content, "listen = 3000")
	assert.Equal(t, ".github/workflows/stapel.yml", written[1].Path)
	assert.Contains(t, written[1].Content, "stapel builds publish")
	assert.Equal(t, "https://stapel.sh/services/01a2", result.Service.URL())
}

// AC-1: отказ на подтверждении ничего не создаёт.
func TestInitService_DeclinedCreatesNothing(t *testing.T) {
	f := newInitFixture(t)
	f.confirm = false
	f.repository("FROM scratch\n")
	f.visible(false)
	f.cleanWorkingCopy()

	_, err := f.run(true, InitServiceInput{})

	require.ErrorIs(t, err, entities.ErrInitCancelled)
	assert.Equal(t, 8080, f.plans[0].ListenPort)
	assert.False(t, f.plans[0].PortFromDockerfile)
}

// AC-4: без Dockerfile — отказ до похода на платформу, файлы не создаются.
func TestInitService_NoDockerfile(t *testing.T) {
	f := newInitFixture(t)
	f.workingCopy.EXPECT().Root(gomock.Any(), ".").Return(initRoot, nil)
	f.workingCopy.EXPECT().ReadFile(gomock.Any(), initRoot, "Dockerfile").Return("", false, nil)

	_, err := f.run(true, InitServiceInput{})

	require.ErrorIs(t, err, entities.ErrDockerfileMissing)
	assert.Empty(t, f.plans)
}

// AC-5: повтор в подключённом репозитории ничего не меняет и не спрашивает.
func TestInitService_AlreadyConnected(t *testing.T) {
	f := newInitFixture(t)
	f.repository("FROM scratch\n")
	f.visible(true)
	f.registrar.EXPECT().ServiceByRepository(gomock.Any(), "https://github.com/acme/shop-backend").Return("shop", nil)

	result, err := f.run(true, InitServiceInput{})

	require.NoError(t, err)
	assert.True(t, result.AlreadyConnected)
	assert.Equal(t, "shop", result.Service.Name)
	assert.Empty(t, f.plans)
}

// AC-6: репозиторий платформе не виден — названо, что подключить, и где.
func TestInitService_HostingNotConnected(t *testing.T) {
	f := newInitFixture(t)
	f.repository("FROM scratch\n")
	f.workingCopy.EXPECT().RemoteURL(gomock.Any(), initRoot).Return(initOrigin, nil)
	f.hosting.EXPECT().Repositories(gomock.Any()).Return(nil, nil)
	f.hosting.EXPECT().Connections(gomock.Any()).Return([]entities.HostingConnection{{Provider: "github", AccountLogin: "other"}}, nil)

	_, err := f.run(true, InitServiceInput{})

	var notVisible *entities.RepositoryNotVisibleError
	require.ErrorAs(t, err, &notVisible)
	assert.False(t, notVisible.AccountConnected)
	assert.Contains(t, err.Error(), "github.com/acme")
	assert.Contains(t, err.Error(), "https://stapel.sh/connections")
	assert.Empty(t, f.plans)
}

// AC-7: без входа команда на платформу не ходит и предлагает войти.
func TestInitService_NotSignedIn(t *testing.T) {
	f := newInitFixture(t)
	f.repository("FROM scratch\n")

	_, err := f.run(false, InitServiceInput{})

	require.ErrorIs(t, err, entities.ErrNoSession)
	assert.Contains(t, err.Error(), "stapel auth login")
}

// Существующие файлы не перезаписываются: имя берётся из файла сервиса, а
// создаётся только недостающее.
func TestInitService_KeepsExistingFiles(t *testing.T) {
	f := newInitFixture(t)
	f.repository("FROM scratch\nEXPOSE 3000\n")
	f.visible(false)
	f.workingCopy.EXPECT().ServiceFile(initRoot).Return(initRoot+"/stapel.toml", true)
	f.manifests.EXPECT().Read(gomock.Any(), initRoot+"/stapel.toml").
		Return(&entities.Manifest{Service: &entities.ManifestService{Name: "shop"}}, nil)
	f.workingCopy.EXPECT().ReadFile(gomock.Any(), initRoot, ".github/workflows/stapel.yml").Return("name: stapel\n", true, nil)
	f.registrar.EXPECT().CreateFromRepository(gomock.Any(), "shop", "acme/shop-backend").
		Return(&entities.RegisteredService{ID: "01a2", Name: "shop"}, nil)

	result, err := f.run(true, InitServiceInput{})

	require.NoError(t, err)
	assert.Empty(t, result.Plan.Files)
	assert.Equal(t, []string{"stapel.toml", ".github/workflows/stapel.yml"}, result.Plan.Kept)
	assert.True(t, result.Plan.PipelineKept)
}

// Занятое имя — отказ платформы до записи файлов.
func TestInitService_NameTakenWritesNothing(t *testing.T) {
	f := newInitFixture(t)
	f.repository("FROM scratch\n")
	f.visible(false)
	f.cleanWorkingCopy()
	f.registrar.EXPECT().CreateFromRepository(gomock.Any(), "api", "acme/shop-backend").Return(nil, entities.ErrServiceNameTaken)

	_, err := f.run(true, InitServiceInput{Name: "api", ListenPort: 9000})

	require.ErrorIs(t, err, entities.ErrServiceNameTaken)
	assert.Equal(t, 9000, f.plans[0].ListenPort)
}

package entities

import (
	_ "embed"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	DockerfileName    = "Dockerfile"
	ServiceFileName   = "stapel.toml"
	DefaultListenPort = 8080

	githubHost         = "github.com"
	gitlabDefaultHost  = "gitlab.com"
	providerGitHub     = "github"
	githubPipelinePath = ".github/workflows/stapel.yml"
	gitlabPipelinePath = ".gitlab-ci.yml"

	connectionsURL = PlatformUIURL + "/connections"
)

// Конвейеры — те же, что платформа кладёт в репозиторий сама (paas-repositories,
// заготовка setup): правим там — переносим сюда.
var (
	//go:embed setup/github.yml
	githubPipeline string
	//go:embed setup/gitlab.yml
	gitlabPipeline string
)

var (
	ErrNotGitRepository   = newDomainError("здесь нет git-репозитория — выполните команду в каталоге своего репозитория")
	ErrNoRepositoryRemote = newDomainError("у репозитория нет адреса на хостинге (remote origin) — платформа подключает репозитории GitHub и GitLab")
	ErrDockerfileMissing  = newDomainError("в корне репозитория нет Dockerfile — платформа собирает сервис из него; добавьте Dockerfile и повторите. Ничего не создано")
	ErrInvalidServiceName = newDomainError("имя сервиса — строчные латинские буквы, цифры и дефис (например shop-backend); задайте его флагом --name")
	ErrInvalidListenPort  = newDomainError("порт сервиса — число от 1 до 65535")
	ErrInitCancelled      = newDomainError("отменено — ничего не создано")
)

// RepositoryRemote — где репозиторий рабочей копии лежит на хостинге.
type RepositoryRemote struct {
	Host string
	// FullName — «владелец/имя»; у GitLab владелец бывает вложенной группой.
	FullName string
}

var scpRemoteRe = regexp.MustCompile(`^(?:[^@/]+@)?([^:/]+):(.+)$`)

// ParseRepositoryRemote разбирает адрес origin: https, ssh:// и git@host:path.
func ParseRepositoryRemote(raw string) (RepositoryRemote, error) {
	raw = strings.TrimSpace(raw)
	var host, path string
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return RepositoryRemote{}, ErrNoRepositoryRemote
		}
		host, path = u.Hostname(), u.Path
	} else if m := scpRemoteRe.FindStringSubmatch(raw); m != nil {
		host, path = m[1], m[2]
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || !strings.Contains(path, "/") {
		return RepositoryRemote{}, ErrNoRepositoryRemote
	}
	return RepositoryRemote{Host: strings.ToLower(host), FullName: path}, nil
}

func (r RepositoryRemote) String() string { return r.Host + "/" + r.FullName }

// Name — имя репозитория без владельца.
func (r RepositoryRemote) Name() string {
	return r.FullName[strings.LastIndex(r.FullName, "/")+1:]
}

func (r RepositoryRemote) owner() string {
	return r.FullName[:strings.LastIndex(r.FullName, "/")]
}

func (r RepositoryRemote) onGitHub() bool { return r.Host == githubHost }

// HostedRepository — репозиторий, видимый платформе через подключения организации.
type HostedRepository struct {
	FullName string
	URL      string
	// Attached — уже привязан к сервису организации.
	Attached bool
}

func (h HostedRepository) Is(remote RepositoryRemote) bool {
	u, err := url.Parse(h.URL)
	return err == nil && strings.EqualFold(u.Hostname(), remote.Host) && strings.EqualFold(h.FullName, remote.FullName)
}

// HostingConnection — подключение организации к хостингу кода.
type HostingConnection struct {
	Provider     string
	AccountLogin string
	// InstanceURL — адрес инстанса GitLab; пусто — gitlab.com.
	InstanceURL string
}

func (c HostingConnection) host() string {
	if c.Provider == providerGitHub {
		return githubHost
	}
	if u, err := url.Parse(c.InstanceURL); err == nil && u.Hostname() != "" {
		return strings.ToLower(u.Hostname())
	}
	return gitlabDefaultHost
}

func (c HostingConnection) owns(remote RepositoryRemote) bool {
	if c.host() != remote.Host {
		return false
	}
	owner, login := strings.ToLower(remote.owner()), strings.ToLower(c.AccountLogin)
	return owner == login || strings.HasPrefix(owner, login+"/")
}

// RepositoryNotVisibleError — платформа не видит репозиторий рабочей копии
// (TRA-586/AC-6): называет, что подключить, и где.
type RepositoryNotVisibleError struct {
	Remote RepositoryRemote
	// AccountConnected — владелец репозитория подключён, но сам репозиторий
	// подключению не виден.
	AccountConnected bool
}

func (e *RepositoryNotVisibleError) Error() string {
	owner := e.Remote.Host + "/" + e.Remote.owner()
	switch {
	case e.AccountConnected && e.Remote.onGitHub():
		return fmt.Sprintf("платформа не видит репозиторий %s: аккаунт %s подключён, но приложению Stapel не выдан доступ к этому репозиторию. Добавьте репозиторий в настройках приложения на GitHub — ссылка на странице подключений: %s",
			e.Remote, owner, connectionsURL)
	case e.AccountConnected:
		return fmt.Sprintf("платформа не видит репозиторий %s: группа %s подключена, но её токену репозиторий не виден. Проверьте подключение: %s",
			e.Remote, owner, connectionsURL)
	case e.Remote.onGitHub():
		return fmt.Sprintf("репозиторий %s лежит в аккаунте GitHub, не подключённом к организации. Подключите %s (установите приложение Stapel и выдайте доступ к репозиторию): %s",
			e.Remote, owner, connectionsURL)
	default:
		return fmt.Sprintf("репозиторий %s лежит на хостинге, не подключённом к организации. Платформа работает с GitHub и GitLab: если это GitLab, подключите группу %s: %s",
			e.Remote, owner, connectionsURL)
	}
}

// NewRepositoryNotVisibleError выясняет по подключениям организации, чего не хватает.
func NewRepositoryNotVisibleError(remote RepositoryRemote, connections []HostingConnection) *RepositoryNotVisibleError {
	e := &RepositoryNotVisibleError{Remote: remote}
	for _, c := range connections {
		if c.owns(remote) {
			e.AccountConnected = true
		}
	}
	return e
}

var (
	exposeRe      = regexp.MustCompile(`(?im)^[ \t]*EXPOSE[ \t]+(\d+)`)
	serviceNameRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// DockerfileListenPort — последний EXPOSE (в многоэтапной сборке он относится
// к итоговому образу); found=false — EXPOSE нет, берётся порт по умолчанию.
func DockerfileListenPort(dockerfile string) (port int, found bool) {
	matches := exposeRe.FindAllStringSubmatch(dockerfile, -1)
	if len(matches) == 0 {
		return DefaultListenPort, false
	}
	port, err := strconv.Atoi(matches[len(matches)-1][1])
	if err != nil || port < 1 || port > 65535 {
		return DefaultListenPort, false
	}
	return port, true
}

func ValidateServiceName(name string) error {
	if !serviceNameRe.MatchString(name) {
		return ErrInvalidServiceName
	}
	return nil
}

// ServiceNameFromRepository — имя сервиса по умолчанию: имя репозитория,
// приведённое к правилам имён (My_App → my-app).
func ServiceNameFromRepository(repository string) string {
	name := regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(repository), "-")
	return strings.Trim(name, "-")
}

// SetupFile — файл, который init кладёт в рабочую копию; Path — от корня репозитория.
type SetupFile struct {
	Path    string
	Purpose string
	Content string
}

func NewServiceFile(service string, port int) SetupFile {
	return SetupFile{
		Path:    ServiceFileName,
		Purpose: "файл сервиса",
		Content: fmt.Sprintf(`# stapel.toml — файл сервиса для платформы: под каким именем сервис заведён и
# что он слушает. Команду запуска платформа берёт из образа (ENTRYPOINT и CMD
# Dockerfile); поле command нужно, только если из одного образа запускается
# несколько процессов.
[service]
name = %q

[[processes]]
name = %q
listen = %d
`, service, service, port),
	}
}

// NewPipelineFile — конвейер сборки для хостинга репозитория: собирает образ из
// Dockerfile и публикует сборку на платформе.
func NewPipelineFile(remote RepositoryRemote, apiURL string) SetupFile {
	if remote.onGitHub() {
		return SetupFile{Path: githubPipelinePath, Purpose: "сборка в GitHub Actions", Content: githubPipeline}
	}
	return SetupFile{
		Path:    gitlabPipelinePath,
		Purpose: "сборка в GitLab CI",
		Content: strings.ReplaceAll(gitlabPipeline, "__STAPEL_API_URL__", apiURL),
	}
}

var ErrServiceNameTaken = newDomainError("сервис с таким именем в организации уже есть — задайте другое имя флагом --name. Ничего не создано")

// RegisteredService — сервис, заведённый командой init.
type RegisteredService struct {
	ID   string
	Name string
}

// URL — страница сервиса в интерфейсе платформы.
func (s RegisteredService) URL() string { return PlatformUIURL + "/services/" + s.ID }

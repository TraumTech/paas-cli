// Package serviceinithttp — выходной адаптер команды init (TRA-586): что
// организация подключила на хостингах кода и создание сервиса поверх своего
// репозитория.
package serviceinithttp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapi"
)

// Текст отказа платформы при занятом имени: 409 у создания сервиса бывает и по
// другим причинам, их платформа объясняет сама.
const nameTakenDetail = "service name already taken"

type Source struct {
	client *platformapi.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Source, error) {
	client, err := platformapi.NewClientWithResponses(baseURL, platformapi.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Source{client: client}, nil
}

func (s *Source) Repositories(ctx context.Context) ([]entities.HostedRepository, error) {
	resp, err := s.client.ListScmRepositoriesWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	repositories := make([]entities.HostedRepository, 0, len(resp.JSON200.Repositories))
	for _, r := range resp.JSON200.Repositories {
		repositories = append(repositories, entities.HostedRepository{FullName: r.FullName, URL: r.RepoUrl, Attached: r.Attached})
	}
	return repositories, nil
}

func (s *Source) Connections(ctx context.Context) ([]entities.HostingConnection, error) {
	resp, err := s.client.ListScmConnectionsWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	connections := make([]entities.HostingConnection, 0, len(resp.JSON200.Connections))
	for _, c := range resp.JSON200.Connections {
		connection := entities.HostingConnection{Provider: c.Provider, AccountLogin: c.AccountLogin}
		if c.InstanceUrl != nil {
			connection.InstanceURL = *c.InstanceUrl
		}
		connections = append(connections, connection)
	}
	return connections, nil
}

func (s *Source) CreateFromRepository(ctx context.Context, name, repository string) (*entities.RegisteredService, error) {
	localSetup := true
	resp, err := s.client.CreateServiceWithResponse(ctx, platformapi.CreateServiceJSONRequestBody{
		Name:       name,
		Repository: &repository,
		LocalSetup: &localSetup,
	})
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() == http.StatusConflict && strings.Contains(string(resp.Body), nameTakenDetail) {
		return nil, entities.ErrServiceNameTaken
	}
	if resp.StatusCode() != http.StatusCreated || resp.JSON201 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	return &entities.RegisteredService{ID: resp.JSON201.Id.String(), Name: resp.JSON201.Name}, nil
}

func (s *Source) ServiceByRepository(ctx context.Context, repositoryURL string) (string, error) {
	resp, err := s.client.ListServicesWithResponse(ctx, nil)
	if err != nil {
		return "", platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return "", platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	for _, service := range *resp.JSON200 {
		if service.RepoUrl != nil && strings.EqualFold(*service.RepoUrl, repositoryURL) {
			return service.Name, nil
		}
	}
	return "", nil
}

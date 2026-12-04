// Package organizationdirectoryhttp — выходной адаптер: организации, где
// пользователь участник (TRA-588). Ходит клиентом без заголовка организации:
// перечень должен отвечать и тогда, когда сохранённый выбор устарел.
package organizationdirectoryhttp

import (
	"context"
	"fmt"
	"net/http"

	"github.com/TraumTech/paas-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/pkg/platformapi"
)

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

func (s *Source) Organizations(ctx context.Context) ([]entities.Organization, error) {
	resp, err := s.client.ListOrganizationsWithResponse(ctx)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, platformhttp.StatusError(resp.StatusCode(), resp.Status(), resp.Body)
	}
	organizations := make([]entities.Organization, 0, len(resp.JSON200.Organizations))
	for _, o := range resp.JSON200.Organizations {
		organizations = append(organizations, entities.Organization{ID: o.Id.String(), Name: o.Name, Personal: o.Personal})
	}
	return organizations, nil
}

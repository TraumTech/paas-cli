package app

import (
	"net/http"

	"github.com/TraumTech/paas-cli/internal/entities"
)

const (
	// envOrganizationID — организация, в которой работает CLI (TRA-506). Выбор
	// у каждого клиента свой: интерфейс и агент от него не переключаются.
	envOrganizationID  = "ORGANIZATION_ID"
	organizationHeader = "X-Organization-Id"
)

// resolveOrganization — единственное место, где решается, в какой организации
// пойдут команды (TRA-588): переменная окружения важнее сохранённого `stapel
// org use`; сохранённый выбор принадлежит входу пользователя и токену сервиса
// или CI не достаётся; иначе — личная организация.
func resolveOrganization(envID string, userLogin bool, saved *entities.OrganizationChoice) entities.OrganizationScope {
	switch {
	case envID != "":
		return entities.OrganizationScope{ID: envID, Source: entities.OrganizationFromEnv}
	case userLogin && saved != nil:
		return entities.OrganizationScope{ID: saved.ID, Source: entities.OrganizationSaved}
	}
	return entities.OrganizationScope{Source: entities.OrganizationDefault}
}

// organizationTransport передаёт выбранную организацию в каждом запросе.
// Токенам сервисов и CI платформа заголовок не учитывает: их организация своя.
type organizationTransport struct {
	base           http.RoundTripper
	organizationID string
}

func (t *organizationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set(organizationHeader, t.organizationID)
	return t.base.RoundTrip(clone)
}

// withOrganization отдаёт клиент платформы с выбором организации поверх того
// же транспорта: исходный клиент остаётся без заголовка, а вход у обоих общий.
func withOrganization(client *http.Client, organizationID string) *http.Client {
	if organizationID == "" {
		return client
	}
	scoped := *client
	scoped.Transport = &organizationTransport{base: client.Transport, organizationID: organizationID}
	return &scoped
}

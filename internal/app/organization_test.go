package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func TestWithOrganization(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Organization-Id")
	}))
	defer srv.Close()

	t.Run("выбранная организация уходит заголовком", func(t *testing.T) {
		client := withOrganization(&http.Client{Transport: http.DefaultTransport}, "org-2")
		resp, err := client.Get(srv.URL)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, "org-2", got)
	})

	t.Run("без выбора заголовка нет — платформа берёт личную", func(t *testing.T) {
		client := withOrganization(&http.Client{Transport: http.DefaultTransport}, "")
		resp, err := client.Get(srv.URL)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Empty(t, got)
	})

	t.Run("исходный клиент остаётся без заголовка", func(t *testing.T) {
		plain := &http.Client{Transport: http.DefaultTransport}
		withOrganization(plain, "org-2")
		got = ""
		resp, err := plain.Get(srv.URL)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Empty(t, got)
	})
}

func TestResolveOrganization(t *testing.T) {
	saved := &entities.OrganizationChoice{ID: "org-saved", Name: "NomadVisa"}

	t.Run("переменная важнее сохранённого выбора", func(t *testing.T) {
		assert.Equal(t, entities.OrganizationScope{ID: "org-env", Source: entities.OrganizationFromEnv},
			resolveOrganization("org-env", true, saved))
	})
	t.Run("вход пользователя берёт сохранённый выбор", func(t *testing.T) {
		assert.Equal(t, entities.OrganizationScope{ID: "org-saved", Source: entities.OrganizationSaved},
			resolveOrganization("", true, saved))
	})
	t.Run("токену сервиса и CI сохранённый выбор не достаётся", func(t *testing.T) {
		assert.Equal(t, entities.OrganizationScope{Source: entities.OrganizationDefault},
			resolveOrganization("", false, saved))
	})
	t.Run("без выбора — личная", func(t *testing.T) {
		assert.Equal(t, entities.OrganizationScope{Source: entities.OrganizationDefault},
			resolveOrganization("", true, nil))
	})
}

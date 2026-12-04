package organizationdirectoryhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func TestOrganizations(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/organizations", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"organizations":[
			{"id":"01a1c844-7e5a-7607-bb8a-58485a1fd1c8","name":"NomadVisa","personal":false,"current":false},
			{"id":"01a1c844-7e5a-7607-bb8a-58485a1fd1c9","name":"Личная организация","personal":true,"current":true}]}`))
	}))
	defer srv.Close()
	source, err := New(srv.URL, srv.Client())
	require.NoError(t, err)

	got, err := source.Organizations(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []entities.Organization{
		{ID: "01a1c844-7e5a-7607-bb8a-58485a1fd1c8", Name: "NomadVisa"},
		{ID: "01a1c844-7e5a-7607-bb8a-58485a1fd1c9", Name: "Личная организация", Personal: true},
	}, got)
}

func TestOrganizations_Refused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"detail":"нет доступа"}`))
	}))
	defer srv.Close()
	source, err := New(srv.URL, srv.Client())
	require.NoError(t, err)

	_, err = source.Organizations(context.Background())

	assert.ErrorContains(t, err, "нет доступа")
}

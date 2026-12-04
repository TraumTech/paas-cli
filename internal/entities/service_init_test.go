package entities

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRepositoryRemote(t *testing.T) {
	cases := map[string]RepositoryRemote{
		"https://github.com/acme/shop.git":               {Host: "github.com", FullName: "acme/shop"},
		"https://token@GitHub.com/acme/shop":             {Host: "github.com", FullName: "acme/shop"},
		"git@github.com:acme/shop.git":                   {Host: "github.com", FullName: "acme/shop"},
		"ssh://git@gitlab.example.com:2222/team/sub/api": {Host: "gitlab.example.com", FullName: "team/sub/api"},
		"git@gitlab.example.com:team/sub/api.git":        {Host: "gitlab.example.com", FullName: "team/sub/api"},
		"https://gitlab.example.com/team/sub/api.git/\n": {Host: "gitlab.example.com", FullName: "team/sub/api"},
	}
	for raw, want := range cases {
		got, err := ParseRepositoryRemote(raw)
		require.NoError(t, err, raw)
		assert.Equal(t, want, got, raw)
	}
	for _, raw := range []string{"", "/srv/git/shop.git", "../shop", "https://github.com/shop"} {
		_, err := ParseRepositoryRemote(raw)
		assert.ErrorIs(t, err, ErrNoRepositoryRemote, raw)
	}
}

func TestDockerfileListenPort(t *testing.T) {
	port, found := DockerfileListenPort("FROM a AS build\nEXPOSE 9000\nFROM b\n  expose 3000/tcp\n")
	assert.Equal(t, 3000, port)
	assert.True(t, found)

	port, found = DockerfileListenPort("FROM a\n# EXPOSE 9000\n")
	assert.Equal(t, 8080, port)
	assert.False(t, found)
}

func TestServiceNameFromRepository(t *testing.T) {
	assert.Equal(t, "my-app-2", ServiceNameFromRepository("My_App.2"))
	assert.NoError(t, ValidateServiceName(ServiceNameFromRepository("shop-backend")))
	assert.ErrorIs(t, ValidateServiceName(ServiceNameFromRepository("___")), ErrInvalidServiceName)
}

func TestHostedRepositoryIs(t *testing.T) {
	remote := RepositoryRemote{Host: "github.com", FullName: "Acme/Shop"}
	assert.True(t, HostedRepository{FullName: "acme/shop", URL: "https://github.com/acme/shop"}.Is(remote))
	assert.False(t, HostedRepository{FullName: "acme/shop", URL: "https://gitlab.com/acme/shop"}.Is(remote))
}

// TRA-586/AC-6: чего именно не хватает, видно по подключениям.
func TestRepositoryNotVisible(t *testing.T) {
	github := RepositoryRemote{Host: "github.com", FullName: "acme/shop"}
	gitlab := RepositoryRemote{Host: "gitlab.example.com", FullName: "team/sub/api"}

	assert.False(t, NewRepositoryNotVisibleError(github, nil).AccountConnected)
	assert.False(t, NewRepositoryNotVisibleError(github, []HostingConnection{{Provider: "gitlab", AccountLogin: "acme"}}).AccountConnected)
	assert.True(t, NewRepositoryNotVisibleError(github, []HostingConnection{{Provider: "github", AccountLogin: "Acme"}}).AccountConnected)
	assert.True(t, NewRepositoryNotVisibleError(gitlab, []HostingConnection{{Provider: "gitlab", AccountLogin: "team", InstanceURL: "https://gitlab.example.com"}}).AccountConnected)
	assert.False(t, NewRepositoryNotVisibleError(gitlab, []HostingConnection{{Provider: "gitlab", AccountLogin: "team"}}).AccountConnected)

	for _, err := range []error{
		NewRepositoryNotVisibleError(github, nil),
		NewRepositoryNotVisibleError(gitlab, nil),
		&RepositoryNotVisibleError{Remote: github, AccountConnected: true},
		&RepositoryNotVisibleError{Remote: gitlab, AccountConnected: true},
	} {
		assert.Contains(t, err.Error(), "https://stapel.sh/connections")
	}
}

func TestPipelineFile(t *testing.T) {
	github := NewPipelineFile(RepositoryRemote{Host: "github.com", FullName: "acme/shop"}, "https://api.stapel.sh")
	assert.Equal(t, ".github/workflows/stapel.yml", github.Path)
	assert.Contains(t, github.Content, "TraumTech/setup-stapel@v1")

	gitlab := NewPipelineFile(RepositoryRemote{Host: "gitlab.com", FullName: "team/api"}, "https://api.stapel.sh")
	assert.Equal(t, ".gitlab-ci.yml", gitlab.Path)
	assert.Contains(t, gitlab.Content, "STAPEL_API_URL: https://api.stapel.sh")
	assert.NotContains(t, gitlab.Content, "__")
}

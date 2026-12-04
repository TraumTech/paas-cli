package organizationlistcommandcli

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

func run(t *testing.T, result *usecases.ListOrganizationsResult) string {
	t.Helper()
	lister := NewMockOrganizationLister(gomock.NewController(t))
	lister.EXPECT().Execute(gomock.Any()).Return(result, nil)
	var out bytes.Buffer
	root := &cli.Command{Name: "stapel", Writer: &out, Commands: []*cli.Command{{
		Name: "org", Commands: []*cli.Command{New(lister).CLICommand()},
	}}}
	require.NoError(t, root.Run(context.Background(), []string{"stapel", "org", "list"}))
	return out.String()
}

func organizations() []entities.Organization {
	return []entities.Organization{
		{ID: "id-personal", Name: "Личная организация", Personal: true},
		{ID: "id-nomad", Name: "NomadVisa"},
	}
}

func TestCommandRun_MarksSelected(t *testing.T) {
	orgs := organizations()
	out := run(t, &usecases.ListOrganizationsResult{
		Organizations: orgs, Selected: &orgs[1],
		Scope: entities.OrganizationScope{ID: "id-nomad", Source: entities.OrganizationSaved},
	})

	assert.Equal(t, "  Личная организация (личная)\n* NomadVisa\n", out)
}

func TestCommandRun_EnvNote(t *testing.T) {
	orgs := organizations()
	out := run(t, &usecases.ListOrganizationsResult{
		Organizations: orgs, Selected: &orgs[1],
		Scope: entities.OrganizationScope{ID: "id-nomad", Source: entities.OrganizationFromEnv},
	})

	assert.Contains(t, out, "* NomadVisa\n")
	assert.Contains(t, out, "STAPEL_ORGANIZATION_ID")
}

func TestCommandRun_SelectedGone(t *testing.T) {
	out := run(t, &usecases.ListOrganizationsResult{
		Organizations: organizations(),
		Scope:         entities.OrganizationScope{ID: "id-gone", Source: entities.OrganizationSaved},
	})

	assert.NotContains(t, out, "* ")
	assert.Contains(t, out, "id-gone")
	assert.Contains(t, out, "stapel org use")
}

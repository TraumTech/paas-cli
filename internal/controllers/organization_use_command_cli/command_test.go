package organizationusecommandcli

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

func rootWith(chooser OrganizationChooser, out *bytes.Buffer) *cli.Command {
	return &cli.Command{Name: "stapel", Writer: out, Commands: []*cli.Command{{
		Name: "org", Commands: []*cli.Command{New(chooser).CLICommand()},
	}}}
}

func TestCommandRun_ByName(t *testing.T) {
	chooser := NewMockOrganizationChooser(gomock.NewController(t))
	chooser.EXPECT().Execute(gomock.Any(), usecases.UseOrganizationInput{Name: "Nomad Visa"}).
		Return(&usecases.UseOrganizationResult{Organization: entities.Organization{Name: "Nomad Visa"}}, nil)
	var out bytes.Buffer

	err := rootWith(chooser, &out).Run(context.Background(), []string{"stapel", "org", "use", "Nomad", "Visa"})

	require.NoError(t, err)
	assert.Equal(t, "✓ Команды пойдут в организации Nomad Visa\n", out.String())
}

func TestCommandRun_Personal(t *testing.T) {
	chooser := NewMockOrganizationChooser(gomock.NewController(t))
	chooser.EXPECT().Execute(gomock.Any(), usecases.UseOrganizationInput{Personal: true}).
		Return(&usecases.UseOrganizationResult{Organization: entities.Organization{Name: "Личная организация", Personal: true}}, nil)
	var out bytes.Buffer

	err := rootWith(chooser, &out).Run(context.Background(), []string{"stapel", "org", "use", "--personal"})

	require.NoError(t, err)
	assert.Contains(t, out.String(), "Личная организация")
}

func TestCommandRun_EnvOverrideWarning(t *testing.T) {
	chooser := NewMockOrganizationChooser(gomock.NewController(t))
	chooser.EXPECT().Execute(gomock.Any(), gomock.Any()).
		Return(&usecases.UseOrganizationResult{Organization: entities.Organization{Name: "NomadVisa"}, Overridden: true}, nil)
	var out bytes.Buffer

	err := rootWith(chooser, &out).Run(context.Background(), []string{"stapel", "org", "use", "NomadVisa"})

	require.NoError(t, err)
	assert.Contains(t, out.String(), "STAPEL_ORGANIZATION_ID")
}

func TestCommandRun_NeedsNameOrPersonal(t *testing.T) {
	for _, args := range [][]string{
		{"stapel", "org", "use"},
		{"stapel", "org", "use", "--personal", "NomadVisa"},
	} {
		chooser := NewMockOrganizationChooser(gomock.NewController(t))

		err := rootWith(chooser, &bytes.Buffer{}).Run(context.Background(), args)

		assert.ErrorContains(t, err, "--personal")
	}
}

func TestCommandRun_PropagatesRefusal(t *testing.T) {
	chooser := NewMockOrganizationChooser(gomock.NewController(t))
	chooser.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(nil, &entities.OrganizationNotFoundError{Name: "Чужая"})

	err := rootWith(chooser, &bytes.Buffer{}).Run(context.Background(), []string{"stapel", "org", "use", "Чужая"})

	assert.ErrorContains(t, err, "выбор не изменён")
}

package organizationusecommandcli

import (
	"context"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=dependencies_mock_test.go -package=organizationusecommandcli github.com/TraumTech/paas-cli/internal/controllers/organization_use_command_cli OrganizationChooser

type OrganizationChooser interface {
	Execute(ctx context.Context, input usecases.UseOrganizationInput) (*usecases.UseOrganizationResult, error)
}

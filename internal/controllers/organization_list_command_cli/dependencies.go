package organizationlistcommandcli

import (
	"context"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=dependencies_mock_test.go -package=organizationlistcommandcli github.com/TraumTech/paas-cli/internal/controllers/organization_list_command_cli OrganizationLister

type OrganizationLister interface {
	Execute(ctx context.Context) (*usecases.ListOrganizationsResult, error)
}

package usecases

import (
	"context"
	"fmt"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// ListOrganizationsUseCase — организации пользователя с отметкой той, в
// которой пойдут команды (TRA-588).
type ListOrganizationsUseCase struct {
	directory OrganizationDirectory
	scope     entities.OrganizationScope
}

func NewListOrganizations(directory OrganizationDirectory, scope entities.OrganizationScope) *ListOrganizationsUseCase {
	return &ListOrganizationsUseCase{directory: directory, scope: scope}
}

func (uc *ListOrganizationsUseCase) Execute(ctx context.Context) (*ListOrganizationsResult, error) {
	organizations, err := uc.directory.Organizations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	result := &ListOrganizationsResult{Organizations: organizations, Scope: uc.scope}
	if selected, ok := uc.scope.Pick(organizations); ok {
		result.Selected = &selected
	}
	return result, nil
}

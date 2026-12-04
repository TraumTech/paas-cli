package usecases

import (
	"context"
	"fmt"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// UseOrganizationUseCase запоминает организацию, в которой пойдут следующие
// команды (TRA-588). Выбрать можно только свою: имя сверяется с организациями
// пользователя, и при отказе прежний выбор остаётся.
type UseOrganizationUseCase struct {
	directory OrganizationDirectory
	choices   OrganizationChoiceStore
	scope     entities.OrganizationScope
}

func NewUseOrganization(directory OrganizationDirectory, choices OrganizationChoiceStore, scope entities.OrganizationScope) *UseOrganizationUseCase {
	return &UseOrganizationUseCase{directory: directory, choices: choices, scope: scope}
}

func (uc *UseOrganizationUseCase) Execute(ctx context.Context, input UseOrganizationInput) (*UseOrganizationResult, error) {
	organizations, err := uc.directory.Organizations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	var (
		organization entities.Organization
		found        bool
	)
	if input.Personal {
		organization, found = entities.OrganizationScope{}.Pick(organizations)
	} else {
		organization, found = entities.FindOrganization(organizations, input.Name)
	}
	if !found {
		return nil, &entities.OrganizationNotFoundError{Name: input.Name}
	}
	// Личная — умолчание платформы: хранить нечего.
	if organization.Personal {
		err = uc.choices.Clear(ctx)
	} else {
		err = uc.choices.Save(ctx, entities.OrganizationChoice{ID: organization.ID, Name: organization.Name})
	}
	if err != nil {
		return nil, fmt.Errorf("save organization choice: %w", err)
	}
	return &UseOrganizationResult{Organization: organization, Overridden: uc.scope.Source == entities.OrganizationFromEnv}, nil
}

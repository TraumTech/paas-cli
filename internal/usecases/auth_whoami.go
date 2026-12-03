package usecases

import (
	"context"
	"fmt"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// WhoAmIUseCase отвечает, под кем выполнен вход. Сохранённый вход не берётся на
// веру: он проверяется у сервера авторизации, поэтому истёкший или отозванный
// вход честно сообщается пользователю.
type WhoAmIUseCase struct {
	sessions  SessionStore
	login     LoginInspector
	directory OrganizationDirectory
	scope     entities.OrganizationScope
}

func NewWhoAmI(sessions SessionStore, login LoginInspector, directory OrganizationDirectory, scope entities.OrganizationScope) *WhoAmIUseCase {
	return &WhoAmIUseCase{sessions: sessions, login: login, directory: directory, scope: scope}
}

func (uc *WhoAmIUseCase) Execute(ctx context.Context) (*WhoAmIResult, error) {
	if _, err := uc.sessions.Load(ctx); err != nil {
		return nil, fmt.Errorf("load credential: %w", err)
	}
	user, err := uc.login.Inspect(ctx)
	if err != nil {
		return nil, fmt.Errorf("inspect login: %w", err)
	}
	organizations, err := uc.directory.Organizations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	result := &WhoAmIResult{Email: user.Email, UserID: user.UserID, OrganizationScope: uc.scope}
	result.Organization, result.OrganizationKnown = uc.scope.Pick(organizations)
	return result, nil
}

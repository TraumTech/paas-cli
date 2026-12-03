package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// Повторный вход того же человека (вход истёк) выбор организации не сбрасывает.
func TestBrowserLoginExecute_SameUserKeepsOrganizationChoice(t *testing.T) {
	ctrl := gomock.NewController(t)
	authorizer := NewMockBrowserAuthorizer(ctrl)
	sessions := NewMockSessionStore(ctrl)
	choices := NewMockOrganizationChoiceStore(ctrl)

	authorizer.EXPECT().Authorize(gomock.Any()).Return(oidcCredential(), nil)
	sessions.EXPECT().Load(gomock.Any()).Return(oidcCredential(), nil)
	sessions.EXPECT().Save(gomock.Any(), *oidcCredential()).Return(nil)

	_, err := NewBrowserLogin(authorizer, sessions, choices).Execute(context.Background())

	require.NoError(t, err)
}

func TestBrowserLoginExecute_OtherUserClearsOrganizationChoice(t *testing.T) {
	for name, previous := range map[string]*entities.Credential{
		"входа не было":  nil,
		"другой человек": {Kind: entities.CredentialOIDC, Token: "t", Email: "other@example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			authorizer := NewMockBrowserAuthorizer(ctrl)
			sessions := NewMockSessionStore(ctrl)
			choices := NewMockOrganizationChoiceStore(ctrl)

			authorizer.EXPECT().Authorize(gomock.Any()).Return(oidcCredential(), nil)
			if previous == nil {
				sessions.EXPECT().Load(gomock.Any()).Return(nil, entities.ErrNoSession)
			} else {
				sessions.EXPECT().Load(gomock.Any()).Return(previous, nil)
			}
			sessions.EXPECT().Save(gomock.Any(), *oidcCredential()).Return(nil)
			choices.EXPECT().Clear(gomock.Any()).Return(nil)

			_, err := NewBrowserLogin(authorizer, sessions, choices).Execute(context.Background())

			require.NoError(t, err)
		})
	}
}

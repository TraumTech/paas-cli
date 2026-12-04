package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func oidcCredential() *entities.Credential {
	return &entities.Credential{
		Kind:         entities.CredentialOIDC,
		Token:        "access-1",
		RefreshToken: "refresh-1",
		Email:        "user@example.com",
	}
}

func TestWhoAmIExecute_NoSession(t *testing.T) {
	ctrl := gomock.NewController(t)
	sessions := NewMockSessionStore(ctrl)
	// Inspect не вызывается — без сохранённого входа проверять нечего.
	login := NewMockLoginInspector(ctrl)
	directory := NewMockOrganizationDirectory(ctrl)

	sessions.EXPECT().Load(gomock.Any()).Return(nil, entities.ErrNoSession)

	_, err := NewWhoAmI(sessions, login, directory, entities.OrganizationScope{}).Execute(context.Background())

	assert.ErrorIs(t, err, entities.ErrNoSession)
}

// Вход OIDC подтверждается у сервера авторизации тем же входом, которым CLI
// ходит на платформу: ответ и есть доказательство, что вход жив.
func TestWhoAmIExecute_OIDC(t *testing.T) {
	ctrl := gomock.NewController(t)
	sessions := NewMockSessionStore(ctrl)
	login := NewMockLoginInspector(ctrl)
	directory := NewMockOrganizationDirectory(ctrl)

	sessions.EXPECT().Load(gomock.Any()).Return(oidcCredential(), nil)
	login.EXPECT().Inspect(gomock.Any()).Return(&entities.UserSession{Email: "user@example.com", UserID: "u-1"}, nil)
	directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)

	got, err := NewWhoAmI(sessions, login, directory, entities.OrganizationScope{}).Execute(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "user@example.com", got.Email)
	assert.Equal(t, "u-1", got.UserID)
	assert.True(t, got.OrganizationKnown)
	assert.True(t, got.Organization.Personal)
}

func userOrganizations() []entities.Organization {
	return []entities.Organization{
		{ID: "id-personal", Name: "Личная организация", Personal: true},
		{ID: "id-nomad", Name: "NomadVisa"},
	}
}

func whoAmIIn(t *testing.T, scope entities.OrganizationScope) *WhoAmIResult {
	t.Helper()
	ctrl := gomock.NewController(t)
	sessions := NewMockSessionStore(ctrl)
	login := NewMockLoginInspector(ctrl)
	directory := NewMockOrganizationDirectory(ctrl)
	sessions.EXPECT().Load(gomock.Any()).Return(oidcCredential(), nil)
	login.EXPECT().Inspect(gomock.Any()).Return(&entities.UserSession{Email: "user@example.com"}, nil)
	directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)

	got, err := NewWhoAmI(sessions, login, directory, scope).Execute(context.Background())

	require.NoError(t, err)
	return got
}

// AC-5: whoami называет организацию, в которой пойдут команды, и откуда выбор.
func TestWhoAmIExecute_ChosenOrganization(t *testing.T) {
	scope := entities.OrganizationScope{ID: "id-nomad", Source: entities.OrganizationSaved}

	got := whoAmIIn(t, scope)

	assert.True(t, got.OrganizationKnown)
	assert.Equal(t, "NomadVisa", got.Organization.Name)
	assert.Equal(t, scope, got.OrganizationScope)
}

// Из выбранной организации исключили: whoami отвечает, а не падает.
func TestWhoAmIExecute_ChosenOrganizationGone(t *testing.T) {
	got := whoAmIIn(t, entities.OrganizationScope{ID: "id-gone", Source: entities.OrganizationSaved})

	assert.False(t, got.OrganizationKnown)
	assert.Equal(t, "id-gone", got.OrganizationScope.ID)
}

func TestWhoAmIExecute_OIDC_Expired(t *testing.T) {
	ctrl := gomock.NewController(t)
	sessions := NewMockSessionStore(ctrl)
	login := NewMockLoginInspector(ctrl)
	directory := NewMockOrganizationDirectory(ctrl)

	sessions.EXPECT().Load(gomock.Any()).Return(oidcCredential(), nil)
	login.EXPECT().Inspect(gomock.Any()).Return(nil, entities.ErrSessionExpired)

	_, err := NewWhoAmI(sessions, login, directory, entities.OrganizationScope{}).Execute(context.Background())

	assert.ErrorIs(t, err, entities.ErrSessionExpired)
}

package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
)

// AC-1: перечень с отметкой организации, в которой пойдут команды.
func TestListOrganizationsExecute(t *testing.T) {
	cases := map[string]struct {
		scope    entities.OrganizationScope
		selected string
	}{
		"без выбора отмечена личная": {entities.OrganizationScope{}, "id-personal"},
		"сохранённый выбор":          {entities.OrganizationScope{ID: "id-nomad", Source: entities.OrganizationSaved}, "id-nomad"},
		"переменная окружения":       {entities.OrganizationScope{ID: "id-nomad", Source: entities.OrganizationFromEnv}, "id-nomad"},
		"выбранной среди своих нет":  {entities.OrganizationScope{ID: "id-gone", Source: entities.OrganizationSaved}, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			directory := NewMockOrganizationDirectory(gomock.NewController(t))
			directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)

			got, err := NewListOrganizations(directory, tc.scope).Execute(context.Background())

			require.NoError(t, err)
			assert.Equal(t, userOrganizations(), got.Organizations)
			assert.Equal(t, tc.scope, got.Scope)
			if tc.selected == "" {
				assert.Nil(t, got.Selected)
				return
			}
			require.NotNil(t, got.Selected)
			assert.Equal(t, tc.selected, got.Selected.ID)
		})
	}
}

// AC-2: выбор по имени сохраняется.
func TestUseOrganizationExecute_SavesChoice(t *testing.T) {
	ctrl := gomock.NewController(t)
	directory := NewMockOrganizationDirectory(ctrl)
	choices := NewMockOrganizationChoiceStore(ctrl)
	directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)
	choices.EXPECT().Save(gomock.Any(), entities.OrganizationChoice{ID: "id-nomad", Name: "NomadVisa"}).Return(nil)

	got, err := NewUseOrganization(directory, choices, entities.OrganizationScope{}).
		Execute(context.Background(), UseOrganizationInput{Name: "nomadvisa"})

	require.NoError(t, err)
	assert.Equal(t, "NomadVisa", got.Organization.Name)
	assert.False(t, got.Overridden)
}

// AC-3: чужая или несуществующая организация — отказ, хранилище не тронуто.
func TestUseOrganizationExecute_NotMine_ChoiceUntouched(t *testing.T) {
	ctrl := gomock.NewController(t)
	directory := NewMockOrganizationDirectory(ctrl)
	choices := NewMockOrganizationChoiceStore(ctrl)
	directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)

	_, err := NewUseOrganization(directory, choices, entities.OrganizationScope{}).
		Execute(context.Background(), UseOrganizationInput{Name: "Чужая"})

	var notFound *entities.OrganizationNotFoundError
	require.ErrorAs(t, err, &notFound)
	assert.Equal(t, "Чужая", notFound.Name)
}

func TestUseOrganizationExecute_DirectoryError_ChoiceUntouched(t *testing.T) {
	ctrl := gomock.NewController(t)
	directory := NewMockOrganizationDirectory(ctrl)
	choices := NewMockOrganizationChoiceStore(ctrl)
	directory.EXPECT().Organizations(gomock.Any()).Return(nil, errors.New("network down"))

	_, err := NewUseOrganization(directory, choices, entities.OrganizationScope{}).
		Execute(context.Background(), UseOrganizationInput{Name: "NomadVisa"})

	assert.ErrorContains(t, err, "network down")
}

// Личная — умолчание платформы: выбор стирается, по имени или флагом.
func TestUseOrganizationExecute_PersonalClearsChoice(t *testing.T) {
	for name, input := range map[string]UseOrganizationInput{
		"флагом":   {Personal: true},
		"по имени": {Name: "Личная организация"},
	} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			directory := NewMockOrganizationDirectory(ctrl)
			choices := NewMockOrganizationChoiceStore(ctrl)
			directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)
			choices.EXPECT().Clear(gomock.Any()).Return(nil)

			got, err := NewUseOrganization(directory, choices, entities.OrganizationScope{ID: "id-nomad", Source: entities.OrganizationSaved}).
				Execute(context.Background(), input)

			require.NoError(t, err)
			assert.True(t, got.Organization.Personal)
		})
	}
}

// AC-4: при заданной переменной выбор сохраняется, но результат честно
// говорит, что команды пойдут по переменной.
func TestUseOrganizationExecute_EnvOverrides(t *testing.T) {
	ctrl := gomock.NewController(t)
	directory := NewMockOrganizationDirectory(ctrl)
	choices := NewMockOrganizationChoiceStore(ctrl)
	directory.EXPECT().Organizations(gomock.Any()).Return(userOrganizations(), nil)
	choices.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	got, err := NewUseOrganization(directory, choices, entities.OrganizationScope{ID: "id-other", Source: entities.OrganizationFromEnv}).
		Execute(context.Background(), UseOrganizationInput{Name: "NomadVisa"})

	require.NoError(t, err)
	assert.True(t, got.Overridden)
}

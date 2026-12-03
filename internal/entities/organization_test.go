package entities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func organizations() []Organization {
	return []Organization{
		{ID: "id-personal", Name: "Личная организация", Personal: true},
		{ID: "id-nomad", Name: "NomadVisa"},
	}
}

func TestFindOrganization(t *testing.T) {
	got, ok := FindOrganization(organizations(), "nomadvisa")
	assert.True(t, ok)
	assert.Equal(t, "id-nomad", got.ID)

	got, ok = FindOrganization(organizations(), "ID-NOMAD")
	assert.True(t, ok)
	assert.Equal(t, "NomadVisa", got.Name)

	_, ok = FindOrganization(organizations(), "чужая")
	assert.False(t, ok)
}

func TestOrganizationScopePick(t *testing.T) {
	got, ok := OrganizationScope{}.Pick(organizations())
	assert.True(t, ok)
	assert.True(t, got.Personal)

	got, ok = OrganizationScope{ID: "id-nomad", Source: OrganizationSaved}.Pick(organizations())
	assert.True(t, ok)
	assert.Equal(t, "NomadVisa", got.Name)

	_, ok = OrganizationScope{ID: "id-gone", Source: OrganizationSaved}.Pick(organizations())
	assert.False(t, ok)
}

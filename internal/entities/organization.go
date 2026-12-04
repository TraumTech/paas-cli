package entities

import "strings"

// Organization — организация, где пользователь участник.
type Organization struct {
	ID       string
	Name     string
	Personal bool
}

// OrganizationChoice — выбор, сохранённый `stapel org use` (TRA-588). Имя
// хранится для показа; запросы идут по ID.
type OrganizationChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type OrganizationSource string

const (
	// OrganizationDefault — ничего не выбрано: платформа берёт личную.
	OrganizationDefault OrganizationSource = "default"
	OrganizationSaved   OrganizationSource = "saved"
	OrganizationFromEnv OrganizationSource = "env"
)

// OrganizationScope — организация, в которой пойдут команды, и откуда она взята.
type OrganizationScope struct {
	ID     string
	Source OrganizationSource
}

// Pick находит организацию scope среди организаций пользователя; без выбора —
// личную.
func (s OrganizationScope) Pick(organizations []Organization) (Organization, bool) {
	for _, o := range organizations {
		if (s.ID == "" && o.Personal) || (s.ID != "" && strings.EqualFold(o.ID, s.ID)) {
			return o, true
		}
	}
	return Organization{}, false
}

// FindOrganization ищет организацию по имени без учёта регистра (так же имя
// уникально на платформе) или по ID.
func FindOrganization(organizations []Organization, nameOrID string) (Organization, bool) {
	for _, o := range organizations {
		if strings.EqualFold(o.Name, nameOrID) || strings.EqualFold(o.ID, nameOrID) {
			return o, true
		}
	}
	return Organization{}, false
}

package versionpublisherhttp

import (
	"context"
	"fmt"
	"net/http"
	"sort"

	"github.com/google/uuid"

	"github.com/TraumTech/stapel-cli/internal/adapters/platformhttp"
	"github.com/TraumTech/stapel-cli/internal/entities"
	"github.com/TraumTech/stapel-cli/pkg/platformapi"
)

// Source фиксирует версию сервиса в API платформы через сгенерированный из
// контракта клиент (pkg/platformapi). Платформа идемпотентна: одна ревизия — одна
// версия, повторный вызов возвращает ту же версию.
type Source struct {
	client *platformapi.ClientWithResponses
}

func New(baseURL string, httpClient *http.Client) (*Source, error) {
	client, err := platformapi.NewClientWithResponses(baseURL, platformapi.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("build platform client: %w", err)
	}
	return &Source{client: client}, nil
}

func (s *Source) PublishVersion(ctx context.Context, serviceID, environment, commitRevision, branch, image string, form *entities.VersionForm) (*entities.Version, error) {
	id, err := uuid.Parse(serviceID)
	if err != nil {
		return nil, fmt.Errorf("неверный id сервиса %q: %w", serviceID, err)
	}

	body := platformapi.PublishVersionJSONRequestBody{CommitRevision: commitRevision}
	if environment != "" {
		body.Environment = &environment
	}
	if branch != "" {
		body.Branch = &branch
	}
	if image != "" {
		body.Image = &image
	}
	body.Form = formToAPI(form)
	resp, err := s.client.PublishVersionWithResponse(ctx, id, body)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	// 201 — версия создана, 200 — уже существовала (идемпотентный повтор той же
	// ревизии, штатно при перезапуске выкатки); тело в обоих случаях одно.
	var version *platformapi.VersionResponse
	switch resp.StatusCode() {
	case http.StatusCreated:
		version = resp.JSON201
	case http.StatusOK:
		version = resp.JSON200
	case http.StatusNotFound:
		return nil, entities.ErrServiceNotFound
	default:
		return nil, fmt.Errorf("платформа ответила %s", resp.Status())
	}
	if version == nil {
		return nil, fmt.Errorf("платформа вернула пустой ответ")
	}
	return mapVersion(version), nil
}

// formToAPI: nil остаётся nil — «формы нет» не превращается в пустую форму.
func formToAPI(form *entities.VersionForm) *platformapi.VersionFormBody {
	if form == nil {
		return nil
	}
	out := &platformapi.VersionFormBody{Processes: make([]platformapi.ProcessFormBody, 0, len(form.Processes))}
	// Значения уже разрешены под окружение версии (DEP-14/15): платформа
	// получает готовый набор, а не правило слияния.
	if len(form.Variables) > 0 {
		variables := make([]platformapi.FormVariableBody, 0, len(form.Variables))
		for _, v := range form.Variables {
			variables = append(variables, platformapi.FormVariableBody{Name: v.Name, Value: v.Value})
		}
		out.Variables = &variables
	}
	if form.Replicas != 0 {
		replicas := int64(form.Replicas)
		out.Replicas = &replicas
	}
	for _, p := range form.Processes {
		body := platformapi.ProcessFormBody{Name: p.Name}
		if p.Listen != 0 {
			port := int64(p.Listen)
			body.ListenPort = &port
		}
		if len(p.Command) > 0 {
			command := p.Command
			body.Command = &command
		}
		if p.CPU != "" {
			cpu := p.CPU
			body.Cpu = &cpu
		}
		if p.Memory != "" {
			memory := p.Memory
			body.Memory = &memory
		}
		// Маршрут (DEP-10) едет с версией; префикс без зоны платформа отклонит.
		if p.Zone != "" {
			zone := p.Zone
			body.Zone = &zone
		}
		if p.Prefix != "" {
			prefix := p.Prefix
			body.Prefix = &prefix
		}
		if len(p.Ports) > 0 {
			ports := make(map[string]int64, len(p.Ports))
			for name, port := range p.Ports {
				ports[name] = int64(port)
			}
			body.Ports = &ports
		}
		body.Streaming, body.Routes = routesBody(p)
		body.Access = accessBody(p.Access)
		body.Cors = corsBody(p.CORS)
		body.Aliases = aliasesBody(p.Aliases)
		out.Processes = append(out.Processes, body)
	}
	return out
}

func mapVersion(v *platformapi.VersionResponse) *entities.Version {
	return &entities.Version{
		ID:             v.Id.String(),
		Environment:    string(v.Environment),
		Number:         int(v.Number),
		CommitRevision: v.CommitRevision,
		Branch:         derefString(v.Branch),
		CreatedAt:      v.CreatedAt,
	}
}

// derefString — необязательное поле контракта: ветки может не быть (DEP-17).
func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// PublishBuild фиксирует сборку ветки (DEP-18): окружения в запросе нет, форма
// едет со всеми секциями — сливает их выкатка.
func (s *Source) PublishBuild(ctx context.Context, serviceID string, in entities.BuildRequest) (*entities.Build, error) {
	id, err := uuid.Parse(serviceID)
	if err != nil {
		return nil, fmt.Errorf("неверный id сервиса %q: %w", serviceID, err)
	}

	body := platformapi.PublishBuildJSONRequestBody{CommitRevision: in.CommitRevision}
	if in.Branch != "" {
		body.Branch = &in.Branch
	}
	if in.Image != "" {
		body.Image = &in.Image
	}
	if in.Contract != "" {
		body.Contract = &in.Contract
		format := platformapi.PublishBuildInputBodyContractFormat(in.ContractFormat)
		body.ContractFormat = &format
	}
	body.Form = buildFormToAPI(in.Form)
	if body.Dependencies, err = buildDependenciesToAPI(in.Dependencies); err != nil {
		return nil, err
	}
	body.Components = componentsToAPI(in.Components)

	resp, err := s.client.PublishBuildWithResponse(ctx, id, body)
	if err != nil {
		return nil, platformhttp.RequestError(err)
	}
	// 201 — сборка заведена, 200 — эта ревизия уже собрана (штатный повтор).
	var build *platformapi.BuildResponse
	switch resp.StatusCode() {
	case http.StatusCreated:
		build = resp.JSON201
	case http.StatusOK:
		build = resp.JSON200
	case http.StatusNotFound:
		return nil, entities.ErrServiceNotFound
	default:
		return nil, fmt.Errorf("платформа ответила %s", resp.Status())
	}
	if build == nil {
		return nil, fmt.Errorf("платформа вернула пустой ответ")
	}
	return &entities.Build{
		ID:             build.Id.String(),
		CommitRevision: build.CommitRevision,
		Branch:         derefString(build.Branch),
		CreatedAt:      build.CreatedAt,
	}, nil
}

func componentsToAPI(components []entities.Component) *[]platformapi.ComponentBody {
	if len(components) == 0 {
		return nil
	}
	out := make([]platformapi.ComponentBody, 0, len(components))
	for _, c := range components {
		body := platformapi.ComponentBody{Kind: c.Kind, Name: c.Name, Version: c.Version}
		if c.Indirect {
			body.Indirect = &c.Indirect
		}
		out = append(out, body)
	}
	return &out
}

// buildFormToAPI переносит объявление формы как есть: секции окружений едут
// неразрешёнными, потому что окружение выбирает выкатка.
func buildFormToAPI(form *entities.FormDeclaration) *platformapi.BuildFormBody {
	if form == nil {
		return nil
	}
	out := &platformapi.BuildFormBody{Processes: []platformapi.ProcessFormBody{}}
	for _, p := range form.Processes {
		process := platformapi.ProcessFormBody{Name: p.Name}
		if p.Listen != 0 {
			port := int64(p.Listen)
			process.ListenPort = &port
		}
		if len(p.Command) > 0 {
			command := p.Command
			process.Command = &command
		}
		if p.CPU != "" {
			cpu := p.CPU
			process.Cpu = &cpu
		}
		if p.Memory != "" {
			memory := p.Memory
			process.Memory = &memory
		}
		if p.Zone != "" {
			zone := p.Zone
			process.Zone = &zone
		}
		if p.Prefix != "" {
			prefix := p.Prefix
			process.Prefix = &prefix
		}
		if len(p.Ports) > 0 {
			ports := make(map[string]int64, len(p.Ports))
			for name, port := range p.Ports {
				ports[name] = int64(port)
			}
			process.Ports = &ports
		}
		process.Streaming, process.Routes = routesBody(p)
		process.Access = accessBody(p.Access)
		process.Cors = corsBody(p.CORS)
		process.Aliases = aliasesBody(p.Aliases)
		out.Processes = append(out.Processes, process)
	}

	// Базы (DB-03) — в порядке объявления: он и так детерминирован файлом.
	if len(form.Databases) > 0 {
		databases := make([]platformapi.DatabaseFormBody, 0, len(form.Databases))
		for _, d := range form.Databases {
			database := platformapi.DatabaseFormBody{
				Name:   d.Name,
				Engine: platformapi.DatabaseFormBodyEngine(d.Engine),
				Server: d.Server,
			}
			if d.Variable != "" {
				variable := d.Variable
				database.Variable = &variable
			}
			databases = append(databases, database)
		}
		out.Databases = &databases
	}
	// Бакеты (OBJ-06) — тоже в порядке объявления.
	if len(form.Buckets) > 0 {
		buckets := make([]platformapi.BucketFormBody, 0, len(form.Buckets))
		for _, b := range form.Buckets {
			buckets = append(buckets, platformapi.BucketFormBody{Name: b.Name, Server: b.Server, Size: b.Size})
		}
		out.Buckets = &buckets
	}

	// Порядок секций детерминирован: одна и та же ревизия не должна публиковать
	// форму по-разному от запуска к запуску.
	names := make([]string, 0, len(form.Environments))
	for name := range form.Environments {
		names = append(names, name)
	}
	sort.Strings(names)
	environments := make([]platformapi.FormEnvironmentBody, 0, len(names))
	for _, name := range names {
		values := form.Environments[name]
		section := platformapi.FormEnvironmentBody{Name: name}
		if values.Replicas != 0 {
			replicas := int64(values.Replicas)
			section.Replicas = &replicas
		}
		variables := make([]platformapi.FormVariableBody, 0, len(values.Variables))
		for _, varName := range sortedKeys(values.Variables) {
			variables = append(variables, platformapi.FormVariableBody{Name: varName, Value: values.Variables[varName]})
		}
		if len(variables) > 0 {
			section.Variables = &variables
		}
		if len(values.Databases) > 0 {
			overrides := make([]platformapi.DatabaseOverrideBody, 0, len(values.Databases))
			for _, database := range sortedOverrideKeys(values.Databases) {
				overrides = append(overrides, platformapi.DatabaseOverrideBody{Name: database, Server: values.Databases[database].Server})
			}
			section.Databases = &overrides
		}
		if len(values.Buckets) > 0 {
			overrides := make([]platformapi.BucketOverrideBody, 0, len(values.Buckets))
			for _, bucket := range sortedBucketOverrideKeys(values.Buckets) {
				override := platformapi.BucketOverrideBody{Name: bucket}
				if server := values.Buckets[bucket].Server; server != "" {
					override.Server = &server
				}
				if size := values.Buckets[bucket].Size; size != "" {
					override.Size = &size
				}
				overrides = append(overrides, override)
			}
			section.Buckets = &overrides
		}
		environments = append(environments, section)
	}
	if len(environments) > 0 {
		out.Environments = &environments
	}
	return out
}

func sortedKeys(values map[string]string) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedBucketOverrideKeys(overrides map[string]entities.BucketOverride) []string {
	names := make([]string, 0, len(overrides))
	for name := range overrides {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedOverrideKeys(overrides map[string]entities.DatabaseOverride) []string {
	names := make([]string, 0, len(overrides))
	for name := range overrides {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func buildDependenciesToAPI(dependencies []entities.BuildDependency) (*[]platformapi.BuildDependencyBody, error) {
	if len(dependencies) == 0 {
		return nil, nil
	}
	out := make([]platformapi.BuildDependencyBody, 0, len(dependencies))
	for _, d := range dependencies {
		producerID, err := uuid.Parse(d.ProducerServiceID)
		if err != nil {
			return nil, fmt.Errorf("неверный id продьюсера %q: %w", d.ProducerServiceID, err)
		}
		format := platformapi.BuildDependencyBodyFormat(d.Format)
		body := platformapi.BuildDependencyBody{
			ProducerServiceId: producerID,
			Format:            &format,
			Document:          string(d.Document),
		}
		if len(d.Methods) > 0 {
			body.Methods = &d.Methods
		}
		if len(d.Waived) > 0 {
			body.WaivedAttributes = &d.Waived
		}
		out = append(out, body)
	}
	return &out, nil
}

// routesBody — потоковость основного маршрута и дополнительные входы
// (TRA-509); не объявлены — поля не отправляются.
func routesBody(p entities.ProcessForm) (*bool, *[]platformapi.RouteFormBody) {
	var streaming *bool
	if p.Streaming {
		streaming = &p.Streaming
	}
	if len(p.Routes) == 0 {
		return streaming, nil
	}
	routes := make([]platformapi.RouteFormBody, 0, len(p.Routes))
	for _, r := range p.Routes {
		route := platformapi.RouteFormBody{Port: r.Port, Zone: r.Zone}
		if r.Prefix != "" {
			prefix := r.Prefix
			route.Prefix = &prefix
		}
		if r.Streaming {
			on := true
			route.Streaming = &on
		}
		route.Access = accessBody(r.Access)
		route.Cors = corsBody(r.CORS)
		route.Aliases = aliasesBody(r.Aliases)
		routes = append(routes, route)
	}
	return streaming, &routes
}

// aliasesBody — дополнительные адреса входа (TRA-530); не объявлены — поле
// не отправляется.
func aliasesBody(in []entities.RouteAlias) *[]platformapi.RouteAliasBody {
	if len(in) == 0 {
		return nil
	}
	out := make([]platformapi.RouteAliasBody, 0, len(in))
	for _, a := range in {
		alias := platformapi.RouteAliasBody{Zone: a.Zone}
		if a.Prefix != "" {
			prefix := a.Prefix
			alias.Prefix = &prefix
		}
		out = append(out, alias)
	}
	return &out
}

// corsBody — CORS входа (TRA-524); не объявлен — поле не отправляется.
// Заголовки без сайтов уходят как есть: отказ с причиной даёт платформа.
func corsBody(in entities.RouteCORS) *platformapi.RouteCORSBody {
	if len(in.Origins) == 0 && len(in.Headers) == 0 {
		return nil
	}
	body := &platformapi.RouteCORSBody{Origins: in.Origins}
	if body.Origins == nil {
		body.Origins = []string{}
	}
	if len(in.Headers) > 0 {
		body.Headers = &in.Headers
	}
	return body
}

// accessBody — правила доступа маршрута (TRA-518); не объявлены — поле не
// отправляется.
func accessBody(in []entities.RouteAccess) *[]platformapi.RouteAccessBody {
	if len(in) == 0 {
		return nil
	}
	out := make([]platformapi.RouteAccessBody, 0, len(in))
	for _, a := range in {
		rule := platformapi.RouteAccessBody{Paths: a.Paths}
		if len(a.Methods) > 0 {
			rule.Methods = &a.Methods
		}
		if len(a.Sources) > 0 {
			rule.Sources = &a.Sources
		}
		if a.Anonymous {
			on := true
			rule.Anonymous = &on
		}
		if a.Passthrough {
			on := true
			rule.Passthrough = &on
		}
		out = append(out, rule)
	}
	return &out
}

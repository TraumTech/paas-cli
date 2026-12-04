package entities

import "fmt"

type DomainError struct {
	message string
}

func newDomainError(message string) *DomainError {
	return &DomainError{message: message}
}

func (e *DomainError) Error() string {
	return e.message
}

var (
	ErrServiceNotFound      = newDomainError("сервис не найден")
	ErrProtocolNotPublished = newDomainError("контракт сервиса ещё не опубликован")
	ErrEmptyProtocol        = newDomainError("контракт пуст")
	ErrInvalidProtocol      = newDomainError("ответ не похож на OpenAPI-контракт")
	ErrEmptyCommitRevision  = newDomainError("ревизия коммита не указана")
	// Состав сборки (TRA-539): go.mod, по которому не понять модули и версии.
	ErrInvalidGoMod = newDomainError("go.mod не разбирается")
	// Форма без образа не даст платформе сгенерировать манифесты — отказываем
	// до обращения к сети (DEP-02).
	ErrFormRequiresImage = newDomainError("файл сервиса с формой найден — укажите адрес образа флагом --image")

	ErrUnknownEnvironment = newDomainError("имя окружения — строчные латинские буквы, цифры и дефис, до 32 символов, не default")
	// Секция [env.<имя>] в манифесте, имя которой окружением быть не может.
	ErrUnknownFormEnvironment = newDomainError("секция [env.<окружение>] в файле сервиса: имя окружения — строчные латинские буквы, цифры и дефис, до 32 символов; общая секция — default")

	ErrMethodsUnsupportedForFormat = newDomainError("сужение до методов для контракта этого формата не поддерживается — уберите methods у этой зависимости")
	// Срез до атрибутов (PRT-29) пока умеет только OpenAPI.
	ErrAttributesUnsupportedForFormat = newDomainError("срез до атрибутов для контракта этого формата не поддерживается — уберите attributes у этой зависимости")

	ErrManifestNoDependencies   = newDomainError("в манифесте не объявлено ни одной зависимости")
	ErrManifestDependencyNoName = newDomainError("у зависимости в манифесте не указано имя сервиса")

	ErrManifestNoService         = newDomainError("манифест не объявляет текущий сервис: добавьте секцию [service] с именем сервиса (name)")
	ErrManifestServiceNoName     = newDomainError("в секции [service] манифеста не указано имя сервиса (name)")
	ErrManifestServiceNoContract = newDomainError("манифест не объявляет контракт сервиса: добавьте перечень [[protocols]] или contract в [service]")

	// Перечень [[protocols]] (CLI-23).
	ErrManifestMixedContractForms = newDomainError("контракт объявлен и в [service], и в [[protocols]] — оставьте только перечень [[protocols]]")
	ErrManifestProtocolNoName     = newDomainError("у записи [[protocols]] не указано имя протокола (name)")
	// Сборка (builds publish) несёт ровно один контракт без имени — до
	// многопротокольной сборки катите такие сервисы через protocols publish.
	ErrBuildMultipleContracts = newDomainError("сборка несёт один контракт: несколько записей [[protocols]] в сборке пока не поддерживаются")
	ErrBuildNamedContract     = newDomainError("сборка несёт контракт без имени протокола: именованная запись [[protocols]] в сборке пока не поддерживается")

	ErrNoSession      = newDomainError("вход не выполнен — выполните `stapel auth login`")
	ErrSessionExpired = newDomainError("вход истёк или отозван — войдите заново: `stapel auth login`")

	ErrCancelled           = newDomainError("отменено — в кластере ничего не изменено")
	ErrEmptyClusterName    = newDomainError("укажите имя кластера: --name")
	ErrNoKubeContext       = newDomainError("не удалось определить кластер: в kubeconfig нет активного контекста")
	ErrClusterAccessDenied = newDomainError("вашего доступа не хватает, чтобы выдать права платформе — нужен доступ уровня администратора кластера")
	// Топология — заявление владельца (CLS-03).
	ErrUnknownClusterTopology = newDomainError("топология кластера должна быть одной из: zonal, regional")

	// Установка оператора СУБД в подключённый кластер (DB-05).
	ErrEmptyEngine         = newDomainError("укажите тип СУБД: --engine")
	ErrUnknownEngine       = newDomainError("платформа не поддерживает СУБД этого типа")
	ErrClusterNotConnected = newDomainError("этот кластер не подключён к платформе — сначала выполните stapel clusters connect")
	// Кластер назван явно (DB-10), но такого имени среди подключённых нет.
	ErrNamedClusterNotConnected = newDomainError("кластера с таким именем нет среди подключённых к платформе")
	ErrOperatorInstallDenied    = newDomainError("вашего доступа не хватает, чтобы установить оператор — нужен доступ уровня администратора кластера")
	ErrOperatorNotReady         = newDomainError("оператор установлен, но не поднялся за отведённое время — проверьте его поды в кластере")
	ErrOperatorManifestBroken   = newDomainError("манифест оператора, полученный от платформы, не разбирается")

	// Сборщик вывода сервисов в кластере приложений (TRA-559).
	ErrEmptyLogKey               = newDomainError("укажите ключ приёма логов: --key-file или переменная STAPEL_LOGS_KEY")
	ErrLogCollectorInstallDenied = newDomainError("вашего доступа не хватает, чтобы установить сборщик логов — нужен доступ уровня администратора кластера")
	ErrLogCollectorNotReady      = newDomainError("сборщик логов установлен, но не поднялся за отведённое время — проверьте поды в namespace stapel-logs")

	ErrLoginRequired = newDomainError("платформа требует вход: выполните `stapel auth login` или задайте токен доступа в STAPEL_API_TOKEN")
	ErrTokenRejected = newDomainError("токен из STAPEL_API_TOKEN не принят платформой — он отозван, просрочен или неверен")
	// ErrCITokenRejected — токен запуска GitHub Actions (TRA-485) платформа не
	// приняла: репозиторий не привязан к сервису.
	ErrCITokenRejected = newDomainError("токен запуска GitHub Actions не принят платформой — репозиторий не привязан к сервису на платформе; привяжите его или задайте STAPEL_API_TOKEN")
	// Секрет прежнего вида (до IAP-04) платформа с IAP-05 не принимает: обменять
	// его на JWT нельзя, нужен перевыпуск.
	ErrLegacyToken = newDomainError("токен в STAPEL_API_TOKEN прежнего вида больше не принимается — перевыпустите его в интерфейсе платформы (раздел токенов)")

	// Браузерный вход (IAP-03).
	ErrAuthorizationDenied  = newDomainError("вход не подтверждён в браузере — ничего не сохранено")
	ErrAuthorizationTimeout = newDomainError("ответ из браузера не пришёл — повторите вход")
)

// UnsupportedProtocolFormatError сообщает, какой формат из манифеста CLI не
// поддерживает, и перечисляет поддерживаемые — чтобы опечатка не ушла на
// платформу публикацией не того типа.
type UnsupportedProtocolFormatError struct {
	Name string
}

func (e *UnsupportedProtocolFormatError) Error() string {
	return fmt.Sprintf("формат протокола %q не поддерживается (поддерживаются: %s, %s)", e.Name, ProtocolFormatOpenAPI, ProtocolFormatGRPC)
}

// ManifestProtocolNoContractError — у записи [[protocols]] нет пути к контракту.
type ManifestProtocolNoContractError struct {
	Name string
}

func (e *ManifestProtocolNoContractError) Error() string {
	return fmt.Sprintf("у записи [[protocols]] %q не указан путь к контракту (contract)", e.Name)
}

// ManifestDuplicateProtocolError — имя протокола объявлено в перечне повторно.
type ManifestDuplicateProtocolError struct {
	Name string
}

func (e *ManifestDuplicateProtocolError) Error() string {
	return fmt.Sprintf("протокол %q объявлен в [[protocols]] повторно", e.Name)
}

// ServiceFileMissingError — в каталоге нет файла сервиса (TRA-556).
type ServiceFileMissingError struct {
	// Expected — имя файла, которое ожидалось.
	Expected string
	// Dir — каталог, где его искали.
	Dir string
}

func (e *ServiceFileMissingError) Error() string {
	return fmt.Sprintf("в каталоге %s нет файла сервиса: ожидается %s в корне репозитория (другой путь — флагом --file)", e.Dir, e.Expected)
}

// OrganizationNotFoundError — названной организации нет среди организаций
// пользователя: её не существует или он в ней не участник (TRA-588).
type OrganizationNotFoundError struct {
	Name string
}

func (e *OrganizationNotFoundError) Error() string {
	return fmt.Sprintf("организации «%s» нет среди ваших — выбор не изменён; перечень: `stapel org list`", e.Name)
}

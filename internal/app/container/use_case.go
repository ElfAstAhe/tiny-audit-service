package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Константы, определяющие строковые идентификаторы инстансов бизнес-сценариев (Use Cases) и Unit of Work в DI-контейнере.
const (
	// InstanceUnitOfWork определяет имя инстанса паттерна Unit of Work для управления транзакциями.
	InstanceUnitOfWork string = "unit-of-work"

	// InstanceAuthAuditUC определяет имя финального инстанса UseCase регистрации событий аудита аутентификации.
	InstanceAuthAuditUC string = "auth-audit-uc"
	// InstanceAuthAuditRawUC определяет имя базового инстанса UseCase регистрации событий аудита аутентификации.
	InstanceAuthAuditRawUC string = "auth-audit-raw-uc"
	// InstanceAuthAuditTraceUC определяет имя инстанса UseCase регистрации событий аудита аутентификации, обогащённого трассировкой.
	InstanceAuthAuditTraceUC string = "auth-audit-trace-uc"

	// InstanceAuthListByPeriodUC определяет имя инстанса UseCase получения списка логов аутентификации за период.
	InstanceAuthListByPeriodUC string = "auth-list-by-preiod-uc"
	// InstanceAuthListByPeriodRawUC определяет имя инстанса UseCase получения списка логов аутентификации за период.
	InstanceAuthListByPeriodRawUC string = "auth-list-by-preiod-raw-uc"
	// InstanceAuthListByPeriodTraceUC определяет имя инстанса UseCase получения списка логов аутентификации за период.
	InstanceAuthListByPeriodTraceUC string = "auth-list-by-preiod-trace-uc"

	// InstanceAuthListByUsernameUC определяет имя инстанса UseCase получения логов аутентификации конкретного пользователя.
	InstanceAuthListByUsernameUC string = "auth-list-by-username-uc"
	// InstanceAuthListByUsernameRawUC определяет имя инстанса UseCase получения логов аутентификации конкретного пользователя.
	InstanceAuthListByUsernameRawUC string = "auth-list-by-username-raw-uc"
	// InstanceAuthListByUsernameTraceUC определяет имя инстанса UseCase получения логов аутентификации конкретного пользователя.
	InstanceAuthListByUsernameTraceUC string = "auth-list-by-username-trace-uc"

	// InstanceDataAuditUC определяет имя инстанса UseCase регистрации событий аудита изменений данных.
	InstanceDataAuditUC string = "data-audit-uc"
	// InstanceDataAuditRawUC определяет имя инстанса UseCase регистрации событий аудита изменений данных.
	InstanceDataAuditRawUC string = "data-audit-raw-uc"
	// InstanceDataAuditTraceUC определяет имя инстанса UseCase регистрации событий аудита изменений данных.
	InstanceDataAuditTraceUC string = "data-audit-trace-uc"

	// InstanceDataListByPeriodUC определяет имя инстанса UseCase получения списка логов изменений данных за период.
	InstanceDataListByPeriodUC string = "data-list-by-preiod-uc"
	// InstanceDataListByPeriodRawUC определяет имя инстанса UseCase получения списка логов изменений данных за период.
	InstanceDataListByPeriodRawUC string = "data-list-by-preiod-raw-uc"
	// InstanceDataListByPeriodTraceUC определяет имя инстанса UseCase получения списка логов изменений данных за период.
	InstanceDataListByPeriodTraceUC string = "data-list-by-preiod-trace-uc"

	// InstanceDataListByInstanceUC определяет имя инстанса UseCase получения логов изменений конкретного инстанса данных.
	InstanceDataListByInstanceUC string = "data-list-by-instance-uc"
	// InstanceDataListByInstanceRawUC определяет имя инстанса UseCase получения логов изменений конкретного инстанса данных.
	InstanceDataListByInstanceRawUC string = "data-list-by-instance-raw-uc"
	// InstanceDataListByInstanceTraceUC определяет имя инстанса UseCase получения логов изменений конкретного инстанса данных.
	InstanceDataListByInstanceTraceUC string = "data-list-by-instance-trace-uc"

	// InstanceAuthAuditTailGetUC определяет имя инстанса UseCase извлечения устаревших "хвостов" таблиц аудита аутентификации.
	InstanceAuthAuditTailGetUC string = "auth-audit-tail-get-uc"
	// InstanceAuthAuditTailGetRawUC определяет имя инстанса UseCase извлечения устаревших "хвостов" таблиц аудита аутентификации.
	InstanceAuthAuditTailGetRawUC string = "auth-audit-tail-get-raw-uc"
	// InstanceAuthAuditTailGetTraceUC определяет имя инстанса UseCase извлечения устаревших "хвостов" таблиц аудита аутентификации.
	InstanceAuthAuditTailGetTraceUC string = "auth-audit-tail-get-trace-uc"

	// InstanceAuthAuditTailCutUC определяет имя инстанса UseCase удаления устаревших "хвостов" таблиц аудита аутентификации.
	InstanceAuthAuditTailCutUC string = "auth-audit-tail-cut-uc"
	// InstanceAuthAuditTailCutRawUC определяет имя инстанса UseCase удаления устаревших "хвостов" таблиц аудита аутентификации.
	InstanceAuthAuditTailCutRawUC string = "auth-audit-tail-cut-raw-uc"
	// InstanceAuthAuditTailCutTraceUC определяет имя инстанса UseCase удаления устаревших "хвостов" таблиц аудита аутентификации.
	InstanceAuthAuditTailCutTraceUC string = "auth-audit-tail-cut-trace-uc"

	// InstanceDataAuditTailGetUC определяет имя инстанса UseCase извлечения устаревших "хвостов" таблиц аудита данных.
	InstanceDataAuditTailGetUC string = "data-audit-tail-get-uc"
	// InstanceDataAuditTailGetRawUC определяет имя инстанса UseCase извлечения устаревших "хвостов" таблиц аудита данных.
	InstanceDataAuditTailGetRawUC string = "data-audit-tail-get-raw-uc"
	// InstanceDataAuditTailGetTraceUC определяет имя инстанса UseCase извлечения устаревших "хвостов" таблиц аудита данных.
	InstanceDataAuditTailGetTraceUC string = "data-audit-tail-get-trace-uc"

	// InstanceDataAuditTailCutUC определяет имя инстанса UseCase удаления устаревших "хвостов" таблиц аудита данных.
	InstanceDataAuditTailCutUC string = "data-audit-tail-cut-uc"
	// InstanceDataAuditTailCutRawUC определяет имя инстанса UseCase удаления устаревших "хвостов" таблиц аудита данных.
	InstanceDataAuditTailCutRawUC string = "data-audit-tail-cut-raw-uc"
	// InstanceDataAuditTailCutTraceUC определяет имя инстанса UseCase удаления устаревших "хвостов" таблиц аудита данных.
	InstanceDataAuditTailCutTraceUC string = "data-audit-tail-cut-trace-uc"
)

// UseCaseContainer представляет собой ленивый (lazy) DI-контейнер для конфигурации,
// регистрации и управления жизненным циклом прикладных сценариев и интеракторов бизнес-логики (BLL).
type UseCaseContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*UseCaseContainer)(nil)
var _ container.LazyContainer = (*UseCaseContainer)(nil)

// NewUseCaseContainer создает и инициализирует новый экземпляр ленивого контейнера сценариев UseCaseContainer.
func NewUseCaseContainer(
	orchestrator container.Orchestrator,
) *UseCaseContainer {
	return &UseCaseContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(UseCaseContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

// Init выполняет первичную инициализацию контейнера UseCaseContainer, регистрируя провайдеры для Unit of Work и всех UseCase.
func (ucc *UseCaseContainer) Init(ctx context.Context) error {
	err := errors.Join(
		ucc.RegisterProvider(InstanceUnitOfWork, ucc.producerUnitOfWork),

		ucc.RegisterProvider(InstanceAuthAuditRawUC, ucc.producerAuthAuditRawUC),
		ucc.RegisterProvider(InstanceAuthAuditTraceUC, ucc.producerAuthAuditTraceUC),
		ucc.RegisterProvider(InstanceAuthAuditUC, ucc.producerAuthAuditUC),

		ucc.RegisterProvider(InstanceAuthListByPeriodRawUC, ucc.producerAuthListByPeriodRawUC),
		ucc.RegisterProvider(InstanceAuthListByPeriodTraceUC, ucc.producerAuthListByPeriodTraceUC),
		ucc.RegisterProvider(InstanceAuthListByPeriodUC, ucc.producerAuthListByPeriodUC),

		ucc.RegisterProvider(InstanceAuthListByUsernameRawUC, ucc.producerAuthListByUsernameRawUC),
		ucc.RegisterProvider(InstanceAuthListByUsernameTraceUC, ucc.producerAuthListByUsernameTraceUC),
		ucc.RegisterProvider(InstanceAuthListByUsernameUC, ucc.producerAuthListByUsernameUC),

		ucc.RegisterProvider(InstanceDataAuditRawUC, ucc.producerDataAuditRawUC),
		ucc.RegisterProvider(InstanceDataAuditTraceUC, ucc.producerDataAuditTraceUC),
		ucc.RegisterProvider(InstanceDataAuditUC, ucc.producerDataAuditUC),

		ucc.RegisterProvider(InstanceDataListByPeriodRawUC, ucc.producerDataListByPeriodRawUC),
		ucc.RegisterProvider(InstanceDataListByPeriodTraceUC, ucc.producerDataListByPeriodTraceUC),
		ucc.RegisterProvider(InstanceDataListByPeriodUC, ucc.producerDataListByPeriodUC),

		ucc.RegisterProvider(InstanceDataListByInstanceRawUC, ucc.producerDataListByInstanceRawUC),
		ucc.RegisterProvider(InstanceDataListByInstanceTraceUC, ucc.producerDataListByInstanceTraceUC),
		ucc.RegisterProvider(InstanceDataListByInstanceUC, ucc.producerDataListByInstanceUC),

		ucc.RegisterProvider(InstanceAuthAuditTailGetRawUC, ucc.producerAuthAuditTailGetRawUC),
		ucc.RegisterProvider(InstanceAuthAuditTailGetTraceUC, ucc.producerAuthAuditTailGetTraceUC),
		ucc.RegisterProvider(InstanceAuthAuditTailGetUC, ucc.producerAuthAuditTailGetUC),

		ucc.RegisterProvider(InstanceAuthAuditTailCutRawUC, ucc.producerAuthAuditTailCutRawUC),
		ucc.RegisterProvider(InstanceAuthAuditTailCutTraceUC, ucc.producerAuthAuditTailCutTraceUC),
		ucc.RegisterProvider(InstanceAuthAuditTailCutUC, ucc.producerAuthAuditTailCutUC),

		ucc.RegisterProvider(InstanceDataAuditTailGetRawUC, ucc.producerDataAuditTailGetRawUC),
		ucc.RegisterProvider(InstanceDataAuditTailGetTraceUC, ucc.producerDataAuditTailGetTraceUC),
		ucc.RegisterProvider(InstanceDataAuditTailGetRawUC, ucc.producerDataAuditTailGetUC),

		ucc.RegisterProvider(InstanceDataAuditTailCutRawUC, ucc.producerDataAuditTailCutRawUC),
		ucc.RegisterProvider(InstanceDataAuditTailCutTraceUC, ucc.producerDataAuditTailCutTraceUC),
		ucc.RegisterProvider(InstanceDataAuditTailCutUC, ucc.producerDataAuditTailCutUC),
	)
	if err != nil {
		return errs.NewContainerError(ucc.GetName(), "container init: register producers failed", err)
	}

	return nil
}

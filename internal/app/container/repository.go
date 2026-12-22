package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Константы, определяющие строковые идентификаторы инстансов репозиториев, их метрик и трассирующих оберток в DI-контейнере.
const (
	// InstanceAuthAuditRepo определяет имя инстанса финального репозитория аудита аутентификации.
	InstanceAuthAuditRepo string = "repo-auth-audit"

	// InstanceAuthAuditRawRepo определяет имя инстанса базового репо аудита аутентификации.
	InstanceAuthAuditRawRepo string = "repo-auth-audit-raw"

	// InstanceAuthAuditMetricsRepo определяет имя инстанса репозитория аудита аутентификации, обогащенного сбором метрик.
	InstanceAuthAuditMetricsRepo string = "repo-auth-audit-metrics"

	// InstanceAuthAuditTraceRepo определяет имя инстанса репозитория аудита аутентификации, обогащенного распределенной трассировкой.
	InstanceAuthAuditTraceRepo string = "repo-auth-audit-trace"

	// InstanceDataAuditRepo определяет имя инстанса финального репозитория аудита данных.
	InstanceDataAuditRepo string = "repo-data-audit"

	// InstanceDataAuditRawRepo определяет имя инстанса базового репо аудита данных.
	InstanceDataAuditRawRepo string = "repo-data-audit-raw"

	// InstanceDataAuditMetricsRepo определяет имя инстанса репозитория аудита изменений данных, обогащенного сбором метрик.
	InstanceDataAuditMetricsRepo string = "repo-data-audit-metrics"

	// InstanceDataAuditTraceRepo определяет имя инстанса репозитория аудита изменений данных, обогащенного распределенной трассировкой.
	InstanceDataAuditTraceRepo string = "repo-data-audit-trace"
)

// RepositoryContainer представляет собой ленивый (lazy) DI-контейнер для управления
// жизненным циклом и сквозной регистрацией репозиториев (базовых, метрик и трассировок) слоя доступа к данным (DAL).
type RepositoryContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*RepositoryContainer)(nil)
var _ container.LazyContainer = (*RepositoryContainer)(nil)

// NewRepositoryContainer создает и инициализирует новый экземпляр ленивого контейнера репозиториев RepositoryContainer.
func NewRepositoryContainer(
	orchestrator container.Orchestrator,
) *RepositoryContainer {
	return &RepositoryContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(RepositoryContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

// Init выполняет первичную инициализацию контейнера RepositoryContainer, регистрируя провайдеры для всех типов репозиториев.
func (rc *RepositoryContainer) Init(ctx context.Context) error {
	err := errors.Join(
		rc.RegisterProvider(InstanceAuthAuditRawRepo, rc.producerAuthAuditRawRepo),
		rc.RegisterProvider(InstanceAuthAuditMetricsRepo, rc.producerAuthAuditMetricsRepo),
		rc.RegisterProvider(InstanceAuthAuditTraceRepo, rc.producerAuthAuditTraceRepo),
		rc.RegisterProvider(InstanceAuthAuditRepo, rc.producerAuthAuditRepo),
		rc.RegisterProvider(InstanceDataAuditRawRepo, rc.producerDataAuditRawRepo),
		rc.RegisterProvider(InstanceDataAuditMetricsRepo, rc.producerDataAuditMetricsRepo),
		rc.RegisterProvider(InstanceDataAuditTraceRepo, rc.producerDataAuditTraceRepo),
		rc.RegisterProvider(InstanceDataAuditRepo, rc.producerDataAuditRepo),
	)
	if err != nil {
		return errs.NewContainerError(rc.GetName(), "container init: register producers failed", err)
	}

	return nil
}

package container

import (
	"context"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
)

// Константы, определяющие строковые идентификаторы инстансов ядра приложения, конфигурации и логгера в DI-контейнере.
const (
	// InstanceApplication определяет имя инстанса самого приложения в контейнере.
	InstanceApplication string = "application"

	// InstanceApplicationReadyz определяет имя инстанса функции или флага готовности приложения к работе.
	InstanceApplicationReadyz string = "application-readyz"

	InstanceApplicationLivez    string = "application-livez"
	InstanceApplicationStartupz string = "application-startupz"

	// InstanceConfig определяет имя инстанса корневого объекта конфигурации приложения.
	InstanceConfig string = "config"
)

// AppContainer представляет собой контейнер объектов ядра приложения (App Container),
// управляющий регистрацией конфигурации, логгеров и базовых флагов жизненного цикла.
type AppContainer struct {
	*container.BaseContainer
}

var _ container.Container = (*AppContainer)(nil)

// NewAppContainer создает и инициализирует новый экземпляр базового контейнера AppContainer.
func NewAppContainer(
	orchestrator container.Orchestrator,
) *AppContainer {
	return &AppContainer{
		BaseContainer: container.NewBaseContainer(
			container.WithName(AppContainerName),
			container.WithOrchestrator(orchestrator),
		),
	}
}

// Init выполняет первичную инициализацию контейнера AppContainer.
func (ac *AppContainer) Init(ctx context.Context) error {
	return nil
}

// Close выполняет корректное завершение работы контейнера и освобождение занятых им ресурсов.
func (ac *AppContainer) Close(closeCtx context.Context) error {
	return nil
}

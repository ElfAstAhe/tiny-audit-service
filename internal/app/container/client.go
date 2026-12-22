package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Константы, определяющие строковые идентификаторы инстансов коннекторов, ресиверов и их опций для AMQP и Kafka в DI-контейнере.
const (
	// InstanceLoginAttemptsAMQPConnector определяет имя инстанса общего AMQP-коннектора.
	InstanceLoginAttemptsAMQPConnector string = "amqp-connector"

	// InstanceLoginAttemptsAMQPConnectorConnOpts определяет имя инстанса параметров подключения (connection options) для AMQP-коннектора.
	InstanceLoginAttemptsAMQPConnectorConnOpts string = "amqp-connector-conn-opts"

	// InstanceLoginAttemptsAMQPConnectorSessOpts определяет имя инстанса параметров сессии (session options) для AMQP-коннектора.
	InstanceLoginAttemptsAMQPConnectorSessOpts string = "amqp-connector-sess-opts"

	// InstanceLoginAttemptsAMQPReceiver определяет имя инстанса AMQP-ресивера для получения сообщений о попытках входа.
	InstanceLoginAttemptsAMQPReceiver string = "login-attempts-amqp-receiver"

	// InstanceLoginAttemptsAMQPReceiverReceiverOpts определяет имя инстанса специфичных опций AMQP-ресивера попыток входа.
	InstanceLoginAttemptsAMQPReceiverReceiverOpts string = "login-attempts-amqp-receiver-receiver-opts"

	// InstanceLoginAttemptsKafkaReceiver определяет имя инстанса Kafka-ресивера для получения сообщений о попытках входа.
	InstanceLoginAttemptsKafkaReceiver string = "login-attempts-kafka-receiver"
)

// ClientContainer представляет собой ленивый (lazy) DI-контейнер для управления
// жизненным циклом и опциями внешних клиентов, коннекторов очередей сообщений и ресиверов (AMQP/Kafka).
type ClientContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*ClientContainer)(nil)
var _ container.LazyContainer = (*ClientContainer)(nil)

// NewClientContainer создает и инициализирует новый экземпляр ленивого контейнера клиентов ClientContainer.
func NewClientContainer(
	orchestrator container.Orchestrator,
) *ClientContainer {
	return &ClientContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(ClientContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

// Init выполняет первичную инициализацию контейнера ClientContainer, регистрируя провайдеры для всех брокер-клиентов и их опций.
//
//goland:noinspection DuplicatedCode
func (cc *ClientContainer) Init(ctx context.Context) error {
	err := errors.Join(
		cc.RegisterProvider(InstanceLoginAttemptsKafkaReceiver, cc.providerLoginAttemptsKafkaReceiver),
		cc.RegisterProvider(InstanceLoginAttemptsAMQPReceiver, cc.providerLoginAttemptsAMQPReceiver),
		cc.RegisterProvider(InstanceLoginAttemptsAMQPReceiverReceiverOpts, cc.providerLoginAttemptsAMQPReceiverReceiverOpts),
		cc.RegisterProvider(InstanceLoginAttemptsAMQPConnector, cc.providerLoginAttemptsAMQPConnector),
		cc.RegisterProvider(InstanceLoginAttemptsAMQPConnectorConnOpts, cc.providerLoginAttemptsAMQPConnectorConnOpts),
		cc.RegisterProvider(InstanceLoginAttemptsAMQPConnectorSessOpts, cc.providerLoginAttemptsAMQPConnectorSessOpts),
	)
	if err != nil {
		return errs.NewContainerError(cc.GetName(), "container init: register providers failed", err)
	}

	return nil
}

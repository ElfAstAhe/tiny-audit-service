package container

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Константы, определяющие строковые идентификаторы инстансов криптографических утилит, хелперов и JWT-инструментов в DI-контейнере.
const (
	// InstanceHashCipher определяет имя инстанса утилиты хеширования SHA256.
	InstanceHashCipher string = "sha256-cipher"

	// InstanceDataCipher определяет имя инстанса утилиты симметричного шифрования AES-GCM.
	InstanceDataCipher string = "aes-gcm-cipher"

	// InstanceDataCipherHelper определяет имя инстанса хелпера для шифрования данных.
	InstanceDataCipherHelper string = "data-cipher-helper"

	// InstanceKeysHelper определяет имя инстанса хелпера для управления асимметричными ключами RSA-2048.
	InstanceKeysHelper string = "rsa-2048-keys-helper"

	// InstanceJWTExtractor определяет наименование хелпера экстракции артефактов JWT
	InstanceJWTExtractor string = "jwt-extractor"

	// InstanceHTTPExtractor определяет наименование хелпера экстракции артефактов JWT для http запросов
	InstanceHTTPExtractor string = "http-extractor"

	// InstanceGRPCExtractor определяет наименование хелпера экстракции артефактов JWT для gRPC запросов
	InstanceGRPCExtractor string = "grpc-extractor"
)

// ToolsContainer представляет собой ленивый (lazy) DI-контейнер для управления
// жизненным циклом криптографических инструментов, шифровщиков, генераторов ключей и JWT-хелперов.
type ToolsContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*ToolsContainer)(nil)
var _ container.LazyContainer = (*ToolsContainer)(nil)

// NewToolsContainer создает и инициализирует новый экземпляр ленивого контейнера инструментов ToolsContainer.
func NewToolsContainer(
	orchestrator container.Orchestrator,
) *ToolsContainer {
	return &ToolsContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(ToolsContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

// Init выполняет первичную инициализацию контейнера ToolsContainer, регистрируя провайдеры для всех криптографических хелперов и шифров.
func (tc *ToolsContainer) Init(ctx context.Context) error {
	err := errors.Join(
		tc.RegisterProvider(InstanceHashCipher, tc.producerHashCipher),
		tc.RegisterProvider(InstanceDataCipher, tc.producerDataCipher),
		tc.RegisterProvider(InstanceDataCipherHelper, tc.producerDataCipherHelper),
		tc.RegisterProvider(InstanceKeysHelper, tc.producerKeysHelper),
		tc.RegisterProvider(InstanceJWTExtractor, tc.producerJWTExtractor),
		tc.RegisterProvider(InstanceHTTPExtractor, tc.producerHTTPExtractor),
		tc.RegisterProvider(InstanceGRPCExtractor, tc.producerGRPCExtractor),
	)
	if err != nil {
		return errs.NewContainerError(tc.GetName(), "container init: register providers failed", err)
	}

	return nil
}

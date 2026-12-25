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
	//
	// Утилита используется для одностороннего кодирования ключей до вменяемой длины (32 байта)
	InstanceHashCipher string = "sha256-hash"

	// InstanceDataCipher определяет имя инстанса утилиты симметричного шифрования AES-GCM.
	//
	// Утилита используется для кодирования и декодирования чистых данных
	InstanceDataCipher string = "aes-gcm-cipher"

	// InstanceDataEncodedCipher определяет имя инстанса утилиты енкодера
	//
	// Утилита используется для преобразования строк, под капотом InstanceDataCipher
	InstanceDataEncodedCipher string = "aes-gcm-encoded"

	// InstanceDataPrefixedCipher определяет имя инстанса хелпера для шифрования raw данных.
	//
	// Хелпер используется для однозначной трактовки и проверки кодирования чистых данных (добавляет префикс), под капотом InstanceDataCipher
	InstanceDataPrefixedCipher string = "data-prefixed-cipher"

	// InstanceDataPrefixedEncoder определяет имя инстанса хелпера для шифрования string данных.
	//
	// Хелпер используется для однозначной трактовки и проверки кодирования строк (добавляет префикс(, под капотом InstanceDataEncodedCipher
	InstanceDataPrefixedEncoder string = "data-prefixed-encoder"

	// InstanceKeysHelper определяет имя инстанса хелпера для управления асимметричными ключами RSA-2048.
	//
	// Хелпер используется для манипуляцией парой RSA PKCS#8 ключей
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
		tc.RegisterProvider(InstanceDataEncodedCipher, tc.producerDataEncodedCipher),
		tc.RegisterProvider(InstanceDataPrefixedCipher, tc.producerDataPrefixedCipher),
		tc.RegisterProvider(InstanceDataPrefixedEncoder, tc.producerDataPrefixedEncoder),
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

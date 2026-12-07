package config

import (
	"fmt"
	"time"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// flags
const (
	templateFlagLoginAttemptsReceiverKind          string = "%s-receiver-kind"
	templateFlagLoginAttemptsAMQPConnectorUsername string = "%s-acon-username"
	templateFlagLoginAttemptsAMQPConnectorPassword string = "%s-acon-password"
	templateFlagLoginAttemptsKafkaReceiverUsername string = "%s-krec-username"
	templateFlagLoginAttemptsKafkaReceiverPassword string = "%s-krec-password"
	templateFlagLoginAttemptsBatchSize             string = "%s-batch-size"
	templateFlagLoginAttemptsBatchReadTimeout      string = "%s-batch-read-timeout"
	templateFlagLoginAttemptsAcknowledgeTimeout    string = "%s-ack-timeout"
)

// keys
const (
	templateKeyLoginAttemptsReceiverKind       string = "%s.receiver_kind"
	templateKeyLoginAttemptsBatchSize          string = "%s.batch_size"
	templateKeyLoginAttemptsBatchReadTimeout   string = "%s.batch_read_timeout"
	templateKeyLoginAttemptsAcknowledgeTimeout string = "%s.ack_timeout"
)

// login attempts receiver worker
const (
	defaultLoginAttemptsDispatcherStartInterval      time.Duration = 5 * time.Second
	defaultLoginAttemptsDispatcherScheduleInterval   time.Duration = 1 * time.Minute
	defaultLoginAttemptsDispatcherWorkerCount        int           = 2
	defaultLoginAttemptsDispatcherDataCapacity       int           = 128
	defaultLoginAttemptsDispatcherCompleteProcessing bool          = false
	defaultLoginAttemptsDispatcherShutdownTimeout    time.Duration = 15 * time.Second
)

// login attempts receiver
const (
	defaultLoginAttemptsReceiverKind string = "amqp"
)

// login attempts amqp connector
//
//nolint:gosec // G101 : это dev стенд
const (
	defaultLoginAttemptsAMQPConnectorUsername string = "svc-audit"
	defaultLoginAttemptsAMQPConnectorPassword string = "test"
)

// login attempts amqp receiver (FQQN artemis style)
const (
	// defaultLoginAttemptsAMQPReceiverTargetName - queue/topic (FQQN artemis style)
	defaultLoginAttemptsAMQPReceiverTargetName      string        = "tiny.auth::login.attempts"
	defaultLoginAttemptsAMQPReceiverConnectTimeout  time.Duration = 10 * time.Second
	defaultLoginAttemptsAMQPReceiverShutdownTimeout time.Duration = 10 * time.Second
	defaultLoginAttemptsAMQPReceiverPrefetchCredit  int           = 50
)

// login attempts kafka receiver
const (
	// defaultLoginAttemptsKafkaReceiverTargetName - queue/topic (FQQN kafka style)
	defaultLoginAttemptsKafkaReceiverTargetName string = "tiny.auth.login.attempts"
	defaultLoginAttemptsKafkaReceiverGroupID    string = "tiny-audit"
	defaultLoginAttemptsKafkaReceiverPartition  int    = -1
)

// login attempts
const (
	defaultLoginAttemptsBatchSize          int           = 50
	defaultLoginAttemptsBatchReadTimeout   time.Duration = 2 * time.Second
	defaultLoginAttemptsAcknowledgeTimeout time.Duration = 1 * time.Second
)

// LoginAttemptsConfig содержит параметры конфигурации для воркера обработки попыток входа,
// включая настройки очередей, лимиты пачек (batching), таймауты и специфичные конфиги для AMQP/Kafka.
type LoginAttemptsConfig struct {
	Dispatcher         *libconf.SchedulerDispatcherConfig `mapstructure:"dispatcher" json:"dispatcher,omitempty" yaml:"dispatcher,omitempty" toml:"dispatcher,omitempty"`
	ReceiverKind       string                             `mapstructure:"receiver_kind" json:"receiver_kind,omitempty" yaml:"receiver_kind,omitempty"`
	AMQPConnector      *libconf.AMQPConnectorConfig       `mapstructure:"amqp_connector" json:"amqp_connector,omitempty" yaml:"amqp_connector,omitempty" toml:"amqp_connector,omitempty"`
	AMQPReceiver       *libconf.AMQPReceiverConfig        `mapstructure:"amqp_receiver" json:"amqp_receiver,omitempty" yaml:"amqp_receiver,omitempty" toml:"amqp_receiver,omitempty"`
	KafkaReceiver      *libconf.KafkaReceiverConfig       `mapstructure:"kafka_receiver" json:"kafka_receiver,omitempty" yaml:"kafka_receiver,omitempty" toml:"kafka_receiver,omitempty"`
	BatchSize          int                                `mapstructure:"batch_size" json:"worker_batch_size,omitempty" yaml:"worker_batch_size,omitempty"`
	BatchReadTimeout   time.Duration                      `mapstructure:"batch_read_timeout" json:"worker_batch_read_timeout,omitempty" yaml:"worker_batch_read_timeout,omitempty"`
	AcknowledgeTimeout time.Duration                      `mapstructure:"ack_timeout" json:"worker_ack_timeout,omitempty" yaml:"worker_ack_timeout,omitempty"`
}

// NewLoginAttemptsConfig создает и инициализирует новый экземпляр конфигурации LoginAttemptsConfig с заданными параметрами.
func NewLoginAttemptsConfig(
	dispatcher *libconf.SchedulerDispatcherConfig,
	receiverKind string,
	amqpConnector *libconf.AMQPConnectorConfig,
	amqpReceiver *libconf.AMQPReceiverConfig,
	kafkaReceiver *libconf.KafkaReceiverConfig,
	batchSize int,
	batchReadTimeout time.Duration,
	acknowledgeTimeout time.Duration,
) *LoginAttemptsConfig {
	return &LoginAttemptsConfig{
		Dispatcher:         dispatcher,
		ReceiverKind:       receiverKind,
		AMQPConnector:      amqpConnector,
		AMQPReceiver:       amqpReceiver,
		KafkaReceiver:      kafkaReceiver,
		BatchSize:          batchSize,
		BatchReadTimeout:   batchReadTimeout,
		AcknowledgeTimeout: acknowledgeTimeout,
	}
}

// NewDefaultLoginAttemptsConfig создает экземпляр конфигурации LoginAttemptsConfig, заполненный дефолтными значениями.
func NewDefaultLoginAttemptsConfig() *LoginAttemptsConfig {
	return NewLoginAttemptsConfig(
		libconf.NewSchedulerDispatcherConfig(
			libconf.NewWorkerPoolConfig(
				defaultLoginAttemptsDispatcherWorkerCount,
				defaultLoginAttemptsDispatcherDataCapacity,
				defaultLoginAttemptsDispatcherCompleteProcessing,
				defaultLoginAttemptsDispatcherShutdownTimeout,
			),
			libconf.NewSchedulerConfig(
				defaultLoginAttemptsDispatcherStartInterval,
				defaultLoginAttemptsDispatcherScheduleInterval,
				defaultLoginAttemptsDispatcherShutdownTimeout,
			),
		),
		defaultLoginAttemptsReceiverKind,
		libconf.NewAMQPConnectorConfig(
			libconf.DefaultAMQPConnectorURL,
			libconf.NewBasicCredentialConfig(
				defaultLoginAttemptsAMQPConnectorUsername,
				defaultLoginAttemptsAMQPConnectorPassword,
			),
			libconf.DefaultAMQPConnectorConnectTimeout,
			libconf.DefaultAMQPConnectorIdleTimeout,
			libconf.DefaultAMQPConnectorWriteTimeout,
			libconf.DefaultAMQPConnectorShutdownTimeout,
		),
		libconf.NewAMQPReceiverConfig(
			defaultLoginAttemptsAMQPReceiverTargetName,
			defaultLoginAttemptsAMQPReceiverConnectTimeout,
			defaultLoginAttemptsAMQPReceiverShutdownTimeout,
			defaultLoginAttemptsAMQPReceiverPrefetchCredit,
		),
		libconf.NewKafkaReceiverConfig(
			libconf.DefaultKafkaBrokers,
			defaultLoginAttemptsKafkaReceiverTargetName,
			defaultLoginAttemptsKafkaReceiverGroupID,
			defaultLoginAttemptsKafkaReceiverPartition,
			libconf.DefaultKafkaReceiverConnectTimeout,
			libconf.DefaultKafkaReceiverShutdownTimeout,
			libconf.DefaultKafkaReceiverMinBytes,
			libconf.DefaultKafkaReceiverMaxBytes,
			libconf.DefaultKafkaReceiverMaxWait,
			libconf.NewDefaultBasicCredentialConfig(),
			libconf.DefaultKafkaReceiverHeartbeatInterval,
			libconf.DefaultKafkaReceiverSessionTimeout,
			libconf.DefaultKafkaReceiverRebalanceTimeout,
			libconf.DefaultKafkaReceiverReadTimeout,
			libconf.DefaultKafkaReceiverMaxAttempts,
			libconf.DefaultKafkaReceiverQueueCapacity,
			libconf.DefaultKafkaReceiverStartOffset,
		),
		defaultLoginAttemptsBatchSize,
		defaultLoginAttemptsBatchReadTimeout,
		defaultLoginAttemptsAcknowledgeTimeout,
	)
}

// Validate проверяет валидность типа брокера (ReceiverKind), интервалов, размеров пачек и таймаутов структуры [LoginAttemptsConfig].
func (lac *LoginAttemptsConfig) Validate() error {
	if utils.IsNil(lac) {
		return errs.NewConfigValidateError("login attempts receiver", "config", "LoginAttemptsConfig is nil", nil)
	}
	// dispatcher
	if utils.IsNil(lac.Dispatcher) {
		return errs.NewConfigValidateError("login attempts receiver", "dispatcher", "is required", nil)
	}
	if err := lac.Dispatcher.Validate(); err != nil {
		return errs.NewConfigValidateError("login attempts receiver", "dispatcher", "validation failed", err)
	}
	// receiver kind
	switch lac.ReceiverKind {
	case "amqp":
		// amqp connector
		if utils.IsNil(lac.AMQPConnector) {
			return errs.NewConfigValidateError("login attempts receiver", "amqp_connector", "is required", nil)
		}
		if err := lac.AMQPConnector.Validate(); err != nil {
			return errs.NewConfigValidateError("login attempts receiver", "amqp_connector", "validation failed", err)
		}
		// amqp receiver
		if utils.IsNil(lac.AMQPReceiver) {
			return errs.NewConfigValidateError("login attempts receiver", "amqp_receiver", "is required", nil)
		}
		if err := lac.AMQPReceiver.Validate(); err != nil {
			return errs.NewConfigValidateError("login attempts receiver", "amqp_receiver", "validation failed", err)
		}
	case "kafka":
		// kafka receiver
		if utils.IsNil(lac.KafkaReceiver) {
			return errs.NewConfigValidateError("login attempts receiver", "kafka_receiver", "is required", nil)
		}
		if err := lac.KafkaReceiver.Validate(); err != nil {
			return errs.NewConfigValidateError("login attempts receiver", "kafka_receiver", "validation failed", err)
		}
	default:
		return errs.NewConfigValidateError("login attempts receiver", "receiver_kind", fmt.Sprintf("unknown receiver kind [%s]", lac.ReceiverKind), nil)
	}

	// login attempts
	if lac.BatchSize <= 0 {
		return errs.NewConfigValidateError("login attempts receiver", "batch_size", "must be greater than zero", nil)
	}
	if lac.BatchReadTimeout <= 0 {
		return errs.NewConfigValidateError("login attempts receiver", "batch_read_timeout", "must be greater than zero", nil)
	}
	if lac.AcknowledgeTimeout <= 0 {
		return errs.NewConfigValidateError("login attempts receiver", "ack_timeout", "must be greater than zero", nil)
	}

	return nil
}

func loginAttemptsReceiverSettingsBuilder(keyPrefix, flagPrefix string) *libconf.SettingsBuilder {
	return libconf.NewSettingsBuilder(keyPrefix, flagPrefix).
		// dispatcher
		WithSubBuilder(libconf.NewSettingsBuilder("dispatcher", "").
			// pool
			WithSubBuilder(libconf.NewSettingsBuilder("pool", "").
				WithTemplated(libconf.TemplateKeyPoolWorkerCount, libconf.TemplateFlagPoolWorkerCount, defaultLoginAttemptsDispatcherWorkerCount, "%s pool worker count").
				WithTemplated(libconf.TemplateKeyPoolDataCapacity, libconf.TemplateFlagPoolDataCapacity, defaultLoginAttemptsDispatcherDataCapacity, "%s pool data capacity").
				WithTemplated(libconf.TemplateKeyPoolCompleteProcess, libconf.TemplateFlagPoolCompleteProcess, defaultLoginAttemptsDispatcherCompleteProcessing, "%s pool complete process").
				WithTemplated(libconf.TemplateKeyPoolStopTimeout, libconf.TemplateFlagSchedulerDispatcherPoolStopTimeout, defaultLoginAttemptsDispatcherShutdownTimeout, "%s pool shutdown timeout")).
			// scheduler
			WithSubBuilder(libconf.NewSettingsBuilder("scheduler", "").
				WithTemplated(libconf.TemplateKeySchedulerStartInterval, libconf.TemplateFlagSchedulerStartInterval, defaultLoginAttemptsDispatcherStartInterval, "%s scheduler start interval").
				WithTemplated(libconf.TemplateKeySchedulerScheduleInterval, libconf.TemplateFlagSchedulerScheduleInterval, defaultLoginAttemptsDispatcherScheduleInterval, "%s scheduler schedule interval").
				WithTemplated(libconf.TemplateKeySchedulerStopTimeout, libconf.TemplateFlagSchedulerDispatcherSchedulerStopTimeout, defaultLoginAttemptsDispatcherShutdownTimeout, "%s scheduler shutdown timeout"))).
		// receiver kind
		WithTemplated(templateKeyLoginAttemptsReceiverKind, templateFlagLoginAttemptsReceiverKind, defaultLoginAttemptsReceiverKind, "%s receiver kind (amqp or kafka)").
		// amqp connector
		WithSubBuilder(libconf.NewSettingsBuilder("amqp_connector", "").
			WithTemplated(libconf.TemplateKeyAMQPConnectorURL, libconf.TemplateFlagAMQPConnectorURL, libconf.DefaultAMQPConnectorURL, "%s AMQP server URL").
			WithSubBuilder(libconf.NewSettingsBuilder("creds", "").
				WithTemplated(libconf.TemplateKeyBasicCredsUsername, templateFlagLoginAttemptsAMQPConnectorUsername, defaultLoginAttemptsAMQPConnectorUsername, "%s AMQP server username").
				WithTemplated(libconf.TemplateKeyBasicCredsPassword, templateFlagLoginAttemptsAMQPConnectorPassword, defaultLoginAttemptsAMQPConnectorPassword, "%s AMQP server password")).
			WithTemplated(libconf.TemplateKeyAMQPConnectorConnectTimeout, libconf.TemplateFlagAMQPConnectorConnectTimeout, libconf.DefaultAMQPConnectorConnectTimeout, "%s AMQP connect timeout").
			WithTemplated(libconf.TemplateKeyAMQPConnectorIdleTimeout, libconf.TemplateFlagAMQPConnectorIdleTimeout, libconf.DefaultAMQPConnectorIdleTimeout, "%s AMQP idle timeout").
			WithTemplated(libconf.TemplateKeyAMQPConnectorWriteTimeout, libconf.TemplateFlagAMQPConnectorWriteTimeout, libconf.DefaultAMQPConnectorWriteTimeout, "%s AMQP write timeout").
			WithTemplated(libconf.TemplateKeyAMQPConnectorShutdownTimeout, libconf.TemplateFlagAMQPConnectorShutdownTimeout, libconf.DefaultAMQPConnectorShutdownTimeout, "%s AMQP shutdown timeout")).
		// amqp receiver
		WithSubBuilder(libconf.NewSettingsBuilder("amqp_receiver", "").
			WithTemplated(libconf.TemplateKeyAMQPReceiverTargetName, libconf.TemplateFlagAMQPReceiverTargetName, defaultLoginAttemptsAMQPReceiverTargetName, "%s AMQP queue/topic").
			WithTemplated(libconf.TemplateKeyAMQPReceiverConnectTimeout, libconf.TemplateFlagAMQPReceiverConnectTimeout, defaultLoginAttemptsAMQPReceiverConnectTimeout, "%s AMQP connect timeout").
			WithTemplated(libconf.TemplateKeyAMQPReceiverShutdownTimeout, libconf.TemplateFlagAMQPReceiverShutdownTimeout, defaultLoginAttemptsAMQPReceiverShutdownTimeout, "%s AMQP shutdown timeout").
			WithTemplated(libconf.TemplateKeyAMQPReceiverPrefetchCredit, libconf.TemplateFlagAMQPReceiverPrefetchCredit, defaultLoginAttemptsAMQPReceiverPrefetchCredit, "%s AMQP prefetch credit")).
		// kafka receiver
		WithSubBuilder(libconf.NewSettingsBuilder("kafka_receiver", "").
			WithTemplated(libconf.TemplateKeyKafkaReceiverBrokers, libconf.TemplateFlagKafkaReceiverBrokers, libconf.DefaultKafkaBrokers, "%s Kafka brokers").
			WithTemplated(libconf.TemplateKeyKafkaReceiverTargetName, libconf.TemplateFlagKafkaReceiverTargetName, defaultLoginAttemptsKafkaReceiverTargetName, "%s kafka queue/topic").
			WithTemplated(libconf.TemplateKeyKafkaReceiverGroupID, libconf.TemplateFlagKafkaReceiverGroupID, defaultLoginAttemptsKafkaReceiverGroupID, "%s Kafka group id").
			WithTemplated(libconf.TemplateKeyKafkaReceiverPartition, libconf.TemplateFlagKafkaReceiverPartition, defaultLoginAttemptsKafkaReceiverPartition, "%s Kafka partition").
			WithTemplated(libconf.TemplateKeyKafkaReceiverConnectTimeout, libconf.TemplateFlagKafkaReceiverConnectTimeout, libconf.DefaultKafkaReceiverConnectTimeout, "%s Kafka connect timeout").
			WithTemplated(libconf.TemplateKeyKafkaReceiverShutdownTimeout, libconf.TemplateFlagKafkaReceiverShutdownTimeout, libconf.DefaultKafkaReceiverShutdownTimeout, "%s Kafka shutdown timeout").
			WithTemplated(libconf.TemplateKeyKafkaReceiverMinBytes, libconf.TemplateFlagKafkaReceiverMinBytes, libconf.DefaultKafkaReceiverMinBytes, "%s Kafka receiver min bytes").
			WithTemplated(libconf.TemplateKeyKafkaReceiverMaxBytes, libconf.TemplateFlagKafkaReceiverMaxBytes, libconf.DefaultKafkaReceiverMaxBytes, "%s kafka max bytes").
			WithTemplated(libconf.TemplateKeyKafkaReceiverMaxWait, libconf.TemplateFlagKafkaReceiverMaxWait, libconf.DefaultKafkaReceiverMaxWait, "%s kafka max wait").
			WithSubBuilder(libconf.NewSettingsBuilder("creds", "").
				WithTemplated(libconf.TemplateKeyBasicCredsUsername, templateFlagLoginAttemptsKafkaReceiverUsername, "", "%s Kafka username").
				WithTemplated(libconf.TemplateKeyBasicCredsPassword, templateFlagLoginAttemptsKafkaReceiverPassword, "", "%s Kafka password")).
			WithTemplated(libconf.TemplateKeyKafkaReceiverHeartbeatInterval, libconf.TemplateFlagKafkaReceiverHeartbeatInterval, libconf.DefaultKafkaReceiverHeartbeatInterval, "%s kafka heartbeat interval").
			WithTemplated(libconf.TemplateKeyKafkaReceiverSessionTimeout, libconf.TemplateFlagKafkaReceiverSessionTimeout, libconf.DefaultKafkaReceiverSessionTimeout, "%s kafka session timeout").
			WithTemplated(libconf.TemplateKeyKafkaReceiverRebalanceTimeout, libconf.TemplateFlagKafkaReceiverRebalanceTimeout, libconf.DefaultKafkaReceiverRebalanceTimeout, "%s kafka rebalance timeout").
			WithTemplated(libconf.TemplateKeyKafkaReceiverReadTimeout, libconf.TemplateFlagKafkaReceiverReadTimeout, libconf.DefaultKafkaReceiverReadTimeout, "%s kafka read timeout").
			WithTemplated(libconf.TemplateKeyKafkaReceiverMaxAttempts, libconf.TemplateFlagKafkaReceiverMaxAttempts, libconf.DefaultKafkaReceiverMaxAttempts, "%s kafka max attempts").
			WithTemplated(libconf.TemplateKeyKafkaReceiverQueueCapacity, libconf.TemplateFlagKafkaReceiverQueueCapacity, libconf.DefaultKafkaReceiverQueueCapacity, "%s kafka queue capacity").
			WithTemplated(libconf.TemplateKeyKafkaReceiverStartOffset, libconf.TemplateFlagKafkaReceiverStartOffset, libconf.DefaultKafkaReceiverStartOffset, "%s kafka start offset")).
		// login attempts
		WithTemplated(templateKeyLoginAttemptsBatchSize, templateFlagLoginAttemptsBatchSize, defaultLoginAttemptsBatchSize, "%s batch size").
		WithTemplated(templateKeyLoginAttemptsBatchReadTimeout, templateFlagLoginAttemptsBatchReadTimeout, defaultLoginAttemptsBatchReadTimeout, "%s batch read timeout").
		WithTemplated(templateKeyLoginAttemptsAcknowledgeTimeout, templateFlagLoginAttemptsAcknowledgeTimeout, defaultLoginAttemptsAcknowledgeTimeout, "%s acknowledge timeout")
}

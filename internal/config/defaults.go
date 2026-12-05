package config

import (
	"time"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/spf13/viper"
)

// auth tail cutter
const (
	defaultAuthTCStartInterval      time.Duration = 5 * time.Second
	defaultAuthTCScheduleInterval   time.Duration = 1 * time.Minute
	defaultAuthTCWorkerCount        int           = 2
	defaultAuthTCDataCapacity       int           = 128
	defaultAuthTCCompleteProcessing bool          = false
	defaultAuthTCStopTimeout        time.Duration = 15 * time.Second
	defaultAuthTCTailInterval       time.Duration = 182 * 24 * time.Hour // 182 days
	defaultAuthTCTailCut            bool          = true
)

// data tail cutter
const (
	defaultDataTCStartInterval      time.Duration = 5 * time.Second
	defaultDataTCScheduleInterval   time.Duration = 1 * time.Minute
	defaultDataTCWorkerCount        int           = 2
	defaultDataTCDataCapacity       int           = 128
	defaultDataTCCompleteProcessing bool          = false
	defaultDataTCStopTimeout        time.Duration = 15 * time.Second
	defaultDataTCTailInterval       time.Duration = 365 * 24 * time.Hour // 1 year
	defaultDataTCTailCut            bool          = true
)

//goland:noinspection DuplicatedCode
func applyDefaults(v *viper.Viper) {
	// App
	v.SetDefault(libconf.KeyAppEnv, defaultAppEnv)
	v.SetDefault(libconf.KeyAppInitTimeout, libconf.DefaultAppInitTimeout)
	v.SetDefault(libconf.KeyAppStopTimeout, libconf.DefaultAppStopTimeout)
	v.SetDefault(libconf.KeyAppCloseTimeout, libconf.DefaultAppCloseTimeout)
	v.SetDefault(keyAppNodeName, defaultAppNodeName)
	v.SetDefault(keyAppMaxListLimit, defaultMaxListLimit)
	v.SetDefault(keyAppTokenIssuer, defaultTokenIssuer)
	// auth tc
	v.SetDefault(keyAuthTCStartInterval, defaultAuthTCStartInterval)
	v.SetDefault(keyAuthTCScheduleInterval, defaultAuthTCScheduleInterval)
	v.SetDefault(keyAuthTCWorkerCount, defaultAuthTCWorkerCount)
	v.SetDefault(keyAuthTCDataCapacity, defaultAuthTCDataCapacity)
	v.SetDefault(keyAuthTCCompleteProcessing, defaultAuthTCCompleteProcessing)
	v.SetDefault(keyAuthTCStopTimeout, defaultAuthTCStopTimeout)
	v.SetDefault(keyAuthTCTailInterval, defaultAuthTCTailInterval)
	v.SetDefault(keyAuthTCTailCut, defaultAuthTCTailCut)
	// data tc
	v.SetDefault(keyDataTCStartInterval, defaultDataTCStartInterval)
	v.SetDefault(keyDataTCScheduleInterval, defaultDataTCScheduleInterval)
	v.SetDefault(keyDataTCWorkerCount, defaultDataTCWorkerCount)
	v.SetDefault(keyDataTCDataCapacity, defaultDataTCDataCapacity)
	v.SetDefault(keyDataTCCompleteProcessing, defaultDataTCCompleteProcessing)
	v.SetDefault(keyDataTCStopTimeout, defaultDataTCStopTimeout)
	v.SetDefault(keyDataTCTailInterval, defaultDataTCTailInterval)
	v.SetDefault(keyDataTCTailCut, defaultDataTCTailCut)
	// Auth
	v.SetDefault(libconf.KeyAuthJWTSigningMethod, libconf.DefaultAuthSigningMethod)
	v.SetDefault(libconf.KeyAuthAccessTokenTTL, libconf.DefaultAuthAccessTokenTTL)
	v.SetDefault(libconf.KeyAuthRefreshTokenTTL, libconf.DefaultAuthRefreshTokenTTL)
	// HTTP
	v.SetDefault(libconf.KeyHTTPAddress, libconf.DefaultHTTPAddress)
	v.SetDefault(libconf.KeyHTTPReadTimeout, libconf.DefaultHTTPReadTimeout)
	v.SetDefault(libconf.KeyHTTPWriteTimeout, libconf.DefaultHTTPWriteTimeout)
	v.SetDefault(libconf.KeyHTTPIdleTimeout, libconf.DefaultHTTPIdleTimeout)
	v.SetDefault(libconf.KeyHTTPShutdownTimeout, libconf.DefaultHTTPShutdownTimeout)
	v.SetDefault(libconf.KeyHTTPSecure, libconf.DefaultHTTPSecure)
	v.SetDefault(libconf.KeyHTTPMaxRequestBodySize, libconf.DefaultHTTPMaxRequestBodySize)
	// gRPC
	v.SetDefault(libconf.KeyGRPCAddress, libconf.DefaultGRPCAddress)
	v.SetDefault(libconf.KeyGRPCMaxConnIdle, libconf.DefaultGRPCMaxConnIdle)
	v.SetDefault(libconf.KeyGRPCMaxConnAge, libconf.DefaultGRPCMaxConnAge)
	v.SetDefault(libconf.KeyGRPCMaxConnAgeGrace, libconf.DefaultGRPCMaxConnAgeGrace)
	v.SetDefault(libconf.KeyGRPCTimeout, libconf.DefaultGRPCTimeout)
	v.SetDefault(libconf.KeyGRPCKeepAliveTime, libconf.DefaultGRPCKeepAliveTime)
	v.SetDefault(libconf.KeyGRPCKeepAliveTimeout, libconf.DefaultGRPCKeepAliveTimeout)
	v.SetDefault(libconf.KeyGRPCShutdownTimeout, libconf.DefaultGRPCShutdownTimeout)
	// DB
	v.SetDefault(libconf.KeyDBDriver, libconf.DefaultDBDriver)
	v.SetDefault(libconf.KeyDBDSN, libconf.DefaultDBDSN)
	v.SetDefault(libconf.KeyDBMaxOpenConns, libconf.DefaultDBMaxOpenConns)
	v.SetDefault(libconf.KeyDBMaxIdleConns, libconf.DefaultDBMaxIdleConns)
	v.SetDefault(libconf.KeyDBConnMaxIdleLifetime, libconf.DefaultDBConnMaxIdleLifetime)
	v.SetDefault(libconf.KeyDBConnTimeout, libconf.DefaultDBConnTimeout)
	// Log
	v.SetDefault(libconf.KeyLogLevel, libconf.DefaultLogLevel)
	v.SetDefault(libconf.KeyLogFormat, libconf.DefaultLogFormat)
	// Telemetry
	v.SetDefault(libconf.KeyTelemetryEnabled, libconf.DefaultTelemetryEnabled)
	v.SetDefault(libconf.KeyTelemetryExporterEndpoint, libconf.DefaultTelemetryExporterEndpoint)
	v.SetDefault(libconf.KeyTelemetrySampleRate, libconf.DefaultTelemetrySampleRate)
	v.SetDefault(libconf.KeyTelemetryTimeout, libconf.DefaultTelemetryTimeout)
	// amqp connector
	v.SetDefault(keyAMQPConnectorURL, libconf.DefaultAMQPConnectorURL)
	v.SetDefault(keyAMQPConnectorUsername, defaultAMQPConnectorUsername)
	v.SetDefault(keyAMQPConnectorPassword, defaultAMQPConnectorPassword)
	v.SetDefault(keyAMQPConnectorConnectTimeout, libconf.DefaultAMQPSenderConnectTimeout)
	v.SetDefault(keyAMQPConnectorWriteTimeout, libconf.DefaultAMQPConnectorWriteTimeout)
	v.SetDefault(keyAMQPConnectorIdleTimeout, libconf.DefaultAMQPConnectorIdleTimeout)
	v.SetDefault(keyAMQPConnectorShutdownTimeout, libconf.DefaultAMQPConnectorShutdownTimeout)
	// login attempts worker
	v.SetDefault(keyLoginAttemptsWorkerStartInterval, defaultLoginAttemptsWorkerStartInterval)
	v.SetDefault(keyLoginAttemptsWorkerScheduleInterval, defaultLoginAttemptsWorkerScheduleInterval)
	v.SetDefault(keyLoginAttemptsWorkerWorkerCount, defaultLoginAttemptsWorkerWorkerCount)
	v.SetDefault(keyLoginAttemptsWorkerDataCapacity, defaultLoginAttemptsWorkerDataCapacity)
	v.SetDefault(keyLoginAttemptsWorkerCompleteProcessing, defaultLoginAttemptsWorkerCompleteProcessing)
	v.SetDefault(keyLoginAttemptsWorkerShutdownTimeout, defaultLoginAttemptsWorkerShutdownTimeout)
	v.SetDefault(keyLoginAttemptsWorkerBatchSize, defaultLoginAttemptsWorkerBatchSize)
	v.SetDefault(keyLoginAttemptsWorkerBatchReadTimeout, defaultLoginAttemptsWorkerBatchReadTimeout)
	v.SetDefault(keyLoginAttemptsWorkerAcknowledgeTimeout, defaultLoginAttemptsWorkerAcknowledgeTimeout)
	// login attempts common
	v.SetDefault(keyLoginAttemptsReceiverKind, defaultLoginAttemptsReceiverKind)
	// amqp login attempts receiver
	v.SetDefault(keyLoginAttemptsReceiverAMQPConfigTargetName, defaultLoginAttemptsReceiverAMQPConfigTargetName)
	v.SetDefault(keyLoginAttemptsReceiverAMQPConfigPrefetchCredit, defaultLoginAttemptsReceiverAMQPConfigPrefetchCredit)
	v.SetDefault(keyLoginAttemptsReceiverAMQPConfigConnectTimeout, defaultLoginAttemptsReceiverAMQPConfigConnectTimeout)
	v.SetDefault(keyLoginAttemptsReceiverAMQPConfigShutdownTimeout, defaultLoginAttemptsReceiverAMQPConfigShutdownTimeout)
	// kafka login attempts receiver
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigBrokers, libconf.DefaultKafkaBrokers)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigTargetName, defaultLoginAttemptsReceiverKafkaConfigTargetName)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigPartition, defaultLoginAttemptsReceiverKafkaConfigPartition)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigConnectTimeout, libconf.DefaultKafkaReceiverConnectTimeout)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigShutdownTimeout, libconf.DefaultKafkaReceiverShutdownTimeout)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigMinBytes, libconf.DefaultKafkaReceiverMinBytes)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigMaxBytes, libconf.DefaultKafkaReceiverMaxBytes)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigMaxWait, libconf.DefaultKafkaReceiverMaxWait)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigHeartbeatInterval, libconf.DefaultKafkaReceiverHeartbeatInterval)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigSessionTimeout, libconf.DefaultKafkaReceiverSessionTimeout)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigRebalanceTimeout, libconf.DefaultKafkaReceiverRebalanceTimeout)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigReadTimeout, libconf.DefaultKafkaReceiverReadTimeout)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigMaxAttempts, libconf.DefaultKafkaReceiverMaxAttempts)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigQueueCapacity, libconf.DefaultKafkaReceiverQueueCapacity)
	v.SetDefault(keyLoginAttemptsReceiverKafkaConfigStartOffset, libconf.DefaultKafkaReceiverStartOffset)
}

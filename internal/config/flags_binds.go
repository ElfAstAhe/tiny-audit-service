package config

import (
	"errors"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func bindFlags(flags *pflag.FlagSet, v *viper.Viper) error {
	err := errors.Join(
		// App
		v.BindPFlag(libconf.KeyAppEnv, flags.Lookup(libconf.FlagAppEnv)),
		v.BindPFlag(libconf.KeyAppInitTimeout, flags.Lookup(libconf.FlagAppInitTimeout)),
		v.BindPFlag(libconf.KeyAppStopTimeout, flags.Lookup(libconf.FlagAppStopTimeout)),
		v.BindPFlag(libconf.KeyAppCloseTimeout, flags.Lookup(libconf.FlagAppCloseTimeout)),
		v.BindPFlag(keyAppNodeName, flags.Lookup(FlagAppNodeName)),
		v.BindPFlag(keyAppMaxListLimit, flags.Lookup(FlagAppMaxListLimit)),
		v.BindPFlag(keyAppTokenIssuer, flags.Lookup(FlagAppTokenIssuer)),
		v.BindPFlag(keyAppCipherKey, flags.Lookup(FlagAppCipherKey)),
		v.BindPFlag(keyAppAcceptTokenIssuers, flags.Lookup(FlagAppAcceptTokenIssuers)),
		// auth tc
		v.BindPFlag(keyAuthTCStartInterval, flags.Lookup(FlagAuthTCStartInterval)),
		v.BindPFlag(keyAuthTCScheduleInterval, flags.Lookup(FlagAuthTCScheduleInterval)),
		v.BindPFlag(keyAuthTCWorkerCount, flags.Lookup(FlagAuthTCWorkerCount)),
		v.BindPFlag(keyAuthTCDataCapacity, flags.Lookup(FlagAuthTCDataCapacity)),
		v.BindPFlag(keyAuthTCCompleteProcessing, flags.Lookup(FlagAuthTCCompleteProcessing)),
		v.BindPFlag(keyAuthTCStopTimeout, flags.Lookup(FlagAuthTCStopTimeout)),
		v.BindPFlag(keyAuthTCTailInterval, flags.Lookup(FlagAuthTCTailInterval)),
		v.BindPFlag(keyAuthTCTailCut, flags.Lookup(FlagAuthTCTailCut)),
		// data tc
		v.BindPFlag(keyDataTCStartInterval, flags.Lookup(FlagDataTCStartInterval)),
		v.BindPFlag(keyDataTCScheduleInterval, flags.Lookup(FlagDataTCScheduleInterval)),
		v.BindPFlag(keyDataTCWorkerCount, flags.Lookup(FlagDataTCWorkerCount)),
		v.BindPFlag(keyDataTCDataCapacity, flags.Lookup(FlagDataTCDataCapacity)),
		v.BindPFlag(keyDataTCCompleteProcessing, flags.Lookup(FlagDataTCCompleteProcessing)),
		v.BindPFlag(keyDataTCStopTimeout, flags.Lookup(FlagDataTCStopTimeout)),
		v.BindPFlag(keyDataTCTailInterval, flags.Lookup(FlagDataTCTailInterval)),
		v.BindPFlag(keyDataTCTailCut, flags.Lookup(FlagDataTCTailCut)),
		// Auth
		v.BindPFlag(libconf.KeyAuthJWTSecret, flags.Lookup(FlagAuthJWTSecret)),
		v.BindPFlag(libconf.KeyAuthJWTSigningMethod, flags.Lookup(FlagAuthJWTSigningMethod)),
		v.BindPFlag(libconf.KeyAuthAccessTokenTTL, flags.Lookup(FlagAuthAccessTokenTTL)),
		v.BindPFlag(libconf.KeyAuthRefreshTokenTTL, flags.Lookup(FlagAuthRefreshTokenTTL)),
		v.BindPFlag(libconf.KeyAuthRSAPrivateKeyPath, flags.Lookup(FlagAuthRSAPrivateKeyPath)),
		v.BindPFlag(libconf.KeyAuthMasterPasswordSalt, flags.Lookup(FlagAuthMasterPasswordSalt)),
		// HTTP
		v.BindPFlag(libconf.KeyHTTPAddress, flags.Lookup(FlagHTTPAddress)),
		v.BindPFlag(libconf.KeyHTTPReadTimeout, flags.Lookup(FlagHTTPReadTimeout)),
		v.BindPFlag(libconf.KeyHTTPWriteTimeout, flags.Lookup(FlagHTTPWriteTimeout)),
		v.BindPFlag(libconf.KeyHTTPIdleTimeout, flags.Lookup(FlagHTTPIdleTimeout)),
		v.BindPFlag(libconf.KeyHTTPShutdownTimeout, flags.Lookup(FlagHTTPShutdownTimeout)),
		v.BindPFlag(libconf.KeyHTTPPrivateKeyPath, flags.Lookup(FlagHTTPPrivateKeyPath)),
		v.BindPFlag(libconf.KeyHTTPCertificatePath, flags.Lookup(FlagHTTPCertificatePath)),
		v.BindPFlag(libconf.KeyHTTPSecure, flags.Lookup(FlagHTTPSecure)),
		v.BindPFlag(libconf.KeyHTTPMaxRequestBodySize, flags.Lookup(FlagHTTPMaxRequestBodySize)),
		// gRPC
		v.BindPFlag(libconf.KeyGRPCAddress, flags.Lookup(FlagGRPCAddress)),
		v.BindPFlag(libconf.KeyGRPCMaxConnIdle, flags.Lookup(FlagGRPCMaxConnIdle)),
		v.BindPFlag(libconf.KeyGRPCMaxConnAge, flags.Lookup(FlagGRPCMaxConnAge)),
		v.BindPFlag(libconf.KeyGRPCMaxConnAgeGrace, flags.Lookup(FlagGRPCMaxConnAgeGrace)),
		v.BindPFlag(libconf.KeyGRPCTimeout, flags.Lookup(FlagGRPCTimeout)),
		v.BindPFlag(libconf.KeyGRPCKeepAliveTime, flags.Lookup(FlagGRPCKeepAliveTime)),
		v.BindPFlag(libconf.KeyGRPCKeepAliveTimeout, flags.Lookup(FlagGRPCKeepAliveTimeout)),
		v.BindPFlag(libconf.KeyGRPCShutdownTimeout, flags.Lookup(FlagGRPCShutdownTimeout)),
		// Log
		v.BindPFlag(libconf.KeyLogLevel, flags.Lookup(FlagLogLevel)),
		v.BindPFlag(libconf.KeyLogFormat, flags.Lookup(FlagLogFormat)),
		// DB
		v.BindPFlag(libconf.KeyDBDriver, flags.Lookup(FlagDBDriver)),
		v.BindPFlag(libconf.KeyDBDSN, flags.Lookup(FlagDBDSN)),
		v.BindPFlag(libconf.KeyDBMaxOpenConns, flags.Lookup(FlagDBMaxOpenConns)),
		v.BindPFlag(libconf.KeyDBMaxIdleConns, flags.Lookup(FlagDBMaxIdleConns)),
		v.BindPFlag(libconf.KeyDBConnMaxIdleLifetime, flags.Lookup(FlagDBMaxIdleLifetime)),
		v.BindPFlag(libconf.KeyDBConnTimeout, flags.Lookup(FlagDBConnTimeout)),
		// Telemetry
		v.BindPFlag(libconf.KeyTelemetryEnabled, flags.Lookup(FlagTelemetryEnabled)),
		v.BindPFlag(libconf.KeyTelemetryExporterEndpoint, flags.Lookup(FlagTelemetryExporterEndpoint)),
		v.BindPFlag(libconf.KeyTelemetryServiceName, flags.Lookup(FlagTelemetryServiceName)),
		v.BindPFlag(libconf.KeyTelemetrySampleRate, flags.Lookup(FlagTelemetrySampleRate)),
		v.BindPFlag(libconf.KeyTelemetryTimeout, flags.Lookup(FlagTelemetryTimeout)),
		// amqp connector
		v.BindPFlag(keyAMQPConnectorURL, flags.Lookup(FlagAMQPConnectorURL)),
		v.BindPFlag(keyAMQPConnectorUsername, flags.Lookup(FlagAMQPConnectorUsername)),
		v.BindPFlag(keyAMQPConnectorPassword, flags.Lookup(FlagAMQPConnectorPassword)),
		v.BindPFlag(keyAMQPConnectorConnectTimeout, flags.Lookup(FlagAMQPConnectorConnectTimeout)),
		v.BindPFlag(keyAMQPConnectorWriteTimeout, flags.Lookup(FlagAMQPConnectorWriteTimeout)),
		v.BindPFlag(keyAMQPConnectorIdleTimeout, flags.Lookup(FlagAMQPConnectorIdleTimeout)),
		v.BindPFlag(keyAMQPConnectorShutdownTimeout, flags.Lookup(FlagAMQPConnectorShutdownTimeout)),
		// login attempts common
		v.BindPFlag(keyLoginAttemptsReceiverKind, flags.Lookup(FlagLoginAttemptsReceiverKind)),
		// login attempts worker
		v.BindPFlag(keyLoginAttemptsWorkerStartInterval, flags.Lookup(FlagLoginAttemptsWorkerStartInterval)),
		v.BindPFlag(keyLoginAttemptsWorkerScheduleInterval, flags.Lookup(FlagLoginAttemptsWorkerScheduleInterval)),
		v.BindPFlag(keyLoginAttemptsWorkerWorkerCount, flags.Lookup(FlagLoginAttemptsWorkerWorkerCount)),
		v.BindPFlag(keyLoginAttemptsWorkerDataCapacity, flags.Lookup(FlagLoginAttemptsWorkerDataCapacity)),
		v.BindPFlag(keyLoginAttemptsWorkerCompleteProcessing, flags.Lookup(FlagLoginAttemptsWorkerCompleteProcessing)),
		v.BindPFlag(keyLoginAttemptsWorkerShutdownTimeout, flags.Lookup(FlagLoginAttemptsWorkerShutdownTimeout)),
		v.BindPFlag(keyLoginAttemptsWorkerBatchSize, flags.Lookup(FlagLoginAttemptsWorkerBatchSize)),
		v.BindPFlag(keyLoginAttemptsWorkerBatchReadTimeout, flags.Lookup(FlagLoginAttemptsWorkerBatchReadTimeout)),
		v.BindPFlag(keyLoginAttemptsWorkerAcknowledgeTimeout, flags.Lookup(FlagLoginAttemptsWorkerAcknowledgeTimeout)),
		// amqp login attempts receiver
		v.BindPFlag(keyLoginAttemptsReceiverAMQPConfigTargetName, flags.Lookup(FlagLoginAttemptsReceiverAMQPConfigTargetName)),
		v.BindPFlag(keyLoginAttemptsReceiverAMQPConfigConnectTimeout, flags.Lookup(FlagLoginAttemptsReceiverAMQPConfigConnectTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverAMQPConfigShutdownTimeout, flags.Lookup(FlagLoginAttemptsReceiverAMQPConfigShutdownTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverAMQPConfigPrefetchCredit, flags.Lookup(FLagLoginAttemptsReceiverAMQPConfigPrefetchCredit)),
		// kafka login attempts receiver
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigBrokers, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigBrokers)),
		v.BindPFlag(keyLoginAttemptsReceiverAMQPConfigTargetName, flags.Lookup(FlagLoginAttemptsReceiverAMQPConfigTargetName)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigGroupID, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigGroupID)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigPartition, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigPartition)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigConnectTimeout, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigConnectTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigShutdownTimeout, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigShutdownTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigMinBytes, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigMinBytes)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigMaxBytes, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigMaxBytes)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigMaxWait, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigMaxWait)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigUsername, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigUsername)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigPassword, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigPassword)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigHeartbeatInterval, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigHeartbeatInterval)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigSessionTimeout, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigSessionTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigRebalanceTimeout, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigRebalanceTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigReadTimeout, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigReadTimeout)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigMaxAttempts, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigMaxAttempts)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigQueueCapacity, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigQueueCapacity)),
		v.BindPFlag(keyLoginAttemptsReceiverKafkaConfigStartOffset, flags.Lookup(FlagLoginAttemptsReceiverKafkaConfigStartOffset)),
	)
	if err != nil {
		return errs.NewConfigError("bind flags with keys", err)
	}

	return nil
}

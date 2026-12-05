package config

import (
	"fmt"
	"os"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/tiny-audit-service/internal/usecase"
	"github.com/spf13/pflag"
)

func initFLags() (res *pflag.FlagSet, err error) {
	defer func() {
		if r := recover(); r != nil {
			// Проверяем, является ли r ошибкой
			recoveryErr, ok := r.(error)
			if !ok {
				// Если это строка или что-то другое, приводим к виду error вручную
				recoveryErr = errs.NewConfigError(fmt.Sprintf("panic [%v] recovery", r), nil)
			}
			res = nil
			err = errs.NewConfigError("parse cli flags panic", recoveryErr)
		}
	}()

	res = pflag.NewFlagSet("cmd flags", pflag.PanicOnError)

	// Используем константы Flag...
	{
		// app
		res.String(FlagConfig, "config/config.yaml", "path to config file")
		res.String(libconf.FlagAppEnv, string(defaultAppEnv), "application environment")
		res.Duration(libconf.FlagAppInitTimeout, libconf.DefaultAppInitTimeout, "application init timeout")
		res.Duration(libconf.FlagAppStopTimeout, libconf.DefaultAppStopTimeout, "application stop timeout")
		res.Duration(libconf.FlagAppCloseTimeout, libconf.DefaultAppCloseTimeout, "application close timeout")
		res.String(FlagAppNodeName, defaultAppNodeName, "application node name")
		res.Int(FlagAppMaxListLimit, usecase.DefaultMaxLimit, "max list limit")
		res.String(FlagAppCipherKey, "", "cipher key")
		res.String(FlagAppTokenIssuer, "", "token issuer")
		res.StringSlice(FlagAppAcceptTokenIssuers, []string{}, `accept token issuers separated by comma, like: "issuer1,issuer2,issuer3"`)
		// auth tc
		res.Duration(FlagAuthTCStartInterval, defaultAuthTCStartInterval, "auth tail cutter worker start interval")
		res.Duration(FlagAuthTCScheduleInterval, defaultAuthTCScheduleInterval, "auth tail cutter worker schedule interval")
		res.Int(FlagAuthTCWorkerCount, defaultAuthTCWorkerCount, "auth tail cutter workers count")
		res.Int(FlagAuthTCDataCapacity, defaultAuthTCDataCapacity, "auth tail cutter data capacity")
		res.Bool(FlagAuthTCCompleteProcessing, defaultAuthTCCompleteProcessing, "auth tail cutter try complete data queue on shutdown")
		res.Duration(FlagAuthTCStopTimeout, defaultAuthTCStopTimeout, "auth tail cutter worker stop timeout")
		res.Duration(FlagAuthTCTailInterval, defaultAuthTCTailInterval, "auth tail cutter tail interval")
		res.Bool(FlagAuthTCTailCut, defaultAuthTCTailCut, "auth tail cutter enabler")
		// data tc
		res.Duration(FlagDataTCStartInterval, defaultDataTCStartInterval, "data tail cutter worker start interval")
		res.Duration(FlagDataTCScheduleInterval, defaultDataTCScheduleInterval, "data tail cutter worker schedule interval")
		res.Int(FlagDataTCWorkerCount, defaultDataTCWorkerCount, "data tail cutter workers count")
		res.Int(FlagDataTCDataCapacity, defaultDataTCDataCapacity, "data tail cutter data capacity")
		res.Bool(FlagDataTCCompleteProcessing, defaultDataTCCompleteProcessing, "data tail cutter try complete data queue on shutdown")
		res.Duration(FlagDataTCStopTimeout, defaultDataTCStopTimeout, "data tail cutter worker stop timeout")
		res.Duration(FlagDataTCTailInterval, defaultDataTCTailInterval, "data tail cutter tail interval")
		res.Bool(FlagDataTCTailCut, defaultDataTCTailCut, "data tail cutter enabler")
		// Auth
		res.String(FlagAuthJWTSecret, "", "JWT secret")
		res.String(FlagAuthJWTSigningMethod, libconf.DefaultAuthSigningMethod, "JWT signing method")
		res.Duration(FlagAuthAccessTokenTTL, libconf.DefaultAuthAccessTokenTTL, "JWT access token TTL")
		res.Duration(FlagAuthRefreshTokenTTL, libconf.DefaultAuthRefreshTokenTTL, "JWT refresh token TTL")
		res.String(FlagAuthRSAPrivateKeyPath, "", "RSA private key path")
		res.String(FlagAuthMasterPasswordSalt, "", "master password salt")
		// HTTP
		res.String(FlagHTTPAddress, libconf.DefaultHTTPAddress, "http address")
		res.Duration(FlagHTTPReadTimeout, libconf.DefaultHTTPReadTimeout, "http read timeout")
		res.Duration(FlagHTTPWriteTimeout, libconf.DefaultHTTPWriteTimeout, "http write timeout")
		res.Duration(FlagHTTPIdleTimeout, libconf.DefaultHTTPIdleTimeout, "http idle timeout")
		res.Duration(FlagHTTPShutdownTimeout, libconf.DefaultHTTPShutdownTimeout, "http shutdown timeout")
		res.String(FlagHTTPPrivateKeyPath, "", "http private key path")
		res.String(FlagHTTPCertificatePath, "", "http certificate path")
		res.Bool(FlagHTTPSecure, libconf.DefaultHTTPSecure, "http secure mode")
		res.Int(FlagHTTPMaxRequestBodySize, libconf.DefaultHTTPMaxRequestBodySize, "http max request body size")
		// gRPC
		res.String(FlagGRPCAddress, libconf.DefaultGRPCAddress, "gRPC address")
		res.Duration(FlagGRPCMaxConnIdle, libconf.DefaultGRPCMaxConnIdle, "gRPC max connection idle timeout")
		res.Duration(FlagGRPCMaxConnAge, libconf.DefaultGRPCMaxConnAge, "gRPC max connection age timeout")
		res.Duration(FlagGRPCMaxConnAgeGrace, libconf.DefaultGRPCMaxConnAgeGrace, "gRPC max connection age grace timeout")
		res.Duration(FlagGRPCTimeout, libconf.DefaultGRPCTimeout, "gRPC timeout")
		res.Duration(FlagGRPCKeepAliveTime, libconf.DefaultGRPCKeepAliveTime, "gRPC keep alive timeout")
		res.Duration(FlagGRPCKeepAliveTimeout, libconf.DefaultGRPCKeepAliveTimeout, "gRPC keep alive timeout")
		res.Duration(FlagGRPCShutdownTimeout, libconf.DefaultGRPCShutdownTimeout, "gRPC shutdown timeout")
		// DB
		res.String(FlagDBDSN, libconf.DefaultDBDSN, "database dsn")
		res.String(FlagDBDriver, libconf.DefaultDBDriver, "database driver name/alias")
		res.Int(FlagDBMaxOpenConns, libconf.DefaultDBMaxOpenConns, "db max open connections")
		res.Int(FlagDBMaxIdleConns, libconf.DefaultDBMaxIdleConns, "db max idle connections")
		res.Duration(FlagDBMaxIdleLifetime, libconf.DefaultDBConnMaxIdleLifetime, "db max idle connection lifetime")
		res.Duration(FlagDBConnTimeout, libconf.DefaultDBConnTimeout, "db connection timeout)")
		// Log
		res.String(FlagLogLevel, libconf.DefaultLogLevel, "log level")
		res.String(FlagLogFormat, libconf.DefaultLogFormat, "log format")
		// Telemetry
		res.Bool(FlagTelemetryEnabled, libconf.DefaultTelemetryEnabled, "telemetry enabled")
		res.String(FlagTelemetryServiceName, "", "telemetry service name")
		res.String(FlagTelemetryExporterEndpoint, libconf.DefaultTelemetryExporterEndpoint, "telemetry exporter endpoint")
		res.Float64(FlagTelemetrySampleRate, libconf.DefaultTelemetrySampleRate, "telemetry sample rate")
		res.Duration(FlagTelemetryTimeout, libconf.DefaultTelemetryTimeout, "telemetry timeout")
		// amqp connector
		res.String(FlagAMQPConnectorURL, libconf.DefaultAMQPConnectorURL, "amqp connector url")
		res.String(FlagAMQPConnectorUsername, defaultAMQPConnectorUsername, "amqp connector username")
		res.String(FlagAMQPConnectorPassword, defaultAMQPConnectorPassword, "amqp connector password")
		res.Duration(FlagAMQPConnectorConnectTimeout, libconf.DefaultAMQPConnectorConnectTimeout, "amqp connector connect timeout")
		res.Duration(FlagAMQPConnectorIdleTimeout, libconf.DefaultAMQPConnectorIdleTimeout, "amqp connector idle timeout")
		res.Duration(FlagAMQPConnectorWriteTimeout, libconf.DefaultAMQPConnectorWriteTimeout, "amqp connector write timeout")
		res.Duration(FlagAMQPConnectorShutdownTimeout, libconf.DefaultAMQPConnectorShutdownTimeout, "amqp connector shutdown timeout")
		// login attempts receiver common
		res.String(FlagLoginAttemptsReceiverKind, defaultLoginAttemptsReceiverKind, "login attempts receiver kind")
		// login attempts receiver worker
		res.Duration(FlagLoginAttemptsWorkerStartInterval, defaultLoginAttemptsWorkerStartInterval, "login attempts worker scheduler start interval")
		res.Duration(FlagLoginAttemptsWorkerScheduleInterval, defaultLoginAttemptsWorkerScheduleInterval, "login attempts worker scheduler schedule interval")
		res.Duration(FlagLoginAttemptsWorkerShutdownTimeout, defaultLoginAttemptsWorkerShutdownTimeout, "login attempts worker scheduler shutdown timeout")
		res.Int(FlagLoginAttemptsWorkerWorkerCount, defaultLoginAttemptsWorkerWorkerCount, "login attempts worker pool worker count")
		res.Int(FlagLoginAttemptsWorkerDataCapacity, defaultLoginAttemptsWorkerDataCapacity, "login attempts worker pool data capacity")
		res.Bool(FlagLoginAttemptsWorkerCompleteProcessing, defaultLoginAttemptsWorkerCompleteProcessing, "login attempts worker pool force complete processing")
		res.Int(FlagLoginAttemptsWorkerBatchSize, defaultLoginAttemptsWorkerBatchSize, "login attempts worker batch size")
		res.Duration(FlagLoginAttemptsWorkerBatchReadTimeout, defaultLoginAttemptsWorkerBatchReadTimeout, "login attempts worker batch read timeout")
		res.Duration(FlagLoginAttemptsWorkerAcknowledgeTimeout, defaultLoginAttemptsWorkerAcknowledgeTimeout, "login attempts worker receiver acknowledge timeout")
		// amqp login attempts receiver
		res.String(FlagLoginAttemptsReceiverAMQPConfigTargetName, defaultLoginAttemptsReceiverAMQPConfigTargetName, "amqp login attempts receiver queue/topic name")
		res.Duration(FlagLoginAttemptsReceiverAMQPConfigConnectTimeout, defaultLoginAttemptsReceiverAMQPConfigConnectTimeout, "amqp login attempts receiver connect timeout")
		res.Duration(FlagLoginAttemptsReceiverAMQPConfigShutdownTimeout, defaultLoginAttemptsReceiverAMQPConfigShutdownTimeout, "amqp login attempts receiver shutdown timeout")
		res.Int(FLagLoginAttemptsReceiverAMQPConfigPrefetchCredit, defaultLoginAttemptsReceiverAMQPConfigPrefetchCredit, "amqp login attempts receiver prefetch credit")
		// kafka login attempts receiver
		res.StringSlice(FlagLoginAttemptsReceiverKafkaConfigBrokers, libconf.DefaultKafkaBrokers, "kafka brokers, separated by comma, like: localhost:9092,localhost:9093")
		res.String(FlagLoginAttemptsReceiverKafkaConfigTargetName, defaultLoginAttemptsReceiverKafkaConfigTargetName, "kafka login attempts receiver queue/topic name")
		res.String(FlagLoginAttemptsReceiverKafkaConfigGroupID, "", "kafka login attempts receiver queue/topic group id")
		res.Int(FlagLoginAttemptsReceiverKafkaConfigPartition, defaultLoginAttemptsReceiverKafkaConfigPartition, "kafka login attempts receiver partition (direct consumer")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigConnectTimeout, libconf.DefaultKafkaReceiverConnectTimeout, "kafka login attempts receiver connect timeout")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigShutdownTimeout, libconf.DefaultKafkaReceiverShutdownTimeout, "kafka login attempts receiver shutdown timeout")
		res.Int(FlagLoginAttemptsReceiverKafkaConfigMinBytes, libconf.DefaultKafkaReceiverMinBytes, "kafka login attempts receiver min bytes")
		res.Int(FlagLoginAttemptsReceiverKafkaConfigMaxBytes, libconf.DefaultKafkaReceiverMaxBytes, "kafka login attempts receiver max bytes")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigMaxWait, libconf.DefaultKafkaReceiverMaxWait, "kafka login attempts receiver max wait")
		res.String(FlagLoginAttemptsReceiverKafkaConfigUsername, "", "kafka login attempts receiver username")
		res.String(FlagLoginAttemptsReceiverKafkaConfigPassword, "", "kafka login attempts receiver password")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigHeartbeatInterval, libconf.DefaultKafkaReceiverHeartbeatInterval, "kafka login attempts receiver heartbeat interval")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigSessionTimeout, libconf.DefaultKafkaReceiverSessionTimeout, "kafka login attempts receiver session timeout")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigRebalanceTimeout, libconf.DefaultKafkaReceiverRebalanceTimeout, "kafka login attempts receiver rebalance timeout")
		res.Duration(FlagLoginAttemptsReceiverKafkaConfigReadTimeout, libconf.DefaultKafkaReceiverReadTimeout, "kafka login attempts receiver read timeout")
		res.Int(FlagLoginAttemptsReceiverKafkaConfigMaxAttempts, libconf.DefaultKafkaReceiverMaxAttempts, "kafka login attempts receiver max attempts")
		res.Int(FlagLoginAttemptsReceiverKafkaConfigQueueCapacity, libconf.DefaultKafkaReceiverQueueCapacity, "kafka login attempts receiver queue capacity")
		res.String(FlagLoginAttemptsReceiverKafkaConfigStartOffset, libconf.DefaultKafkaReceiverStartOffset, "kafka login attempts receiver start offset")
	}

	// Парсинг
	err = res.Parse(os.Args[1:])
	if err != nil {
		return nil, err
	}

	return res, err
}

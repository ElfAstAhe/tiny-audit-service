package container

import (
	"fmt"

	"github.com/Azure/go-amqp"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/broker"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/broker/amqp/azure"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/broker/kafka"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

func (cc *ClientContainer) providerLoginAttemptsKafkaReceiver() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}

	receiver, err := kafka.NewReceiver(
		kafka.WithReceiverClientID(confInst.App.NodeName),
		kafka.WithReceiverBrokers(confInst.LoginAttempts.KafkaReceiver.Brokers),
		kafka.WithReceiverTargetName(confInst.LoginAttempts.KafkaReceiver.TargetName),
		kafka.WithReceiverGroupID(confInst.LoginAttempts.KafkaReceiver.GroupID),
		kafka.WithReceiverPartition(confInst.LoginAttempts.KafkaReceiver.Partition),
		kafka.WithReceiverConnectTimeout(confInst.LoginAttempts.KafkaReceiver.ConnectTimeout),
		kafka.WithReceiverShutdownTimeout(confInst.LoginAttempts.KafkaReceiver.ShutdownTimeout),
		kafka.WithReceiverGroupTimeouts(
			confInst.LoginAttempts.KafkaReceiver.HeartbeatInterval,
			confInst.LoginAttempts.KafkaReceiver.SessionTimeout,
			confInst.LoginAttempts.KafkaReceiver.RebalanceTimeout,
			confInst.LoginAttempts.KafkaReceiver.ReadTimeout,
		),
		kafka.WithReceiverRuntimePerformance(
			confInst.LoginAttempts.KafkaReceiver.MaxAttempts,
			confInst.LoginAttempts.KafkaReceiver.QueueCapacity,
			confInst.LoginAttempts.KafkaReceiver.StartOffset,
		),
		kafka.WithReceiverSecurity(
			confInst.LoginAttempts.KafkaReceiver.Creds.Username,
			confInst.LoginAttempts.KafkaReceiver.Creds.Password,
		),
		kafka.WithReceiverFetchBounds(
			confInst.LoginAttempts.KafkaReceiver.MinBytes,
			confInst.LoginAttempts.KafkaReceiver.MaxBytes,
			confInst.LoginAttempts.KafkaReceiver.MaxWait,
		),
	)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceLoginAttemptsKafkaReceiver), err)
	}

	return receiver, nil
}

func (cc *ClientContainer) providerLoginAttemptsAMQPReceiver() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}
	connectorInst, err := container.GetInstance[broker.Connector[*amqp.Session]](InstanceLoginAttemptsAMQPConnector)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}
	receiverConfInst, err := container.GetInstance[*amqp.ReceiverOptions](InstanceLoginAttemptsAMQPReceiverReceiverOpts)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}

	receiver, err := azure.NewReceiver(
		azure.WithReceiverConnector(connectorInst),
		azure.WithReceiverTargetName(confInst.LoginAttempts.AMQPReceiver.TargetName),
		//nolint:gosec // G115 : correct
		azure.WithReceiverLinkCredit(int32(confInst.LoginAttempts.AMQPReceiver.PrefetchCredit)),
		azure.WithReceiverConnectTimeout(confInst.LoginAttempts.AMQPReceiver.ConnectTimeout),
		azure.WithReceiverShutdownTimeout(confInst.LoginAttempts.AMQPReceiver.ShutdownTimeout),
		azure.WithReceiverOpts(receiverConfInst),
	)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceLoginAttemptsAMQPReceiver), err)
	}

	return receiver, nil
}

func (cc *ClientContainer) providerLoginAttemptsAMQPReceiverReceiverOpts() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}

	return &amqp.ReceiverOptions{
		Name: confInst.App.NodeName,
		//nolint:gosec // G115 : correct
		Credit: int32(confInst.LoginAttempts.AMQPReceiver.PrefetchCredit),
	}, nil
}

func (cc *ClientContainer) providerLoginAttemptsAMQPConnector() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}
	connOpts, err := container.GetInstance[*amqp.ConnOptions](InstanceLoginAttemptsAMQPConnectorConnOpts)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}
	sessOpts, err := container.GetInstance[*amqp.SessionOptions](InstanceLoginAttemptsAMQPConnectorSessOpts)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}

	connectorInst, err := azure.NewConnector(
		azure.WithConnectorURL(confInst.LoginAttempts.AMQPConnector.URL),
		azure.WithConnectorConnectTimeout(confInst.LoginAttempts.AMQPConnector.ConnectTimeout),
		azure.WithConnectorShutdownTimeout(confInst.LoginAttempts.AMQPConnector.ShutdownTimeout),
		azure.WithConnectorConnOpts(connOpts),
		azure.WithConnectorSessionOpts(sessOpts),
	)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceLoginAttemptsAMQPConnector), err)
	}

	return connectorInst, nil
}

func (cc *ClientContainer) providerLoginAttemptsAMQPConnectorConnOpts() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(cc.GetName(), "provider: retrieve instance failed", err)
	}

	return &amqp.ConnOptions{
		HostName:     confInst.App.NodeName,
		IdleTimeout:  confInst.LoginAttempts.AMQPConnector.IdleTimeout,
		WriteTimeout: confInst.LoginAttempts.AMQPConnector.WriteTimeout,
		SASLType:     amqp.SASLTypePlain(confInst.LoginAttempts.AMQPConnector.Creds.Username, confInst.LoginAttempts.AMQPConnector.Creds.Password),
	}, nil
}

func (cc *ClientContainer) providerLoginAttemptsAMQPConnectorSessOpts() (any, error) {
	return &amqp.SessionOptions{
		MaxLinks: 4,
	}, nil
}

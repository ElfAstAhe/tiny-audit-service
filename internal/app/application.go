package app

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/app"
	libcontainer "github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/tiny-audit-service/internal/app/container"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

// Application является главным входным компонентом микросервиса,
// инкапсулирующим конфигурацию, логгер и оркестратор всех DI-контейнеров приложения.
type Application struct {
	*app.BaseApplication
	conf *config.Config
	log  logger.Logger
}

var _ app.Application = (*Application)(nil)

// NewApplication инициализирует функциональные опции, конструирует глобальный оркестратор,
// монтирует полный стек слоеных DI-контейнеров инфраструктуры и возвращает инстанс Application.
func NewApplication(opts ...Option) (*Application, error) {
	// create instance
	res := &Application{}
	// setup
	for _, opt := range opts {
		opt(res)
	}
	// orchestrator
	orch := container.NewOrchestrator(res.conf, res.log)
	libcontainer.SetDefaultOrchestrator(orch)
	// embed
	res.BaseApplication = app.NewBaseApplication(
		app.WithOrchestrator(orch),
		app.WithCloseTimeout(res.conf.App.CloseTimeout),
		app.WithStopTimeout(res.conf.App.StopTimeout),
	)
	// orchestrator and containers
	err := errors.Join(
		// app container
		res.GetOrchestrator().Register(container.NewAppContainer(res.GetOrchestrator())),
		// tools container
		res.GetOrchestrator().Register(container.NewToolsContainer(res.GetOrchestrator())),
		// auth container
		res.GetOrchestrator().Register(container.NewAuthContainer(res.GetOrchestrator())),
		// client container
		res.GetOrchestrator().Register(container.NewClientContainer(res.GetOrchestrator())),
		// infra container
		res.GetOrchestrator().Register(container.NewInfraContainer(res.GetOrchestrator())),
		// postgres container
		res.GetOrchestrator().Register(container.NewPgContainer(res.GetOrchestrator())),
		// repository container
		res.GetOrchestrator().Register(container.NewRepositoryContainer(res.GetOrchestrator())),
		// use case container
		res.GetOrchestrator().Register(container.NewUseCaseContainer(res.GetOrchestrator())),
		// facade container
		res.GetOrchestrator().Register(container.NewFacadeContainer(res.GetOrchestrator())),
		// services container (inner kitchen)
		res.GetOrchestrator().Register(container.NewServiceContainer(res.GetOrchestrator())),
		// worker container
		res.GetOrchestrator().Register(container.NewWorkerContainer(res.GetOrchestrator())),
		// http container
		res.GetOrchestrator().Register(container.NewHTTPContainer(res.GetOrchestrator())),
		// gRPC container
		res.GetOrchestrator().Register(container.NewGRPCContainer(res.GetOrchestrator())),
	)
	if err != nil {
		return nil, errs.NewCommonError("application create failed", err)
	}

	return res, nil
}

// Init выполняет регистрацию инстанса самого приложения во внутреннем DI-контейнере и запускает
// последовательную фазу инициализации всех зарегистрированных в оркестраторе компонентов.
func (app *Application) Init() error {
	appCnt, err := app.GetOrchestrator().GetContainer(container.AppContainerName)
	if err != nil {
		return errs.NewCommonError("app init", err)
	}
	err = errors.Join(
		appCnt.RegisterInstance(container.InstanceApplication, app),
		appCnt.RegisterInstance(container.InstanceApplicationReadyz, app.IsReady),
		appCnt.RegisterInstance(container.InstanceApplicationLivez, app.IsAlive),
		appCnt.RegisterInstance(container.InstanceApplicationStartupz, app.IsStarted),
	)
	if err != nil {
		return errs.NewCommonError("app init", err)
	}

	return app.BaseApplication.Init()
}

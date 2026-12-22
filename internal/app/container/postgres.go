package container

import (
	"context"
	"errors"
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/metrics"
	"github.com/ElfAstAhe/go-service-template/pkg/migration"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
	"github.com/hellofresh/health-go/v5"
	healthPg "github.com/hellofresh/health-go/v5/checks/pgx5"
)

// Константы, определяющие строковые идентификаторы инстансов базы данных, мигратора и менеджера транзакций в DI-контейнере.
const (
	// InstanceDBPg определяет имя инстанса подключения к базе данных.
	InstanceDBPg string = "db-pg"

	// InstanceDBPgExecutor определяет наименование инстанса исполнителя запросов в БД
	InstanceDBPgExecutor string = "db-pg-executor"

	// InstanceDBPgErrorDecipher определяет наименование инстанса дешифровщика ошибок БД
	InstanceDBPgErrorDecipher string = "db-pg-error-decipher"

	// InstanceDBPgMigrator определяет имя инстанса утилиты выполнения миграций БД.
	InstanceDBPgMigrator string = "db-pg-migrator"

	// InstanceTM определяет имя инстанса менеджера транзакций (Transaction Manager).
	InstanceTM string = "tm"
)

// PgContainer представляет собой ленивый (lazy) DI-контейнер для управления
// жизненным циклом пула соединений PostgreSQL, пингования БД и автоматического наката миграций.
type PgContainer struct {
	*container.BaseLazyContainer
}

var _ container.Container = (*PgContainer)(nil)
var _ container.LazyContainer = (*PgContainer)(nil)

// NewPgContainer создает и инициализирует новый экземпляр контейнера базы данных PgContainer.
func NewPgContainer(
	orchestrator container.Orchestrator,
) *PgContainer {
	return &PgContainer{
		BaseLazyContainer: container.NewBaseLazyContainer(
			container.WithLazyName(DBContainerName),
			container.WithLazyOrchestrator(orchestrator),
		),
	}
}

// Init выполняет инициализацию контейнера: регистрирует провайдеры, пингует базу данных для проверки
// связи, инициализирует мигратор и накатывает новые SQL-скрипты изменений (Migrate Up).
func (pc *PgContainer) Init(initCtx context.Context) error {
	// add providers
	err := errors.Join(
		pc.RegisterProvider(InstanceDBPg, pc.producerDBPg),
		pc.RegisterProvider(InstanceDBPgExecutor, pc.producerDBPgExecutor),
		pc.RegisterProvider(InstanceDBPgErrorDecipher, pc.producerDBPgErrorDecipher),
		pc.RegisterProvider(InstanceDBPgMigrator, pc.producerDBPgMigrator),
		pc.RegisterProvider(InstanceTM, pc.producerTM),
	)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: register producers failed", err)
	}
	// init db instance
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	// check db connection
	err = dbInst.Ping(initCtx)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: check db failed", err)
	}
	// init db metrics
	metrics.InitDBMetrics(dbInst)
	// migrate up
	migrator, err := container.GetInstance[migration.Migrator](InstanceDBPgMigrator)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgMigrator), err)
	}
	// migrate up
	err = migrator.Up(initCtx)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: up migrator failed", err)
	}
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceConfig), err)
	}
	// db metrics
	healthInst, err := container.GetInstance[*health.Health](InstanceHealthMonitoring)
	if err != nil {
		return errs.NewContainerError(pc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceHealthMonitoring), err)
	}
	err = healthInst.Register(health.Config{
		Name:      dbInst.GetDriver(),
		Timeout:   confInst.DB.ConnTimeout,
		SkipOnErr: true,
		Check: healthPg.New(healthPg.Config{
			DSN: confInst.DB.DSN,
		}),
	})
	if err != nil {
		return errs.NewContainerError(pc.GetName(), "container init: register db health monitoring failed", err)
	}

	return nil
}

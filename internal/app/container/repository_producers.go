package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/tiny-audit-service/internal/domain"
	"github.com/ElfAstAhe/tiny-audit-service/internal/repository"
	"github.com/ElfAstAhe/tiny-audit-service/internal/repository/metrics"
	"github.com/ElfAstAhe/tiny-audit-service/internal/repository/trace"
)

//goland:noinspection DuplicatedCode
func (rc *RepositoryContainer) producerAuthAuditRawRepo() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	errDecipherInst, err := container.GetInstance[db.ErrorDecipher](InstanceDBPgErrorDecipher)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgErrorDecipher), err)
	}
	execInst, err := container.GetInstance[db.Executor](InstanceDBPgExecutor)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgExecutor), err)
	}

	res, err := repository.NewAuthAudit(dbInst.GetDriver(), execInst, errDecipherInst)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: create %s instance failed", InstanceAuthAuditRepo), err)
	}

	return res, nil
}

func (rc *RepositoryContainer) producerAuthAuditMetricsRepo() (any, error) {
	repo, err := container.GetInstance[domain.AuthAuditRepository](InstanceAuthAuditRawRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditRawRepo), err)
	}

	return metrics.NewAuthAuditRepository(repo), nil
}

func (rc *RepositoryContainer) producerAuthAuditTraceRepo() (any, error) {
	repo, err := container.GetInstance[domain.AuthAuditRepository](InstanceAuthAuditMetricsRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditMetricsRepo), err)
	}

	return trace.NewAuthAuditRepository(repo), nil
}

func (rc *RepositoryContainer) producerAuthAuditRepo() (any, error) {
	repo, err := container.GetInstance[domain.AuthAuditRepository](InstanceAuthAuditTraceRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditTraceRepo), err)
	}

	return repo, nil
}

//goland:noinspection DuplicatedCode
func (rc *RepositoryContainer) producerDataAuditRawRepo() (any, error) {
	dbInst, err := container.GetInstance[db.DB](InstanceDBPg)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPg), err)
	}
	errDecipherInst, err := container.GetInstance[db.ErrorDecipher](InstanceDBPgErrorDecipher)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgErrorDecipher), err)
	}
	execInst, err := container.GetInstance[db.Executor](InstanceDBPgExecutor)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDBPgExecutor), err)
	}

	res, err := repository.NewDataAudit(dbInst.GetDriver(), execInst, errDecipherInst)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("producer: create %s instance failed", InstanceDataAuditRawRepo), err)
	}

	return res, nil
}

func (rc *RepositoryContainer) producerDataAuditMetricsRepo() (any, error) {
	repo, err := container.GetInstance[domain.DataAuditRepository](InstanceDataAuditRawRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDataAuditRawRepo), err)
	}

	return metrics.NewDataAuditRepository(repo), nil
}

func (rc *RepositoryContainer) producerDataAuditTraceRepo() (any, error) {
	repo, err := container.GetInstance[domain.DataAuditRepository](InstanceDataAuditMetricsRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDataAuditMetricsRepo), err)
	}

	return trace.NewDataAuditRepository(repo), nil
}

func (rc *RepositoryContainer) producerDataAuditRepo() (any, error) {
	repo, err := container.GetInstance[domain.DataAuditRepository](InstanceDataAuditTraceRepo)
	if err != nil {
		return nil, errs.NewContainerError(rc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceDataAuditTraceRepo), err)
	}

	return repo, nil
}

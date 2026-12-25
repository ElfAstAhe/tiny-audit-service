package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/db"
	libdom "github.com/ElfAstAhe/go-service-template/pkg/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	libextdom "github.com/ElfAstAhe/go-service-template/pkg/ext/domain"
	libextuc "github.com/ElfAstAhe/go-service-template/pkg/ext/usecase"
	libuc "github.com/ElfAstAhe/go-service-template/pkg/usecase"
	"github.com/ElfAstAhe/tiny-audit-service/internal/domain"
	"github.com/ElfAstAhe/tiny-audit-service/internal/usecase"
	"github.com/ElfAstAhe/tiny-audit-service/internal/usecase/trace"
)

func (ucc *UseCaseContainer) producerUnitOfWork() (any, error) {
	tmInst, err := container.GetInstance[db.TransactionManager](InstanceTM)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTM), err)
	}

	return libuc.NewUnitOfWork(tmInst, nil), nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerAuthAuditRawUC() (any, error) {
	uwInst, err := container.GetInstance[libdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceUnitOfWork), err)
	}
	authAuditRepoInst, err := container.GetInstance[domain.AuthAuditRepository](InstanceAuthAuditRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditRepo), err)
	}

	return trace.NewAuthAuditUseCase("AuthAuditUseCase", usecase.NewAuthAudit(uwInst, authAuditRepoInst)), nil
}

func (ucc *UseCaseContainer) producerAuthAuditTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.AuthAuditUseCase](InstanceAuthAuditRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditRawUC), err)
	}

	return trace.NewAuthAuditUseCase("AuthAuditUseCase", rawUCInst), nil
}

// producerAuthAuditUC сборка финального usecase.AuthAuditUseCase
func (ucc *UseCaseContainer) producerAuthAuditUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.AuthAuditUseCase](InstanceAuthAuditTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditTraceUC), err)
	}

	return traceUCInst, nil
}

func (ucc *UseCaseContainer) producerAuthListByPeriodRawUC() (any, error) {
	authAuditRepoInst, err := container.GetInstance[domain.AuthAuditRepository](InstanceAuthAuditRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthAuditRepo), err)
	}

	return trace.NewAuthListByPeriodUseCase("AuthListByPeriodUseCase", usecase.NewAuthListByPeriod(authAuditRepoInst)), nil
}

func (ucc *UseCaseContainer) producerAuthListByPeriodTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.AuthListByPeriodUseCase](InstanceAuthListByPeriodRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthListByPeriodRawUC), err)
	}

	return trace.NewAuthListByPeriodUseCase("AuthListByPeriodUseCase", rawUCInst), nil
}

// producerAuthListByPeriodUC сборка финального usecase.AuthListByPeriodUseCase
func (ucc *UseCaseContainer) producerAuthListByPeriodUC() (any, error) {
	traceUCInst, err := container.GetInstance[usecase.AuthListByPeriodUseCase](InstanceAuthListByPeriodTraceUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthListByPeriodTraceUC), err)
	}

	return traceUCInst, nil
}

func (ucc *UseCaseContainer) producerAuthListByUsernameRawUC() (any, error) {
	authAuditRepoInst, err := container.GetInstance[domain.AuthAuditRepository](InstanceAuthAuditTraceRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return trace.NewAuthListByUsernameUseCase("AuthListByUsernameUseCase", usecase.NewAuthListByUsername(authAuditRepoInst)), nil
}

func (ucc *UseCaseContainer) producerAuthListByUsernameTraceUC() (any, error) {
	rawUCInst, err := container.GetInstance[usecase.AuthListByUsernameUseCase](InstanceAuthListByUsernameRawUC)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceAuthListByUsernameRawUC), err)
	}

	res, err := trace.NewAuthListByUsernameUseCase("AuthListByUsernameUseCase", rawUCInst)
}

func (ucc *UseCaseContainer) producerDataAuditRawUC() (any, error) {
	uwInst, err := container.GetInstance[libdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	dataAuditRepoInst, err := container.GetInstance[domain.DataAuditRepository](InstanceDataAuditTraceRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return trace.NewDataAuditUseCase("DataAuditUseCase", usecase.NewDataAudit(uwInst, dataAuditRepoInst)), nil
}

func (ucc *UseCaseContainer) producerDataListByPeriodRawUC() (any, error) {
	dataAuditRepoInst, err := container.GetInstance[domain.DataAuditRepository](InstanceDataAuditTraceRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return trace.NewDataListByPeriodUseCase("DataListByPeriodUseCase", usecase.NewDataListByPeriod(dataAuditRepoInst)), nil
}

func (ucc *UseCaseContainer) producerDataListByInstanceRawUC() (any, error) {
	dataAuditRepoInst, err := container.GetInstance[domain.DataAuditRepository](InstanceDataAuditTraceRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return trace.NewDataListByInstanceUseCase("DataListByInstanceUseCase", usecase.NewDataListByInstance(dataAuditRepoInst)), nil
}

func (ucc *UseCaseContainer) producerAuthAuditTailGetRawUC() (any, error) {
	tailRepoInst, err := container.GetInstance[libextdom.TailRepository[string]](InstanceAuthAuditRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return libextuc.NewTailGet[string](tailRepoInst), nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerAuthAuditTailCutRawUC() (any, error) {
	uwInst, err := container.GetInstance[libdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	tailRepoInst, err := container.GetInstance[libextdom.TailRepository[string]](InstanceAuthAuditRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return libextuc.NewTailCut[string](uwInst, tailRepoInst), nil
}

func (ucc *UseCaseContainer) producerDataAuditTailGetRawUC() (any, error) {
	tailRepoInst, err := container.GetInstance[libextdom.TailRepository[string]](InstanceDataAuditRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return libextuc.NewTailGet[string](tailRepoInst), nil
}

//goland:noinspection DuplicatedCode
func (ucc *UseCaseContainer) producerDataAuditTailCutRawUC() (any, error) {
	uwInst, err := container.GetInstance[libdom.UnitOfWork](InstanceUnitOfWork)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}
	tailRepoInst, err := container.GetInstance[libextdom.TailRepository[string]](InstanceDataAuditRepo)
	if err != nil {
		return nil, errs.NewContainerError(ucc.GetName(), "provider: retrieve instance failed", err)
	}

	return libextuc.NewTailCut[string](uwInst, tailRepoInst), nil
}

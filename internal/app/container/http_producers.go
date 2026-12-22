package container

import (
	"fmt"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/helper"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http/middleware"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
	"github.com/ElfAstAhe/tiny-audit-service/internal/facade"
	"github.com/ElfAstAhe/tiny-audit-service/internal/transport/rest"
	"github.com/hellofresh/health-go/v5"
)

//goland:noinspection DuplicatedCode
func (hc *HTTPContainer) providerChiRouter() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	logInst, err := container.GetInstance[logger.Logger](InstanceLogger)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	readyzInst, err := container.GetInstance[func() bool](InstanceApplicationReady)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	jwtHelperInst, err := container.GetInstance[*helper.JWTHelper](InstanceJWTHelper)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	jwtHTTPHelperInst, err := container.GetInstance[*helper.JWTHTTPHelper](InstanceJWTHTTPHelper)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	authHelperInst, err := container.GetInstance[auth.Helper](InstanceAuthHelper)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	authFacadeInst, err := container.GetInstance[facade.AuthAudit](InstanceRBACAuthFacade)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	dataFacadeInst, err := container.GetInstance[facade.DataAudit](InstanceRBACDataFacade)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	healthInst, err := container.GetInstance[*health.Health](InstanceHealthStatus)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}

	return rest.NewAppRouter(
		rest.WithConfig(confInst),
		rest.WithLogger(logInst),
		rest.WithJwtHelper(jwtHelperInst),
		rest.WithJwtHTTPHelper(jwtHTTPHelperInst),
		rest.WithAuthHelper(authHelperInst),
		rest.WithHealth(healthInst),
		rest.WithReadyz(readyzInst),
		rest.WithAuthAuditFacade(authFacadeInst),
		rest.WithDataAuditFacade(dataFacadeInst),
	)
}

//goland:noinspection DuplicatedCode
func (hc *HTTPContainer) providerHTTPRunner() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve [%s] instance failed", InstanceConfig), err)
	}
	routerInst, err := container.GetInstance[http.Router](InstanceHTTPRouter)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve [%s] instance failed", InstanceHTTPRouter), err)
	}

	runner, err := http.NewRunner(
		http.WithName("main-http-server"),
		http.WithConfig(confInst.HTTP),
		http.WithRouter(routerInst),
	)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: create %s failed", InstanceHTTPRunner), err)
	}

	return runner, nil
}

func (hc *HTTPContainer) providerAuthProviders() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve [%s] instance failed", InstanceConfig), err)
	}
	var res []middleware.HTTPAuthProvider
	// JWT
	if !utils.IsNil(confInst.Auth.JWT) && confInst.Auth.JWT.Enabled {
		jwtAuthInst, err := container.GetInstance[auth.Authenticator](InstanceJWTAuthenticator)
		if err != nil {
			return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve [%s] instance failed", InstanceJWTAuthenticator), err)
		}
		res = append(res, &)
	}

	return res, nil
}

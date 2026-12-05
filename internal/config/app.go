package config

import (
	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	libextconf "github.com/ElfAstAhe/go-service-template/pkg/ext/config"
)

// default
//
//nolint:gosec // G101 : dev/test default conf vals
const (
	defaultAppEnv       string = libconf.AppEnvDevelopment
	defaultAppNodeName  string = ApplicationName
	defaultMaxListLimit int    = 100
)

// AppConfig расширяет базовую конфигурацию фреймворка, инкапсулируя метаданные,
// лимиты выборок, параметры криптографии и правила валидации токенов безопасности микросервиса.
type AppConfig struct {
	*libextconf.AppConfig `mapstructure:",squash"`
}

// NewAppConfig — параметризованный конструктор для явного формирования конфигурационной структуры.
func NewAppConfig(
	base *libextconf.AppConfig,
	tokenIssuer string,
) *AppConfig {
	return &AppConfig{
		AppConfig:   base,
		TokenIssuer: tokenIssuer,
	}
}

// NewDefaultAppConfig создает дефолтный профиль конфигурации, использующий константы базового шаблона.
func NewDefaultAppConfig() *AppConfig {
	return NewAppConfig(
		libextconf.NewDefaultAppConfig(defaultAppEnv, defaultAppNodeName),
		defaultTokenIssuer,
	)
}

// Validate проверяет целостность и бизнес-валидность загруженных параметров конфигурации на фазе холодного старта.
func (ac *AppConfig) Validate() error {
	if err := ac.AppConfig.Validate(); err != nil {
		return errs.NewConfigValidateError("app", "base", "validation failed", err)
	}

	// ToDo: restore in future
	//if len(ac.AcceptTokenIssuers) == 0 {
	//	return errs.NewConfigValidateError("app", "accept-token-issuers", "must not be empty", nil)
	//}

	return nil
}

func buildAppSettings() libconf.Settings {
	return append(
		libextconf.BuildDefaultAppSettings(),
		libconf.NewSetting(keyAppTokenIssuer, flagAppTokenIssuer, defaultTokenIssuer, "token issuer"),
	)
}

package config

import (
	"strings"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	libextconf "github.com/ElfAstAhe/go-service-template/pkg/ext/config"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	// AppGroupName определяет константное системное имя группы горизонтально масштабированных микросервисов
	AppGroupName string = "tiny-audit-service"
	// ApplicationName определяет константное системное имя текущего микросервиса, реальное наименование будет в Config.App.NodeName
	ApplicationName string = "tiny-audit-service"
)

// Config является центральным агрегатором (композитным паспортом) всей конфигурации микросервиса.
//
// Сводит воедино все настройки приложения
type Config struct {
	App           *libextconf.AppConfig        `mapstructure:"app" json:"app,omitempty" yaml:"app,omitempty" toml:"app,omitempty"`
	Auth          *libconf.AuthConfig          `mapstructure:"auth" json:"auth,omitempty" yaml:"auth,omitempty" toml:"auth,omitempty"`
	AuthTC        *libextconf.TailCutterConfig `mapstructure:"auth_tc" json:"auth_tc,omitempty" yaml:"auth_tc,omitempty" toml:"auth_tc,omitempty"`
	DataTC        *libextconf.TailCutterConfig `mapstructure:"data_tc" json:"data_tc,omitempty" yaml:"data_tc,omitempty" toml:"data_tc,omitempty"`
	HTTP          *libconf.HTTPConfig          `mapstructure:"http" json:"http,omitempty" yaml:"http,omitempty" toml:"http,omitempty"`
	GRPC          *libconf.GRPCConfig          `mapstructure:"grpc" json:"grpc,omitempty" yaml:"grpc,omitempty" toml:"grpc,omitempty"`
	Log           *LogConfig                   `mapstructure:"log" json:"log,omitempty" yaml:"log,omitempty" toml:"log,omitempty"`
	DB            *libconf.PgDBConfig          `mapstructure:"db" json:"db,omitempty" yaml:"db,omitempty" toml:"db,omitempty"`
	Telemetry     *libconf.TelemetryConfig     `mapstructure:"telemetry" json:"telemetry,omitempty" yaml:"telemetry,omitempty" toml:"telemetry,omitempty"`
	LoginAttempts *LoginAttemptsConfig         `mapstructure:"la_receiver" json:"la_receiver,omitempty" yaml:"la_receiver,omitempty" toml:"la_receiver,omitempty"`
}

// Переменные для динамической инжекции метаданных сборки компилятором через linker flags (-ldflags)
var (
	AppName      string
	AppVersion   string
	AppBuildTime string
)

// NewConfig — параметризованный конструктор для явного формирования агрегированного объекта конфигурации.
func NewConfig(
	app *libextconf.AppConfig,
	auth *libconf.AuthConfig,
	authTC *libextconf.TailCutterConfig,
	dataTC *libextconf.TailCutterConfig,
	HTTP *libconf.HTTPConfig,
	GRPC *libconf.GRPCConfig,
	log *LogConfig,
	db *libconf.PgDBConfig,
	telemetry *libconf.TelemetryConfig,
	loginAttempts *LoginAttemptsConfig,
) *Config {
	return &Config{
		App:           app,
		AuthTC:        authTC,
		DataTC:        dataTC,
		Auth:          auth,
		HTTP:          HTTP,
		GRPC:          GRPC,
		Log:           log,
		DB:            db,
		Telemetry:     telemetry,
		LoginAttempts: loginAttempts,
	}
}

// NewDefaultConfig инициализирует объект конфигурации со стандартными значениями таймаутов и лимитов по умолчанию.
func NewDefaultConfig() *Config {
	return NewConfig(
		libextconf.NewDefaultAppConfig(libconf.DefaultAppEnv, ApplicationName),
		libconf.NewDefaultAuthConfig(),
		libextconf.NewDefaultTailCutterConfig(),
		libextconf.NewDefaultTailCutterConfig(),
		libconf.NewDefaultHTTPConfig(),
		libconf.NewDefaultGRPCConfig(),
		NewDefaultLogConfig(),
		libconf.NewDefaultPgDBConfig(),
		libconf.NewDefaultTelemetryConfig(),
		NewDefaultLoginAttemptsConfig(),
	)
}

// Validate итерируется по вееру зарегистрированных вложенных конфигураций и каскадно запускает их проверку целостности.
func (c *Config) Validate() error {
	validators := []interface {
		Validate() error
	}{
		c.App,
		c.Auth,
		c.AuthTC,
		c.DataTC,
		c.HTTP,
		c.GRPC,
		c.Log,
		c.DB,
		c.Telemetry,
		c.LoginAttempts,
	}

	for _, validator := range validators {
		if err := validator.Validate(); err != nil {
			return err
		}
	}

	return nil
}

// Load поэтапно собирает итоговую конфигурацию в соответствии с приоритетом: Flags -> ENV -> YAML -> Defaults.
func Load() (*Config, error) {
	// 0. logger
	log := logger.GetLogger("config")

	// 1. Instances.
	settings := buildSettings()
	v := viper.New()
	fs := pflag.NewFlagSet("app-cmd-flags", pflag.PanicOnError)

	// 2. Init flags.
	if err := settings.InitFlags(fs); err != nil {
		return nil, errs.NewConfigError("flags initialization failed", err)
	}

	// 3. Init keys.
	if err := settings.InitKeys(v); err != nil {
		return nil, errs.NewConfigError("keys initialization failed", err)
	}

	// 4. Binds.
	if err := settings.BindKeysAndFlags(v, fs); err != nil {
		return nil, errs.NewConfigError("keys and flags binding failed", err)
	}

	// 5. Настройка Переменных окружения (ENV). Используем механизм AutomaticEnv
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	// 6. Чтение файла конфигурации
	confPath := v.GetString(libconf.KeyConfig)
	v.SetConfigFile(confPath)

	if err := v.ReadInConfig(); err != nil {
		// Если файла нет — это предупреждение, но не фатальная ошибка (могут быть ENV)
		log.Warnf("config file not found [%s]\n", confPath)
	}

	// 7. Маппинг в структуру
	var res = NewDefaultConfig()
	if err := v.Unmarshal(res); err != nil {
		return nil, errs.NewConfigError("failed to unmarshal config struct", err)
	}

	// 8. Итоговая валидация по всем слоям
	if err := res.Validate(); err != nil {
		return nil, errs.NewConfigError("config validation failed", err)
	}

	return res, nil
}

package config

import (
	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	libconfauth "github.com/ElfAstAhe/go-service-template/pkg/config/auth"
	libconfdb "github.com/ElfAstAhe/go-service-template/pkg/config/db"
	libconftran "github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	libextconf "github.com/ElfAstAhe/go-service-template/pkg/ext/config"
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
	Auth          *libconfauth.Config          `mapstructure:"auth" json:"auth,omitempty" yaml:"auth,omitempty" toml:"auth,omitempty"`
	AuthTC        *libextconf.TailCutterConfig `mapstructure:"auth_tc" json:"auth_tc,omitempty" yaml:"auth_tc,omitempty" toml:"auth_tc,omitempty"`
	DataTC        *libextconf.TailCutterConfig `mapstructure:"data_tc" json:"data_tc,omitempty" yaml:"data_tc,omitempty" toml:"data_tc,omitempty"`
	HTTP          *libconftran.HTTPConfig      `mapstructure:"http" json:"http,omitempty" yaml:"http,omitempty" toml:"http,omitempty"`
	GRPC          *libconftran.GRPCConfig      `mapstructure:"grpc" json:"grpc,omitempty" yaml:"grpc,omitempty" toml:"grpc,omitempty"`
	Log           *LogConfig                   `mapstructure:"log" json:"log,omitempty" yaml:"log,omitempty" toml:"log,omitempty"`
	DB            *libconfdb.PgConfig          `mapstructure:"db" json:"db,omitempty" yaml:"db,omitempty" toml:"db,omitempty"`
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
	auth *libconfauth.Config,
	authTC *libextconf.TailCutterConfig,
	dataTC *libextconf.TailCutterConfig,
	HTTP *libconftran.HTTPConfig,
	GRPC *libconftran.GRPCConfig,
	log *LogConfig,
	db *libconfdb.PgConfig,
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
		libconfauth.NewDefaultConfig(),
		libextconf.NewDefaultTailCutterConfig(),
		libextconf.NewDefaultTailCutterConfig(),
		libconftran.NewDefaultHTTPConfig(),
		libconftran.NewDefaultGRPCConfig(),
		NewDefaultLogConfig(),
		libconfdb.NewDefaultPgConfig(),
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
	return libconf.Load(buildSettings, NewDefaultConfig)
}

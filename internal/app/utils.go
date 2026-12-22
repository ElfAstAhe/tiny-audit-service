package app

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	liblog "github.com/ElfAstAhe/go-service-template/pkg/logger"
	liblogzap "github.com/ElfAstAhe/go-service-template/pkg/logger/zap"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

// BuildAppLoggerOptions формирует набор функциональных опций [pkglog.Option] для инициализации
// глобального логгера приложения на основе загруженной конфигурации [config.Config].
func BuildAppLoggerOptions(conf *config.Config) ([]liblog.Option, error) {
	logEnv, err := liblogzap.ParseEnvironment(conf.App.Env)
	if err != nil {
		return nil, errs.NewCommonError("failed to parse log environment variables", err)
	}

	options := []liblog.Option{
		liblog.WithCaller(conf.Log.Caller),
		liblog.WithStackTraceLevel(liblog.Level(conf.Log.StackTraceLevel)),
		liblog.WithBuilder(liblogzap.Builder),
	}
	if conf.Log.Console.Enabled {
		options = append(options,
			liblog.WithSinkFactory(
				liblogzap.ConsoleFactoryBuilder(
					liblogzap.WithConsoleEnv(logEnv),
					liblogzap.WithConsoleLevel(liblog.Level(conf.Log.Console.Level)),
					liblogzap.WithConsoleEncoder(liblogzap.EncoderName(conf.Log.Console.Encoder)),
					liblogzap.WithConsoleTimeEncoder(liblogzap.TimeEncoderName(conf.Log.Console.TimeEncoder)),
					liblogzap.WithConsoleColored(conf.Log.Console.Colored))))
	}
	if conf.Log.File.Enabled {
		options = append(options,
			liblog.WithSinkFactory(
				liblogzap.FileFactoryBuilder(
					liblogzap.WithFileEnv(logEnv),
					liblogzap.WithFileLevel(liblog.Level(conf.Log.File.Level)),
					liblogzap.WithFileEncoder(liblogzap.EncoderName(conf.Log.File.Encoder)),
					liblogzap.WithFileTimeEncoder(liblogzap.TimeEncoderName(conf.Log.File.TimeEncoder)),
					liblogzap.WithFilePath(conf.Log.File.FilePath),
					liblogzap.WithFileMaxSizeMb(conf.Log.File.MaxSizeMb),
					liblogzap.WithFileMaxAgeDays(conf.Log.File.MaxAgeDays),
					liblogzap.WithFileMaxBackups(conf.Log.File.MaxBackups),
					liblogzap.WithFileBackupNameLocalTime(conf.Log.File.BackupsLocalTime),
					liblogzap.WithFileCompress(conf.Log.File.Compress))))
	}

	return options, nil
}

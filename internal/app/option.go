package app

import (
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

// Option определяет сигнатуру функции для конфигурирования структуры Application.
type Option func(*Application)

// WithConfig возвращает опцию для настройки корневой конфигурации приложения.
func WithConfig(conf *config.Config) Option {
	return func(app *Application) {
		app.conf = conf
	}
}

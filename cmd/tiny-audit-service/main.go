package main

import (
	"os"

	libapp "github.com/ElfAstAhe/go-service-template/pkg/app"
	"github.com/ElfAstAhe/tiny-audit-service/internal/app"
	"github.com/ElfAstAhe/tiny-audit-service/internal/config"
)

// @title           Audit Service API
// @version         1.0
// @description     Сервис аудита
// @termsOfService  Free use

// @contact.name   API Support
// @contact.url    https://github.com/ElfAstAhe/tiny-audit-service
// @contact.email  elf.ast.ahe@gmail.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org

// @BasePath  /
//
//goland:noinspection SpellCheckingInspection
func main() {
	if err := libapp.Bootstrap(
		config.Load,
		app.BuildAppLoggerOptions,
		func(conf *config.Config) (libapp.Application, error) {
			return app.NewApplication(app.WithConfig(conf))
		},
	); err != nil {
		os.Exit(1)
	}
}

package config

import (
	"time"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	libextconf "github.com/ElfAstAhe/go-service-template/pkg/ext/config"
)

const (
	defaultTelemetryServiceName string = AppGroupName
	defaultConfigFile           string = "./tiny-audit-service.yaml"
)

// tail cutter
const (
	defaultTailCutterStartInterval      time.Duration = 5 * time.Second
	defaultTailCutterScheduleInterval   time.Duration = 1 * time.Minute
	defaultTailCutterWorkerCount        int           = 2
	defaultTailCutterDataCapacity       int           = 128
	defaultTailCutterCompleteProcessing bool          = false
	defaultTailCutterStopTimeout        time.Duration = 15 * time.Second
	defaultTailCutterTailLimit          int           = 50
	defaultTailCutterTailInterval       time.Duration = 365 * 24 * time.Hour // 1 year
	defaultTailCutterTailCut            bool          = true
)

func buildSettings() libconf.Settings {
	return libconf.NewRootSettingsBuilder().
		WithSetting(libconf.KeyConfig, libconf.FlagConfig, defaultConfigFile, "application config file").
		WithSubBuilder(libextconf.FullAppSettingsBuilder("app", "app")).
		WithSubBuilder(libconf.FullAuthSettingsBuilder("auth", "auth")).
		WithSubBuilder(tailCutterSettingsBuilder("auth_tc", "auth-tc")).
		WithSubBuilder(tailCutterSettingsBuilder("data_tc", "data-tc")).
		WithSubBuilder(libconf.FullHTTPSettingsBuilder("http", "http")).
		WithSubBuilder(libconf.FullGRPCSettingsBuilder("grpc", "grpc")).
		WithSubBuilder(logSettingsBuilder("log", "log")).
		WithSubBuilder(libconf.FullPgDBSettingsBuilder("db", "db")).
		WithSubBuilder(telemetrySettingsBuilder()).
		WithSubBuilder(loginAttemptsReceiverSettingsBuilder("la_receiver", "la-receiver")).
		Build()
}

func telemetrySettingsBuilder() *libconf.SettingsBuilder {
	return libconf.DefaultTelemetrySettingsBuilder("telemetry", "telemetry").
		WithTemplated(libconf.TemplateKeyTelemetryServiceName, libconf.TemplateFlagTelemetryServiceName, defaultTelemetryServiceName, "%s app service name")
}

func tailCutterSettingsBuilder(keyPrefix, flagPrefix string) *libconf.SettingsBuilder {
	return libconf.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithSubBuilder(libconf.NewSettingsBuilder("dispatcher", "").
			WithSubBuilder(libconf.NewSettingsBuilder("pool", "").
				WithTemplated(libconf.TemplateKeyPoolWorkerCount, libconf.TemplateFlagPoolWorkerCount, defaultTailCutterWorkerCount, "%s worker count").
				WithTemplated(libconf.TemplateKeyPoolDataCapacity, libconf.TemplateFlagPoolDataCapacity, defaultTailCutterDataCapacity, "%s data capacity").
				WithTemplated(libconf.TemplateKeyPoolCompleteProcess, libconf.TemplateFlagPoolCompleteProcess, defaultTailCutterCompleteProcessing, "%s complete process").
				WithTemplated(libconf.TemplateKeyPoolStopTimeout, libconf.TemplateFlagSchedulerDispatcherPoolStopTimeout, defaultTailCutterStopTimeout, "%s stop timeout")).
			WithSubBuilder(libconf.NewSettingsBuilder("scheduler", "").
				WithTemplated(libconf.TemplateKeySchedulerStartInterval, libconf.TemplateFlagSchedulerStartInterval, defaultTailCutterStartInterval, "%s start interval").
				WithTemplated(libconf.TemplateKeySchedulerScheduleInterval, libconf.TemplateFlagSchedulerScheduleInterval, defaultTailCutterScheduleInterval, "%s schedule interval").
				WithTemplated(libconf.TemplateKeySchedulerStopTimeout, libconf.TemplateFlagSchedulerDispatcherSchedulerStopTimeout, defaultTailCutterStopTimeout, "%s stop timeout"))).
		WithTemplated(libextconf.TemplateKeyTailCutterTailLimit, libextconf.TemplateFlagTailCutterTailLimit, defaultTailCutterTailLimit, "%s tail limit").
		WithTemplated(libextconf.TemplateKeyTailCutterTailInterval, libextconf.TemplateFlagTailCutterTailInterval, defaultTailCutterTailInterval, "%s tail interval").
		WithTemplated(libextconf.TemplateKeyTailCutterTailCut, libextconf.TemplateFlagTailCutterTailCut, defaultTailCutterTailCut, "%s tail cut")
}

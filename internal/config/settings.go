package config

import (
	"time"

	libconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	libconfauth "github.com/ElfAstAhe/go-service-template/pkg/config/auth"
	libconfdb "github.com/ElfAstAhe/go-service-template/pkg/config/db"
	libconftran "github.com/ElfAstAhe/go-service-template/pkg/config/transport"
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
		WithSubBuilder(libconfauth.FullConfigSettingsBuilder("auth", "auth")).
		WithSubBuilder(tailCutterSettingsBuilder("auth_tc", "auth-tc")).
		WithSubBuilder(tailCutterSettingsBuilder("data_tc", "data-tc")).
		WithSubBuilder(libconftran.FullHTTPSettingsBuilder("http", "http")).
		WithSubBuilder(libconftran.FullGRPCSettingsBuilder("grpc", "grpc")).
		WithSubBuilder(logSettingsBuilder("log", "log")).
		WithSubBuilder(libconfdb.FullPgSettingsBuilder("db", "db")).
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
				WithTemplated(libconftran.TemplateKeyPoolWorkerCount, libconftran.TemplateFlagPoolWorkerCount, defaultTailCutterWorkerCount, "%s worker count").
				WithTemplated(libconftran.TemplateKeyPoolDataCapacity, libconftran.TemplateFlagPoolDataCapacity, defaultTailCutterDataCapacity, "%s data capacity").
				WithTemplated(libconftran.TemplateKeyPoolCompleteProcess, libconftran.TemplateFlagPoolCompleteProcess, defaultTailCutterCompleteProcessing, "%s complete process").
				WithTemplated(libconftran.TemplateKeyPoolStopTimeout, libconftran.TemplateFlagSchedulerDispatcherPoolStopTimeout, defaultTailCutterStopTimeout, "%s stop timeout")).
			WithSubBuilder(libconf.NewSettingsBuilder("scheduler", "").
				WithTemplated(libconftran.TemplateKeySchedulerStartInterval, libconftran.TemplateFlagSchedulerStartInterval, defaultTailCutterStartInterval, "%s start interval").
				WithTemplated(libconftran.TemplateKeySchedulerScheduleInterval, libconftran.TemplateFlagSchedulerScheduleInterval, defaultTailCutterScheduleInterval, "%s schedule interval").
				WithTemplated(libconftran.TemplateKeySchedulerStopTimeout, libconftran.TemplateFlagSchedulerDispatcherSchedulerStopTimeout, defaultTailCutterStopTimeout, "%s stop timeout"))).
		WithTemplated(libextconf.TemplateKeyTailCutterTailLimit, libextconf.TemplateFlagTailCutterTailLimit, defaultTailCutterTailLimit, "%s tail limit").
		WithTemplated(libextconf.TemplateKeyTailCutterTailInterval, libextconf.TemplateFlagTailCutterTailInterval, defaultTailCutterTailInterval, "%s tail interval").
		WithTemplated(libextconf.TemplateKeyTailCutterTailCut, libextconf.TemplateFlagTailCutterTailCut, defaultTailCutterTailCut, "%s tail cut")
}

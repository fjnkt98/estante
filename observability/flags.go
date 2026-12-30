package observability

import "github.com/urfave/cli/v3"

func StringFlag(name, env, value, usage string) *cli.StringFlag {
	return &cli.StringFlag{
		Name:    name,
		Value:   value,
		Usage:   usage,
		Sources: cli.EnvVars(env),
	}
}

func Flags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name:    "otel-sdk-disabled",
			Usage:   "disable the OpenTelemetry SDK",
			Sources: cli.EnvVars("OTEL_SDK_DISABLED"),
		},
		StringFlag("otel-exporter-otlp-endpoint", "OTEL_EXPORTER_OTLP_ENDPOINT", "", "OTLP exporter endpoint"),
	}
}

func Load(cmd *cli.Command) Config {
	return Config{
		Disabled: cmd.Bool("otel-sdk-disabled"),
		Endpoint: cmd.String("otel-exporter-otlp-endpoint"),
	}
}

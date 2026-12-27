package logger

import (
	"flag"
	"log/slog"
	"os"
)

type Config struct {
	dev   *bool
	level *string
}

func GetConfig(flagSet *flag.FlagSet) Config {
	return Config{
		dev:   flagSet.Bool("log-dev", false, "Log as text instead of JSON"),
		level: flagSet.String("log-level", "info", "Log level (debug, info, warn, error)"),
	}
}

func Init(config Config) error {
	var level slog.Level
	if err := level.UnmarshalText([]byte(*config.level)); err != nil {
		return err
	}

	options := &slog.HandlerOptions{Level: level}

	var handler slog.Handler = slog.NewJSONHandler(os.Stdout, options)
	if *config.dev {
		handler = slog.NewTextHandler(os.Stdout, options)
	}

	slog.SetDefault(slog.New(handler))

	return nil
}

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

func GetConfig(fs *flag.FlagSet) Config {
	return Config{
		dev:   fs.Bool("log-dev", false, "Log as text instead of JSON"),
		level: fs.String("log-level", "info", "Log level (debug, info, warn, error)"),
	}
}

// Init sets the default slog logger.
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

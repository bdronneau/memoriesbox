package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bdronneau/memoriesbox/pkg/db"
	"github.com/bdronneau/memoriesbox/pkg/logger"
	"github.com/bdronneau/memoriesbox/pkg/repositories"
	"github.com/bdronneau/memoriesbox/pkg/web"

	"github.com/peterbourgon/ff/v3"
)

//go:embed templates static
var content embed.FS

func main() {
	if err := run(); err != nil && !errors.Is(err, flag.ErrHelp) {
		slog.Error("memoriesbox stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	flagSet := flag.NewFlagSet("memoriesbox", flag.ContinueOnError)

	dbConfig := db.GetConfig(flagSet)
	webConfig := web.GetConfig(flagSet)
	loggerConfig := logger.GetConfig(flagSet)

	if err := ff.Parse(flagSet, os.Args[1:], ff.WithEnvVarPrefix("MEMORIESBOX")); err != nil {
		return fmt.Errorf("parse configuration: %w", err)
	}

	if err := logger.Init(loggerConfig); err != nil {
		return fmt.Errorf("configure logger: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	database, err := db.New(ctx, dbConfig)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() { _ = database.Close() }()

	webApp, err := web.New(webConfig, content, repositories.New(database))
	if err != nil {
		return fmt.Errorf("configure web server: %w", err)
	}

	return webApp.Start(ctx)
}

package db

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	connectTimeout = 5 * time.Second
	maxOpenConns   = 10
)

var ErrNoHost = errors.New("no host for database connection")

type Config struct {
	host     *string
	user     *string
	name     *string
	password *string
	port     *int
	sslMode  *string
}

func GetConfig(flagSet *flag.FlagSet) Config {
	return Config{
		host:     flagSet.String("db-host", "localhost", "DB Hostname"),
		user:     flagSet.String("db-user", "memoriesbox", "DB User"),
		name:     flagSet.String("db-name", "memoriesbox", "DB Name"),
		sslMode:  flagSet.String("db-ssl", "prefer", "DB SSLMode"),
		password: flagSet.String("db-password", "memoriesbox", "DB Password"),
		port:     flagSet.Int("db-port", 5432, "DB Port"),
	}
}

func New(ctx context.Context, config Config) (*sql.DB, error) {
	if strings.TrimSpace(*config.host) == "" {
		return nil, ErrNoHost
	}

	database, err := sql.Open("pgx", config.uri())
	if err != nil {
		return nil, err
	}

	database.SetMaxOpenConns(maxOpenConns)

	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	if err := database.PingContext(ctx); err != nil {
		_ = database.Close()

		return nil, err
	}

	return database, nil
}

func (c Config) uri() string {
	uri := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(strings.TrimSpace(*c.user), *c.password),
		Host:   net.JoinHostPort(strings.TrimSpace(*c.host), strconv.Itoa(*c.port)),
		Path:   "/" + strings.TrimSpace(*c.name),
		RawQuery: url.Values{
			"sslmode":          {*c.sslMode},
			"application_name": {"memoriesbox"},
		}.Encode(),
	}

	return uri.String()
}

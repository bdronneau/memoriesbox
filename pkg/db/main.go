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

func GetConfig(fs *flag.FlagSet) Config {
	return Config{
		host:     fs.String("db-host", "localhost", "DB Hostname"),
		user:     fs.String("db-user", "memoriesbox", "DB User"),
		name:     fs.String("db-name", "memoriesbox", "DB Name"),
		sslMode:  fs.String("db-ssl", "prefer", "DB SSLMode"),
		password: fs.String("db-password", "memoriesbox", "DB Password"),
		port:     fs.Int("db-port", 5432, "DB Port"),
	}
}

// New opens the connection pool and checks that the database answers.
func New(ctx context.Context, config Config) (*sql.DB, error) {
	if strings.TrimSpace(*config.host) == "" {
		return nil, ErrNoHost
	}

	db, err := sql.Open("pgx", config.uri())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(maxOpenConns)

	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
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

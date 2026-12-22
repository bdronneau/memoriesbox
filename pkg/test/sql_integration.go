package test

import (
	"cmp"
	"database/sql"
	"net"
	"net/url"
	"os"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

// NewDatabase recreates the database name, applies the migrations and returns a connection pool closed with the test.
func NewDatabase(t *testing.T, name string) *sql.DB {
	t.Helper()

	admin := open(t, "postgres")
	_, err := admin.ExecContext(t.Context(), `DROP DATABASE IF EXISTS "`+name+`" WITH (FORCE)`)
	require.NoError(t, err)
	_, err = admin.ExecContext(t.Context(), `CREATE DATABASE "`+name+`"`)
	require.NoError(t, err)

	migrator, err := migrate.New("file://../../db/migrations", uri("pgx5", name))
	require.NoError(t, err)
	require.NoError(t, migrator.Up())
	sourceErr, databaseErr := migrator.Close()
	require.NoError(t, sourceErr)
	require.NoError(t, databaseErr)

	return open(t, name)
}

func open(t *testing.T, name string) *sql.DB {
	t.Helper()

	db, err := sql.Open("pgx", uri("postgres", name))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return db
}

func uri(scheme, name string) string {
	host := cmp.Or(os.Getenv("MEMORIESBOX_TEST_DB_HOST"), "127.0.0.1")
	port := cmp.Or(os.Getenv("MEMORIESBOX_TEST_DB_PORT"), "5432")
	user := cmp.Or(os.Getenv("MEMORIESBOX_TEST_DB_USER"), "postgres")
	password := cmp.Or(os.Getenv("MEMORIESBOX_TEST_DB_PASS"), "pwd")

	uri := url.URL{
		Scheme:   scheme,
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + name,
		RawQuery: "sslmode=disable",
	}

	return uri.String()
}

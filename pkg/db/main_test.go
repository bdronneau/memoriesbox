package db

import (
	"flag"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURIKeepsSpecialCharacters(t *testing.T) {
	password := `p@ss/w:rd?#%&=+ é`

	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	config := GetConfig(fs)
	require.NoError(t, fs.Parse([]string{"-db-host", "pg.example", "-db-port", "5433", "-db-user", "me@home", "-db-name", "box", "-db-password", password}))

	parsed, err := pgx.ParseConfig(config.uri())
	require.NoError(t, err)

	assert.Equal(t, "pg.example", parsed.Host)
	assert.Equal(t, uint16(5433), parsed.Port)
	assert.Equal(t, "me@home", parsed.User)
	assert.Equal(t, "box", parsed.Database)
	assert.Equal(t, password, parsed.Password)
}

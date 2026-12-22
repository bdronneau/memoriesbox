package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bdronneau/memoriesbox/pkg/db/queries"
	"github.com/bdronneau/memoriesbox/pkg/repositories/models"
	"github.com/rs/xid"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source main.go -destination ../mocks/repositories.go -mock_names App=Repositories -package mocks

const queryTimeout = 5 * time.Second

// ErrNoMemory is returned when the box is empty.
var ErrNoMemory = errors.New("no memory stored")

// App of package
type App interface {
	AddMemory(ctx context.Context, quote string, author string, date time.Time) error
	CountMemories(ctx context.Context) (int64, error)
	GetRandomMemory(ctx context.Context) (models.Memory, error)
	PingDB(ctx context.Context) error
}

type app struct {
	db      *sql.DB
	queries *queries.Queries
}

func New(db *sql.DB) App {
	return &app{db: db, queries: queries.New(db)}
}

func (a *app) PingDB(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return a.db.PingContext(ctx)
}

func (a *app) CountMemories(ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return a.queries.CountMemories(ctx)
}

func (a *app) GetRandomMemory(ctx context.Context) (models.Memory, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	memory, err := a.queries.GetRandomMemory(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Memory{}, ErrNoMemory
	}
	if err != nil {
		return models.Memory{}, err
	}

	return models.Memory{
		Author:  memory.Author,
		Content: memory.Content,
		// Dates are stored as midnight UTC: the local timezone could shift them by one day.
		Append: memory.Append.UTC().Format(time.DateOnly),
	}, nil
}

func (a *app) AddMemory(ctx context.Context, quote string, author string, date time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return a.queries.AddMemory(ctx, queries.AddMemoryParams{
		Xid:     xid.New().String(),
		Author:  author,
		Content: quote,
		Append:  date,
	})
}

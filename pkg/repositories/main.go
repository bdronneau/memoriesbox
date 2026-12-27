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

const queryTimeout = 5 * time.Second

var ErrNoMemory = errors.New("no memory stored")

type App struct {
	db      *sql.DB
	queries *queries.Queries
}

func New(database *sql.DB) *App {
	return &App{db: database, queries: queries.New(database)}
}

func (a *App) PingDB(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return a.db.PingContext(ctx)
}

func (a *App) CountMemories(ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return a.queries.CountMemories(ctx)
}

// GetRandomMemory avoids the memory whose ID is previous, unless it is the only one.
func (a *App) GetRandomMemory(ctx context.Context, previous string) (models.Memory, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	memory, err := a.queries.GetRandomMemory(ctx, previous)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Memory{}, ErrNoMemory
	}

	if err != nil {
		return models.Memory{}, err
	}

	return models.Memory{
		ID:      memory.Xid,
		Author:  memory.Author,
		Content: memory.Content,
		// Dates are stored as midnight UTC: the local timezone could shift them by one day.
		Append: memory.Append.UTC().Format(time.DateOnly),
	}, nil
}

func (a *App) AddMemory(ctx context.Context, quote, author string, date time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return a.queries.AddMemory(ctx, queries.AddMemoryParams{
		Xid:     xid.New().String(),
		Author:  author,
		Content: quote,
		Append:  date,
	})
}

package web

import (
	"context"
	"time"

	"github.com/bdronneau/memoriesbox/pkg/repositories/models"
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source repository.go -destination ../mocks/repositories.go -mock_names repository=Repositories -package mocks

type repository interface {
	AddMemory(ctx context.Context, quote, author string, date time.Time) error
	CountMemories(ctx context.Context) (int64, error)
	GetRandomMemory(ctx context.Context, previous string) (models.Memory, error)
	PingDB(ctx context.Context) error
}

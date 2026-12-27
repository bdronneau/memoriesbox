package repositories

import (
	"testing"
	"time"

	"github.com/bdronneau/memoriesbox/pkg/repositories/models"
	"github.com/bdronneau/memoriesbox/pkg/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//nolint:paralleltest // Changes time.Local, shared by the whole process.
func TestMemories(t *testing.T) {
	if testing.Short() {
		t.Skip("needs PostgreSQL")
	}

	// West of UTC, midnight UTC is still the previous day.
	local := time.Local
	time.Local = time.FixedZone("west", -5*60*60)

	t.Cleanup(func() { time.Local = local })

	ctx := t.Context()
	repoApp := New(test.NewDatabase(t, "memoriesbox_test"))

	require.NoError(t, repoApp.PingDB(ctx))

	count, err := repoApp.CountMemories(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)

	_, err = repoApp.GetRandomMemory(ctx, "")
	require.ErrorIs(t, err, ErrNoMemory)

	err = repoApp.AddMemory(ctx, "Doe is not my lastname", "John", time.Date(2022, 12, 12, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	count, err = repoApp.CountMemories(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	memory, err := repoApp.GetRandomMemory(ctx, "")
	require.NoError(t, err)
	assert.NotEmpty(t, memory.ID)
	assert.Equal(t, models.Memory{ID: memory.ID, Author: "John", Content: "Doe is not my lastname", Append: "2022-12-12"}, memory)

	alone, err := repoApp.GetRandomMemory(ctx, memory.ID)
	require.NoError(t, err)
	assert.Equal(t, memory, alone)

	for _, quote := range []string{"second", "third"} {
		require.NoError(t, repoApp.AddMemory(ctx, quote, "John", time.Date(2022, 12, 12, 0, 0, 0, 0, time.UTC)))
	}

	for range 50 {
		next, err := repoApp.GetRandomMemory(ctx, memory.ID)
		require.NoError(t, err)
		require.NotEqual(t, memory.ID, next.ID)

		memory = next
	}
}

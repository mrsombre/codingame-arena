package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrsombre/codingame-arena/internal/arena"
)

func TestEngineRegistersItselfUnderTheGameName(t *testing.T) {
	factory := arena.GetFactory("fall2026")
	require.NotNil(t, factory)
	assert.Equal(t, 701, factory.PuzzleID())
	assert.Equal(t, "tryangle-catch", factory.LeaderboardSlug())
	assert.Equal(t, DEFAULT_LEAGUE, factory.(arena.LeagueResolver).ResolveLeague(arena.GameOptions{}))
	assert.Equal(t, 2, factory.(arena.LeagueResolver).ResolveLeague(arena.GameOptions{League: 2}))
}

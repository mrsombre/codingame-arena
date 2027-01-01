// Package engine
package engine

import (
	"github.com/mrsombre/codingame-arena/games/fall2026"
	"github.com/mrsombre/codingame-arena/internal/arena"
	"github.com/mrsombre/codingame-arena/internal/util/javarand"
)

// MAX_FRAMES bounds the runner loop. One decision turn is followed by one
// frame for each batch of actions, so the frame count has no exact limit in
// the rules. Referee ends the match itself after MAX_TURNS decision turns.
const MAX_FRAMES = 20000

// DEFAULT_LEAGUE has the full rule set. Leagues 3 and 4 run the same rules.
const DEFAULT_LEAGUE = 4

type factory struct{}

func NewFactory() arena.GameFactory {
	return &factory{}
}

func (f *factory) Name() string { return "fall2026" }

func (f *factory) Rules() string { return fall2026.Rules }

func (f *factory) Trace() string { return fall2026.Trace }

func (f *factory) PuzzleID() int { return 701 }

func (f *factory) PuzzleTitle() string { return "TryAngle Catch" }

func (f *factory) LeaderboardSlug() string { return "tryangle-catch" }

func (f *factory) MaxTurns() int { return MAX_FRAMES }

// TurnModel: each Java gameTurn is one trace turn. Frames that apply queued
// actions, kill surrounded units or capture triangles have no player output.
func (f *factory) TurnModel() arena.TurnModel { return turnModel{} }

func (f *factory) NewGame(seed int64, options arena.GameOptions) (arena.Referee, []arena.Player) {
	players := [2]*Player{NewPlayer(0), NewPlayer(1)}
	// The upstream referee seeds java.util.Random directly and does not use
	// the SHA1PRNG generator of the SDK.
	board := NewBoard(players, javarand.New(seed))
	return NewReferee(board, f.ResolveLeague(options)), []arena.Player{players[0], players[1]}
}

// ResolveLeague returns the league from the options, or DEFAULT_LEAGUE when
// the option is not set.
func (f *factory) ResolveLeague(options arena.GameOptions) int {
	if options.League > 0 {
		return options.League
	}
	return DEFAULT_LEAGUE
}

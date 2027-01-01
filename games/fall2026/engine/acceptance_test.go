package engine

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrsombre/codingame-arena/internal/arena"
)

func repeat(line string, n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = line
	}
	return lines
}

func run(left, right []string, league int) arena.TraceMatch {
	trace, _ := arena.RunReplay(NewFactory(), 1, arena.GameOptions{League: league},
		arena.ReplayMoves{Left: left, Right: right}, [2]string{"a", "b"}, 0)
	return trace
}

// runOn plays frames on a fixed map. The next output comes from commands.
func runOn(params [3]string, rounds int, commands ...string) *Referee {
	m := loadMap(params)
	r := NewReferee(m.Board, 4)
	players := []arena.Player{m.Players[0], m.Players[1]}
	for !r.Ended() && r.Round <= rounds {
		r.ResetGameTurnData()
		if r.Phase == PhaseDecision {
			for i, p := range m.Players {
				p.SetOutputs([]string{commands[min(2*(r.Round-1)+i, len(commands)-1)]})
			}
		}
		r.ParsePlayerOutputs(players)
		r.PerformGameUpdate(0)
	}
	return r
}

func TestMatchEndsAfter200Decisions(t *testing.T) {
	trace := run(repeat("WAIT", 300), repeat("WAIT", 300), 4)
	assert.Equal(t, MAX_TURNS, trace.MainTurns)
	assert.Equal(t, arena.EndReasonScore, trace.EndReason)
	assert.Equal(t, [2]int{0, 0}, trace.Ranks)
}

func TestActionFramesDoNotCountAsTurns(t *testing.T) {
	r := runOn(map1, MAX_TURNS+1, "SPAWN 0 1 2;MOVE 2 0 1", "WAIT", "WAIT")
	assert.True(t, r.Ended())
	assert.Equal(t, MAX_TURNS, r.Round)
	assert.Greater(t, r.Frame, MAX_TURNS)
}

func TestTimeoutOnFirstTurn(t *testing.T) {
	trace := run(nil, []string{"WAIT"}, 4)
	assert.Equal(t, arena.EndReasonTimeoutStart, trace.EndReason)
	assert.Equal(t, [2]bool{true, false}, trace.Disqualified)
	assert.Equal(t, [2]arena.TraceScore{-1, 0}, trace.FinalScores)
	assert.Equal(t, [2]int{1, 0}, trace.Ranks)
}

func TestTimeoutOnLaterTurn(t *testing.T) {
	trace := run(repeat("WAIT", 9), repeat("WAIT", 3), 4)
	assert.Equal(t, arena.EndReasonTimeout, trace.EndReason)
	assert.Equal(t, [2]bool{false, true}, trace.Disqualified)
}

func TestUnknownCommandDisqualifies(t *testing.T) {
	trace := run([]string{"WAIT", "JUMP"}, repeat("WAIT", 9), 4)
	assert.Equal(t, arena.EndReasonInvalid, trace.EndReason)
	assert.Equal(t, [2]arena.TraceScore{-1, 0}, trace.FinalScores)
}

func TestRejectedCommandDoesNotEndTheMatch(t *testing.T) {
	trace := run(append([]string{"SPAWN 0 1 2;MOVE 0 99 1"}, repeat("WAIT", 199)...), repeat("WAIT", 200), 4)
	assert.Equal(t, arena.EndReasonScore, trace.EndReason)
	assert.Equal(t, TraceFailed, trace.Turns[0].Traces[0][0].Type)
}

func TestPlayerWithoutUnitsAndTrianglesIsEliminated(t *testing.T) {
	r := runOn([3]string{"100,100_200,100_300,100_400,100", "0,1_1,2_2,3", "2,0_0,0_0,0_0,0"}, 5, "WAIT")
	assert.Equal(t, 1, r.Round)
	assert.Equal(t, -1, r.Board.Players[1].GetScore())
	assert.False(t, r.Board.Players[1].IsDeactivated(), "elimination is not a disqualification")
	assert.Equal(t, arena.EndReasonEliminated, r.EndReason(0, nil, [2]int{-1, -1}, [2]int{}))
}

func TestOneUnitAndLowerScoreEndsTheMatch(t *testing.T) {
	m := loadMap([3]string{"100,100_200,100_300,100_400,100", "0,1_1,2_2,3", "2,0_0,0_0,0_0,1"})
	// Ten neutral triangles keep the domination rule out of the way.
	for range 10 {
		m.Triangles = append(m.Triangles, NewTriangle(m.Nodes[0], m.Nodes[1], m.Nodes[2]))
	}
	m.Players[0].IncreaseScore()
	r := NewReferee(m.Board, 4)
	r.ResetGameTurnData()
	assert.Equal(t, ReasonNoPoints, m.Players[1].EliminationReason)
	assert.True(t, r.ShouldSkipPlayerTurn(m.Players[1]))
	assert.False(t, r.ShouldSkipPlayerTurn(m.Players[0]))
	assert.Equal(t, arena.EndReasonScoreEarly, r.EndReason(0, nil, [2]int{-1, -1}, [2]int{}))
}

func TestOwnerOf80PercentOfTrianglesWins(t *testing.T) {
	r := runOn([3]string{"100,100_200,100_100,200_900,900_800,900", "0,1_0,2_1,2_3,4", "1,0_1,0_1,0_0,2_0,0"}, 5, "WAIT")
	assert.Equal(t, 1, r.Round)
	assert.Equal(t, ReasonDominated, r.Board.Players[1].EliminationReason)
	assert.Equal(t, arena.EndReasonEliminated, r.EndReason(0, nil, [2]int{-1, -1}, [2]int{}))
	assert.Equal(t, 0, r.RawScores()[1], "the raw score has no penalty")
}

func TestLinkableListStartsInLeague3(t *testing.T) {
	for league, hidden := range map[int]bool{1: true, 2: true, 3: false, 4: false} {
		referee, players := NewFactory().NewGame(1, arena.GameOptions{League: league})
		referee.ResetGameTurnData()
		lines := referee.FrameInfoFor(players[0])
		assert.Equal(t, hidden, lines[len(lines)-1] == "0", "league %d", league)
	}
}

// Fixtures: public matches from codingame.com/replay/<id>. In 956100758 one
// player prints blank lines, 958004571 has attacks and ends early.
func TestOnlineReplayParity(t *testing.T) {
	reasons := map[string]string{"956100758": arena.EndReasonScore, "958004571": arena.EndReasonScoreEarly}
	for id, reason := range reasons {
		t.Run(id, func(t *testing.T) {
			data, err := os.ReadFile("testdata/replay-" + id + ".json")
			require.NoError(t, err)
			var fixture struct {
				Seed                int64 `json:"seed,string"`
				League              int
				Nodes, Edges, Units string
				Scores              [2]int
				Ranks               [2]int
				Frames              []arena.CodinGameReplayFrame
			}
			require.NoError(t, json.Unmarshal(data, &fixture))
			replay := replayData{GameResult: arena.CodinGameReplayResult[arena.CodinGameReplayFrame]{Frames: fixture.Frames}}
			options := arena.GameOptions{League: fixture.League}
			model := arena.ResolveTurnModel(NewFactory())

			referee, _ := NewFactory().NewGame(fixture.Seed, options)
			nodes, edges, units := referee.(*Referee).Board.Params()
			assert.Equal(t, []string{fixture.Nodes, fixture.Edges, fixture.Units}, []string{nodes, edges, units})

			trace, scores := arena.RunReplay(NewFactory(), fixture.Seed, options, model.ReplayMovesFromFrames(replay), [2]string{"a", "b"}, 0)
			assert.Equal(t, fixture.Scores, scores)
			assert.Equal(t, fixture.Ranks, trace.Ranks)
			assert.Equal(t, model.MainTurnCount(replay), trace.MainTurns)
			assert.Len(t, trace.Turns, model.ExpectedTraceTurnCount(replay))
			assert.Equal(t, reason, trace.EndReason)
		})
	}
}

func TestTraceStateAndMetrics(t *testing.T) {
	r := runOn(map1, 1, "ATTACK 0 1 2 3", "WAIT", "WAIT")
	var state TraceTurnState
	require.NoError(t, json.Unmarshal(r.DecorateTraceTurn(0, nil), &state))
	assert.Equal(t, 2, state.Round)
	labels := make([]string, 0, 5)
	for _, metric := range r.Metrics() {
		labels = append(labels, metric.Label)
	}
	assert.Equal(t, "rounds units_blue units_red triangles_blue triangles_red", strings.Join(labels, " "))
}

func TestAnalyzerCountsEvents(t *testing.T) {
	m := loadMap(map1)
	m.trace(0, TraceCapture, CaptureData{})
	m.trace(0, TraceAttack, AttackData{Killed: 3})
	m.trace(1, TraceSurround, SurroundData{Killed: 2})
	m.trace(1, TraceFailed, FailedData{Code: 1})
	m.trace(1, TraceAddPath, PathData{})
	m.trace(1, TraceRemovePath, PathData{})
	m.trace(1, TraceSpawn, SpawnData{})
	stats, err := NewFactory().(arena.TraceMetricAnalyzer).AnalyzeTraceMetrics(
		arena.TraceMatch{Turns: []arena.TraceTurn{{Traces: m.Traces}}})
	require.NoError(t, err)
	assert.Equal(t, arena.TraceMetricStats{
		metricCaptures: {1, 0}, metricSpawns: {0, 1}, metricAttacks: {1, 0}, metricAttackKills: {3, 0},
		metricSurroundKills: {0, 2}, metricPathsAdded: {0, 1}, metricPathsRemoved: {0, 1}, metricFailedActions: {0, 1},
	}, stats)
}

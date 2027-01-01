package engine

import (
	"encoding/json"

	"github.com/mrsombre/codingame-arena/internal/arena"
)

// Trace event types. Each event is in the list of the player that caused it.
const (
	TraceMove       = "MOVE"
	TraceSpawn      = "SPAWN"
	TraceAttack     = "ATTACK"
	TraceAddPath    = "ADD_PATH"
	TraceRemovePath = "REMOVE_PATH"
	TraceSurround   = "SURROUND"
	TraceCapture    = "CAPTURE"
	TraceWait       = "WAIT"
	TraceMessage    = "MSG"
	TraceFailed     = "FAILED"
)

// MoveData: To is the house the units reached this turn. Target is the house
// from the command, which can be farther away.
type MoveData struct {
	From   int `json:"from"`
	To     int `json:"to"`
	Target int `json:"target"`
	Amount int `json:"amount"`
}

type SpawnData struct {
	House    int    `json:"house"`
	Triangle [3]int `json:"triangle"`
}

type AttackData struct {
	Triangle [3]int `json:"triangle"`
	Target   int    `json:"target"`
	Killed   int    `json:"killed"`
}

// PathData describes ADD_PATH and REMOVE_PATH.
type PathData struct {
	Triangle [3]int `json:"triangle"`
	From     int    `json:"from"`
	To       int    `json:"to"`
}

// SurroundData: Killed counts the opponent units that died on House.
type SurroundData struct {
	House  int `json:"house"`
	Killed int `json:"killed"`
}

type CaptureData struct {
	Triangle [3]int `json:"triangle"`
}

type MessageData struct {
	Text string `json:"text"`
}

// FailedData is a rejected command that does not end the match. Code is a
// constant from engine_task_input_error.go.
type FailedData struct {
	Code   int    `json:"code"`
	Reason string `json:"reason"`
}

// TraceTurnState is the board before the actions of the frame.
type TraceTurnState struct {
	Phase     Phase  `json:"phase"`
	Round     int    `json:"round"`
	Units     [2]int `json:"units"`
	Houses    [2]int `json:"houses"`
	Triangles [2]int `json:"triangles"`
}

func (b *Board) trace(playerID int, eventType string, data any) {
	event := arena.TurnTrace{Type: eventType}
	if data != nil {
		event = arena.MakeTurnTrace(eventType, data)
	}
	b.Traces[playerID] = append(b.Traces[playerID], event)
}

func (b *Board) ResetTraces() { b.Traces = [2][]arena.TurnTrace{} }

func (b *Board) TraceState(phase Phase, round int) json.RawMessage {
	state := TraceTurnState{Phase: phase, Round: round}
	for i, p := range b.Players {
		state.Units[i], state.Houses[i], state.Triangles[i] = p.Units, p.Nodes, p.Triangles
	}
	raw, err := json.Marshal(state)
	if err != nil {
		panic(err)
	}
	return raw
}

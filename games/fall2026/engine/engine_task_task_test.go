package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTaskErrors(t *testing.T) {
	cases := []struct {
		command  string
		league   int
		code     int
		critical bool
		message  string
	}{
		{"FLY 1 2", 4, UNKNOWN_COMMAND, true, "Unknown command: FLY 1 2"},
		{"MOVE 1 2", 4, UNKNOWN_COMMAND, true, "Unknown command: MOVE 1 2"},
		{"MOVE 0 1 99999999999", 4, UNKNOWN_COMMAND, true, "Unknown command: MOVE 0 1 99999999999"},
		{"ATTACK 0 1 2 3", 1, NOT_AVAILABLE, false, "Command not available in your league: ATTACK 0 1 2 3"},
		{"REMOVE_PATH 2 1 0 3", 2, NOT_AVAILABLE, false, "Command not available in your league: REMOVE_PATH 2 1 0 3"},
		{"MOVE 0 50 1", 4, INVALID_NODE, false, "Invalid node: 50"},
		{"SPAWN 0 1 3", 4, INVALID_TRIANGLE, false, "Invalid triangle: 0 1 3"},
		{"MOVE 3 2 1", 4, CANT_BE_APPLIED, false, "Task can't be applied: MOVE 3 2 1"},
		{"ADD_PATH 0 1 2 5", 4, CANT_ADD_PATH, false, "Can't connect houses 0 and 5"},
		{"MOVE 0 1 0", 4, POSITIVE_AMOUNT, false, "Amount of units to move must be positive"},
		{"ATTACK 0 1 2 5", 4, NOT_NEAR_TRIANGLE, false, "Can't attack house 5 from given triangle"},
		{"REMOVE_PATH 2 0 1 5", 4, NOT_NEAR_TRIANGLE, false, "House 5 isn't connected to given triangle"},
	}
	for _, tc := range cases {
		t.Run(tc.command, func(t *testing.T) {
			m := loadMap(map1)
			ParseTask(m.Players[0], m.Board, tc.command, tc.league)
			assert.Equal(t, []*InputError{NewInputError(tc.message, tc.code, tc.critical)}, m.Players[0].PopErrors())
		})
	}
}

func TestAddPathStartsInLeague3(t *testing.T) {
	m := loadMap(map2)
	assert.Nil(t, ParseTask(m.Players[0], m.Board, "ADD_PATH 4 2 0 5", 2))
	assert.Equal(t, NOT_AVAILABLE, m.Players[0].PopErrors()[0].ErrorCode)
	assert.NotNil(t, ParseTask(m.Players[0], m.Board, "ADD_PATH 4 2 0 5", 3))
	assert.Empty(t, m.Players[0].PopErrors())
}

func TestParseTaskAcceptsSpacesAndCase(t *testing.T) {
	m := loadMap(map1)
	for _, command := range []string{"  move 0  1 1 ", "Spawn 0 1 2", "TEXT 1 -2 hello there", "line 0 0 5 5", "RECT 1 1 2 2", "CIRCLE 1 1 9"} {
		assert.NotNil(t, ParseTask(m.Players[0], m.Board, command, 1), command)
	}
	for _, command := range []string{"", "  ", " wait "} {
		assert.Nil(t, ParseTask(m.Players[0], m.Board, command, 1), command)
	}
	assert.Empty(t, m.Players[0].PopErrors())
}

func TestMessageIsCutTo50Characters(t *testing.T) {
	m := loadMap(map1)
	m.tasks.ParseTasks(m.Players[0], m.Board, "msg 123456789012345678901234567890123456789012345678901234;WAIT", 1)
	assert.Equal(t, "12345678901234567890123456789012345678901234567890", m.Players[0].Message)
	assert.False(t, m.tasks.HasTasks())
}

func TestTasksRunInPriorityOrder(t *testing.T) {
	m := loadMap(map3)
	m.tasks.ParseTasks(m.Players[0], m.Board, "SPAWN 0 1 3;MOVE 2 0 1;ATTACK 0 2 3 5;LINE 1 1 2 2", 4)
	m.tasks.DropDebug()
	var order []string
	for m.tasks.HasTasks() {
		m.ResetTraces()
		m.ApplyActions(m.tasks)
		order = append(order, m.Traces[0][0].Type)
	}
	assert.Equal(t, []string{TraceAttack, TraceMove, TraceSpawn}, order)
}

func TestPopErrorsShortensLongGroups(t *testing.T) {
	p := NewPlayer(0)
	for range 4 {
		p.AddError(NewInputError("a", INVALID_NODE, false))
	}
	p.AddError(NewInputError("b", CANT_BE_APPLIED, false))
	errors := p.PopErrors()
	require.Len(t, errors, 4)
	assert.Equal(t, "2 more errors of that type", errors[2].Message)
	assert.Equal(t, "b", errors[3].Message)
	assert.Empty(t, p.PopErrors())
}

package engine

import (
	"slices"
	"strings"

	"github.com/mrsombre/codingame-arena/internal/arena"
)

// turnModel is PhaseTurnModel with support for blank answers. A bot can print
// an empty line to do nothing. The replay keeps it as "\n", while a frame with
// no player output has "". PhaseTurnModel drops both, so blank answers become
// WAIT here.
type turnModel struct{ arena.PhaseTurnModel }

type replayData = arena.CodinGameReplay[arena.CodinGameReplayFrame]

func (m turnModel) ExpectedTraceTurnCount(replay replayData) int {
	return m.PhaseTurnModel.ExpectedTraceTurnCount(fillBlankAnswers(replay))
}

func (m turnModel) MainTurnCount(replay replayData) int {
	return m.PhaseTurnModel.MainTurnCount(fillBlankAnswers(replay))
}

func (m turnModel) ReplayMovesFromFrames(replay replayData) arena.ReplayMoves {
	return m.PhaseTurnModel.ReplayMovesFromFrames(fillBlankAnswers(replay))
}

func fillBlankAnswers(replay replayData) replayData {
	frames := slices.Clone(replay.GameResult.Frames)
	for i := range frames {
		if frames[i].Stdout != "" && strings.TrimSpace(frames[i].Stdout) == "" {
			frames[i].Stdout = "WAIT"
		}
	}
	replay.GameResult.Frames = frames
	return replay
}

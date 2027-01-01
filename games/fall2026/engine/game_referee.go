// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Referee.java
package engine

import (
	"encoding/json"

	"github.com/mrsombre/codingame-arena/internal/arena"
)

// MAX_TURNS is the number of decision turns in a match.
const MAX_TURNS = 200

// Reasons for the removal of a player, as written to the game summary.
const (
	ReasonNoUnits   = "no units or triangles left"
	ReasonNoPoints  = "can't score any more points"
	ReasonDominated = "is dominated"
	ReasonTimeout   = "timeout"
)

// Phase tells what the current frame does. A Java gameTurn is one frame.
type Phase string

const (
	// PhaseDecision asks the players for commands and applies the first batch.
	PhaseDecision Phase = "DECISION"
	// PhaseActions applies the next batch of queued actions.
	PhaseActions Phase = "ACTIONS"
	// PhaseResolve kills surrounded units or captures triangles.
	PhaseResolve Phase = "RESOLVE"
)

// Referee splits the Java gameTurn into the arena lifecycle calls:
// ResetGameTurnData selects the phase, ParsePlayerOutputs reads commands and
// PerformGameUpdate applies one batch of actions.
type Referee struct {
	Board       *Board
	TaskManager *TaskManager
	League      int
	Phase       Phase
	Frame       int
	MaxFrames   int
	Round       int // decision turn number, from 1

	gameEnd bool
	ended   bool
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Referee.java:43-51

public void init() {
    Random random = new Random(gameManager.getSeed());
    Player.registerPlayer(gameManager.getPlayer(0));
    Player.registerPlayer(gameManager.getPlayer(1));

    board = new Board(gameManager.getGameParameters(), random, graphicEntityModule, tooltipModule, toggleModule, nodeModule, taskModule, debugModule);
    taskManager = new TaskManager();
    gameManager.setMaxTurns(200);
}
*/

func NewReferee(board *Board, league int) *Referee {
	return &Referee{
		Board:       board,
		TaskManager: NewTaskManager(),
		League:      league,
		MaxFrames:   MAX_TURNS,
	}
}

// Init does nothing: NewGame builds the board with the same players.
func (r *Referee) Init(_ []arena.Player) {}

func (r *Referee) GlobalInfoFor(_ arena.Player) []string { return r.Board.InitialInput() }

func (r *Referee) FrameInfoFor(player arena.Player) []string {
	return r.Board.Input(r.Board.Players[player.GetIndex()], r.League >= 3)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Referee.java:54-99

public void gameTurn(int turn) {
    if (!taskManager.hasTasks()) {
        if (board.finalizeTurn(gameManager)) {
            gameManager.setMaxTurns(gameManager.getMaxTurns() + 1);
            return;
        }
        for (Player player : gameManager.getActivePlayers()) {
            if (player.getUnits() == 0 && player.getTriangles() == 0) {
                killPlayer(player, "no units or triangles left");
                continue;
            }
            if (player.getUnits() == 1 && player.getTriangles() == 0 && player.getScore() < player.getOpponent().getScore()) {
                killPlayer(player, "can't score any more points");
                continue;
            }
            if (player.getOpponent().getTriangles() >= board.triangles.size() * 0.8) {
                killPlayer(player, "is dominated");
                continue;
            }
            player.sendInputLine(board.getInput(turn == 1, player, gameManager.getLeagueLevel() >= 3));
            player.execute();
        }

        for (Player player : gameManager.getActivePlayers()) {
            try {
                List<String> outputs = player.getOutputs();
                taskManager.parseTasks(player, board, outputs.get(0), gameManager.getLeagueLevel());
            } catch (TimeoutException e) {
                killPlayer(player, "timeout");
            }

            for (InputError error : player.popErrors()) {
                if (error.isCritical()) {
                    killPlayer(player, error.getMessage());
                } else {
                    gameManager.addToGameSummary(player.getNicknameToken() + ": " + error.getMessage());
                }
            }
        }
        board.applyDebug(taskManager);
    } else {
        gameManager.setMaxTurns(gameManager.getMaxTurns() + 1);
    }

    board.applyActions(taskManager, gameManager);
}
*/

// ResetGameTurnData starts the next frame. It runs the part of gameTurn that
// comes before the players are asked for commands.
func (r *Referee) ResetGameTurnData() {
	r.Board.ResetTraces()
	r.Frame++
	if r.TaskManager.HasTasks() {
		r.Phase = PhaseActions
		r.MaxFrames++
		return
	}
	if r.Board.FinalizeTurn() {
		r.Phase = PhaseResolve
		r.MaxFrames++
		return
	}
	r.Phase = PhaseDecision
	r.Round++
	r.removeLosingPlayers()
}

func (r *Referee) removeLosingPlayers() {
	for _, player := range r.Board.Players {
		opponent := r.Board.Opponent(player)
		switch {
		case player.Units == 0 && player.Triangles == 0:
			r.eliminate(player, ReasonNoUnits)
		case player.Units == 1 && player.Triangles == 0 && player.score < opponent.score:
			r.eliminate(player, ReasonNoPoints)
		case float64(opponent.Triangles) >= float64(len(r.Board.Triangles))*0.8:
			r.eliminate(player, ReasonDominated)
		}
	}
}

// ShouldSkipPlayerTurn: the opponent of an eliminated player still answers in
// the last frame, as on CodinGame.
func (r *Referee) ShouldSkipPlayerTurn(player arena.Player) bool {
	return r.Phase != PhaseDecision || !r.Board.Players[player.GetIndex()].IsActive()
}

func (r *Referee) ParsePlayerOutputs(_ []arena.Player) {
	if r.Phase != PhaseDecision {
		return
	}
	for _, player := range r.Board.Players {
		if player.EliminationReason != "" {
			continue
		}
		if player.IsDeactivated() { // the runner detected a timeout or a crash
			r.killPlayer(player, player.DeactivationReason())
			continue
		}
		outputs := player.GetOutputs()
		if len(outputs) == 0 {
			player.SetTimedOut(true)
			r.killPlayer(player, ReasonTimeout)
			continue
		}
		r.TaskManager.ParseTasks(player, r.Board, outputs[0], r.League)
		for _, e := range player.errors {
			if !e.Critical {
				r.Board.trace(player.index, TraceFailed, FailedData{Code: e.ErrorCode, Reason: e.Message})
			}
		}
		for _, e := range player.PopErrors() {
			if e.Critical {
				r.killPlayer(player, e.Message)
				break
			}
		}
	}
	r.TaskManager.DropDebug()
}

func (r *Referee) PerformGameUpdate(_ int) {
	if r.Phase != PhaseResolve {
		r.Board.ApplyActions(r.TaskManager)
	}
	if r.gameEnd || r.Frame >= r.MaxFrames {
		r.ended = true
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Referee.java:101-107

private void killPlayer(Player player, String message) {
    if (!player.isActive()) return;
    gameManager.addToGameSummary(player.getNicknameToken() + ": " + message);
    player.deactivate(String.format("$%d %s!", player.getIndex(), message));
    player.setScore(-1);
    gameManager.endGame();
}
*/

// killPlayer disqualifies a player for a timeout or an unknown command.
func (r *Referee) killPlayer(player *Player, message string) {
	player.Deactivate(message)
	player.SetScore(-1)
	r.gameEnd = true
}

// eliminate ends the match because of the game rules. The score is -1 as in
// killPlayer, but the player is not reported as disqualified.
func (r *Referee) eliminate(player *Player, message string) {
	player.EliminationReason = message
	player.SetScore(-1)
	r.gameEnd = true
}

func (r *Referee) Ended() bool { return r.ended }
func (r *Referee) EndGame()    { r.ended = true }

// OnEnd does nothing: the Java method only fills the end screen.
func (r *Referee) OnEnd() {}

func (r *Referee) ActivePlayers(players []arena.Player) int {
	active := 0
	for _, player := range players {
		if !player.IsDeactivated() {
			active++
		}
	}
	return active
}

// --- optional arena capabilities ---

// RawScores returns the points from triangles, without the -1 penalty.
func (r *Referee) RawScores() [2]int {
	return [2]int{r.Board.Players[0].Points, r.Board.Players[1].Points}
}

func (r *Referee) EndReason(_ int, _ []arena.Player, deactivationTurns, firstOutputTurns [2]int) string {
	for i, player := range r.Board.Players {
		switch {
		case !player.IsDeactivated():
		case !player.IsTimedOut():
			return arena.EndReasonInvalid
		case deactivationTurns[i] == firstOutputTurns[i]:
			return arena.EndReasonTimeoutStart
		default:
			return arena.EndReasonTimeout
		}
	}
	for _, player := range r.Board.Players {
		switch player.EliminationReason {
		case ReasonNoUnits, ReasonDominated:
			return arena.EndReasonEliminated
		case ReasonNoPoints:
			return arena.EndReasonScoreEarly
		}
	}
	if r.Frame >= r.MaxFrames {
		return arena.EndReasonScore
	}
	return arena.EndReasonTurnsOut
}

// Metrics reports the decision turn count and the final state of each side.
func (r *Referee) Metrics() []arena.Metric {
	blue, red := r.Board.Players[0], r.Board.Players[1]
	return []arena.Metric{
		{Label: "rounds", Value: float64(r.Round)},
		{Label: "units_blue", Value: float64(blue.Units)},
		{Label: "units_red", Value: float64(red.Units)},
		{Label: "triangles_blue", Value: float64(blue.Triangles)},
		{Label: "triangles_red", Value: float64(red.Triangles)},
	}
}

func (r *Referee) TurnTraces(_ int, _ []arena.Player) [2][]arena.TurnTrace { return r.Board.Traces }

func (r *Referee) DecorateTraceTurn(_ int, _ []arena.Player) json.RawMessage {
	return r.Board.TraceState(r.Phase, r.Round)
}

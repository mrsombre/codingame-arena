// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Player.java
package engine

import "strconv"

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Player.java:12-20

public class Player extends AbstractMultiplayerPlayer {

    private static int[] colors = {0xff4040, 0x4040ff}; // 0xFF1D5C, 0x22A1E4
    private String message = "";
    private int units;
    private int triangles;
    private int nodes;
    private PlayerView view;
    private ArrayList<InputError> errors = new ArrayList<>();
*/

// Player is the engine-side handle for one agent. It satisfies arena.Player.
type Player struct {
	index int
	score int

	// Points is the score from triangles. It keeps its value when the referee
	// replaces the score of an eliminated or disqualified player with -1.
	Points    int
	Units     int
	Triangles int
	Nodes     int
	Message   string

	// EliminationReason is set when the game rules remove the player. A player
	// that fails to answer correctly is deactivated instead.
	EliminationReason string

	errors []*InputError

	deactivated        bool
	deactivationReason string
	timedOut           bool
	inputLines         []string
	outputs            []string
	outputError        error
	executeFunc        func() error
}

func NewPlayer(index int) *Player { return &Player{index: index} }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Player.java:56-58

public void increaseScore() {
    setScore(getScore() + 1);
}
*/

func (p *Player) IncreaseScore() {
	p.Points++
	p.score++
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Player.java:64-67

public void setMessage(String message) {
    this.message = message;
    if (this.message.length() > 50) this.message = this.message.substring(0, 50);
}
*/

func (p *Player) SetMessage(message string) {
	if runes := []rune(message); len(runes) > 50 {
		message = string(runes[:50])
	}
	p.Message = message
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Player.java:101-115

public ArrayList<InputError> popErrors() {
    ArrayList<InputError> result = new ArrayList<>();
    while (errors.size() > 0) {
        InputError error = errors.get(0);
        ArrayList<InputError> errorsOfType = errors.stream().filter(e -> e.getErrorCode() == error.getErrorCode()).collect(Collectors.toCollection(ArrayList::new));
        errors.removeAll(errorsOfType);
        if (errorsOfType.size() <= 3) result.addAll(errorsOfType);
        else {
            result.add(errorsOfType.get(0));
            result.add(errorsOfType.get(1));
            result.add(new InputError((errorsOfType.size() - 2) + " more errors of that type", error.getErrorCode(), error.isCritical()));
        }
    }
    return result;
}
*/

// PopErrors returns and clears the pending errors, grouped by error code. Of
// each group with more than three errors, only the first two stay and a
// summary line replaces the others.
func (p *Player) PopErrors() []*InputError {
	var result []*InputError
	for len(p.errors) > 0 {
		first := p.errors[0]
		var group, rest []*InputError
		for _, e := range p.errors {
			if e.ErrorCode == first.ErrorCode {
				group = append(group, e)
			} else {
				rest = append(rest, e)
			}
		}
		p.errors = rest
		if len(group) > 3 {
			more := strconv.Itoa(len(group)-2) + " more errors of that type"
			group = []*InputError{group[0], group[1], NewInputError(more, first.ErrorCode, first.Critical)}
		}
		result = append(result, group...)
	}
	return result
}

func (p *Player) AddError(e *InputError) { p.errors = append(p.errors, e) }

// IsActive reports whether the player still takes part in the match.
func (p *Player) IsActive() bool { return !p.deactivated && p.EliminationReason == "" }

// --- arena.Player implementation ---

func (p *Player) GetIndex() int       { return p.index }
func (p *Player) GetScore() int       { return p.score }
func (p *Player) SetScore(score int)  { p.score = score }
func (p *Player) IsDeactivated() bool { return p.deactivated }
func (p *Player) Deactivate(reason string) {
	p.deactivated = true
	p.deactivationReason = reason
}
func (p *Player) DeactivationReason() string { return p.deactivationReason }
func (p *Player) IsTimedOut() bool           { return p.timedOut }
func (p *Player) SetTimedOut(timedOut bool)  { p.timedOut = timedOut }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/com/codingame/game/Player.java:48-50

public int getExpectedOutputLines() {
    return 1;
}
*/

func (p *Player) GetExpectedOutputLines() int { return 1 }

func (p *Player) SendInputLine(line string) { p.inputLines = append(p.inputLines, line) }
func (p *Player) ConsumeInputLines() []string {
	lines := append([]string(nil), p.inputLines...)
	p.inputLines = p.inputLines[:0]
	return lines
}
func (p *Player) GetOutputs() []string { return p.outputs }
func (p *Player) SetOutputs(outputs []string) {
	p.outputs = outputs
	p.outputError = nil
}
func (p *Player) GetOutputError() error          { return p.outputError }
func (p *Player) SetExecuteFunc(fn func() error) { p.executeFunc = fn }
func (p *Player) Execute() error {
	if p.executeFunc == nil {
		return nil
	}
	p.outputError = p.executeFunc()
	return p.outputError
}

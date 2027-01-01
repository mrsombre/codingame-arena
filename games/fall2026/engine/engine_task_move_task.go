// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/MoveTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/MoveTask.java:12-12

protected static final Pattern pattern = Pattern.compile("^\\s*(?<action>MOVE)\\s+(?<from>\\d+)\\s+(?<to>\\d+)\\s+(?<amount>-?\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var movePattern = commandPattern("MOVE", unsignedArg, unsignedArg, signedArg)

// MoveTask moves units one step toward a house.
type MoveTask struct {
	TaskBase
	NodeFrom *Node
	NodeTo   *Node
	Amount   int
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/MoveTask.java:18-26

public MoveTask(Player player, Board board, String command) {
    super(player, board);
    Matcher matcher = pattern.matcher(command);
    matcher.matches();
    nodeFrom = getNode(board, matcher.group("from"));
    nodeTo = getNode(board, matcher.group("to"));
    amount = Integer.parseInt(matcher.group("amount"));
    if (amount <= 0) addParsingError("Amount of units to move must be positive", InputError.POSITIVE_AMOUNT, false);
}
*/

func newMoveTask(base TaskBase, board *Board, args []int) Task {
	t := &MoveTask{TaskBase: base, Amount: args[2]}
	t.NodeFrom = t.node(board, args[0])
	t.NodeTo = t.node(board, args[1])
	if t.Amount <= 0 {
		t.AddParsingError("Amount of units to move must be positive", POSITIVE_AMOUNT, false)
	}
	return t
}

func (t *MoveTask) AllowMultiplePerFrame() bool { return true }
func (t *MoveTask) TaskPriority() int           { return 1 }
func (t *MoveTask) RequiredLeague() int         { return 1 }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/MoveTask.java:51-54

public boolean canApply(Board board, boolean strict) {
    if (!strict) return true;
    return !hasFailedParsing() && nodeFrom.canMoveTo(player.getIndex(), nodeTo);
}
*/

func (t *MoveTask) CanApply(_ *Board, strict bool) bool {
	if !strict {
		return true
	}
	return !t.FailedParsing && t.NodeFrom.CanMoveTo(t.Player.index, t.NodeTo)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/MoveTask.java:57-60

public void apply(Board board) {
    amount = nodeFrom.getMoveAmount(player.getIndex(), amount);
    nodeTo = nodeFrom.moveTo(player.getIndex(), nodeTo, amount);
}
*/

func (t *MoveTask) Apply(board *Board) {
	id := t.Player.index
	amount := t.NodeFrom.MoveAmount(id, t.Amount)
	if to := t.NodeFrom.MoveTo(id, t.NodeTo, amount); to != nil {
		board.trace(id, TraceMove, MoveData{From: t.NodeFrom.ID, To: to.ID, Target: t.NodeTo.ID, Amount: amount})
	}
}

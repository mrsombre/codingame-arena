// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/RemoveEdgeTask.java
package engine

import "strconv"

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/RemoveEdgeTask.java:12-12

protected static final Pattern pattern = Pattern.compile("^\\s*(?<action>REMOVE_PATH)\\s+(?<nodeFrom>\\d+)\\s+(?<node2>\\d+)\\s+(?<node3>\\d+)\\s+(?<nodeTo>\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var removeEdgePattern = commandPattern("REMOVE_PATH", unsignedArg, unsignedArg, unsignedArg, unsignedArg)

// RemoveEdgeTask uses a triangle to remove a path from one of its corners.
type RemoveEdgeTask struct {
	TaskBase
	From     *Node
	To       *Node
	Triangle *Triangle
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/RemoveEdgeTask.java:18-28

public RemoveEdgeTask(Player player, Board board, String command) {
    super(player, board);
    Matcher matcher = pattern.matcher(command);
    matcher.matches();
    this.from = getNode(board, matcher.group("nodeFrom"));
    Node node2 = getNode(board, matcher.group("node2"));
    Node node3 = getNode(board, matcher.group("node3"));
    this.to = getNode(board, matcher.group("nodeTo"));
    this.triangle = getTriangle(board, from, node2, node3);
    if (!hasFailedParsing() && !triangle.hasNeighbor(to)) addParsingError("House " + to.getId() + " isn't connected to given triangle", InputError.NOT_NEAR_TRIANGLE, false);
}
*/

func newRemoveEdgeTask(base TaskBase, board *Board, args []int) Task {
	t := &RemoveEdgeTask{TaskBase: base}
	t.From = t.node(board, args[0])
	node2 := t.node(board, args[1])
	node3 := t.node(board, args[2])
	t.To = t.node(board, args[3])
	t.Triangle = t.triangle(board, t.From, node2, node3)
	if !t.FailedParsing && !t.Triangle.HasNeighbor(t.To) {
		t.AddParsingError("House "+strconv.Itoa(t.To.ID)+" isn't connected to given triangle", NOT_NEAR_TRIANGLE, false)
	}
	return t
}

func (t *RemoveEdgeTask) AllowMultiplePerFrame() bool { return false }
func (t *RemoveEdgeTask) TaskPriority() int           { return 4 }
func (t *RemoveEdgeTask) RequiredLeague() int         { return 3 }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/RemoveEdgeTask.java:46-49

public boolean canApply(Board board, boolean strict) {
    if (!strict) return true;
    return !hasFailedParsing() && triangle.canUse(player, 1) && from.neighbors.contains(to) && !triangle.hasNode(to);
}
*/

// CanApply does not accept a path that is a side of the used triangle.
func (t *RemoveEdgeTask) CanApply(_ *Board, strict bool) bool {
	if !strict {
		return true
	}
	return !t.FailedParsing && t.Triangle.CanUse(t.Player.index, 1) &&
		t.From.HasNeighbor(t.To) && !t.Triangle.HasNode(t.To)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/RemoveEdgeTask.java:52-55

public void apply(Board board) {
    triangle.use(1);
    board.disconnect(from, to);
}
*/

func (t *RemoveEdgeTask) Apply(board *Board) {
	t.Triangle.Use(1)
	board.Disconnect(t.From, t.To)
	board.trace(t.Player.index, TraceRemovePath, PathData{Triangle: t.Triangle.IDs(), From: t.From.ID, To: t.To.ID})
}

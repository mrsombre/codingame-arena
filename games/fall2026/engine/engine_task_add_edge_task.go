// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AddEdgeTask.java
package engine

import "strconv"

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AddEdgeTask.java:12-12

protected static final Pattern pattern = Pattern.compile("^\\s*(?<action>ADD_PATH)\\s+(?<nodeFrom>\\d+)\\s+(?<node2>\\d+)\\s+(?<node3>\\d+)\\s+(?<nodeTo>\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var addEdgePattern = commandPattern("ADD_PATH", unsignedArg, unsignedArg, unsignedArg, unsignedArg)

// AddEdgeTask uses a triangle to add a path from one of its corners.
type AddEdgeTask struct {
	TaskBase
	From     *Node
	To       *Node
	Triangle *Triangle
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AddEdgeTask.java:18-28

public AddEdgeTask(Player player, Board board, String command) {
    super(player, board);
    Matcher matcher = pattern.matcher(command);
    matcher.matches();
    this.from = getNode(board, matcher.group("nodeFrom"));
    Node node2 = getNode(board, matcher.group("node2"));
    Node node3 = getNode(board, matcher.group("node3"));
    this.to = getNode(board, matcher.group("nodeTo"));
    this.triangle = getTriangle(board, from, node2, node3);
    if (!hasFailedParsing() && !board.canConnect(from, to)) addParsingError("Can't connect houses " + from.getId() + " and " + to.getId(), InputError.CANT_ADD_PATH, false);
}
*/

func newAddEdgeTask(base TaskBase, board *Board, args []int) Task {
	t := &AddEdgeTask{TaskBase: base}
	t.From = t.node(board, args[0])
	node2 := t.node(board, args[1])
	node3 := t.node(board, args[2])
	t.To = t.node(board, args[3])
	t.Triangle = t.triangle(board, t.From, node2, node3)
	if !t.FailedParsing && !board.CanConnect(t.From, t.To) {
		t.AddParsingError("Can't connect houses "+strconv.Itoa(t.From.ID)+" and "+strconv.Itoa(t.To.ID), CANT_ADD_PATH, false)
	}
	return t
}

func (t *AddEdgeTask) AllowMultiplePerFrame() bool { return false }
func (t *AddEdgeTask) TaskPriority() int           { return 3 }
func (t *AddEdgeTask) RequiredLeague() int         { return 3 }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AddEdgeTask.java:46-48

public int getTaskCost() {
    return from.dist2(to);
}
*/

func (t *AddEdgeTask) TaskCost() int { return t.From.Dist2(t.To) }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AddEdgeTask.java:51-56

public boolean canApply(Board board, boolean strict) {
    boolean valid = !hasFailedParsing() && triangle.canUse(player, 1) && !from.neighbors.contains(to);
    if (!strict) valid = true;
    valid &= board.canConnect(from, to);
    return valid;
}
*/

// CanApply rejects a task with an unknown house. Java throws a
// NullPointerException in this case, which stops the referee.
func (t *AddEdgeTask) CanApply(board *Board, strict bool) bool {
	if t.FailedParsing {
		return false
	}
	if strict && (!t.Triangle.CanUse(t.Player.index, 1) || t.From.HasNeighbor(t.To)) {
		return false
	}
	return board.CanConnect(t.From, t.To)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AddEdgeTask.java:59-62

public void apply(Board board) {
    triangle.use(1);
    board.connect(from, to);
}
*/

func (t *AddEdgeTask) Apply(board *Board) {
	t.Triangle.Use(1)
	board.Connect(t.From, t.To)
	board.trace(t.Player.index, TraceAddPath, PathData{Triangle: t.Triangle.IDs(), From: t.From.ID, To: t.To.ID})
}

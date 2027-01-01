// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AttackTask.java
package engine

import "strconv"

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AttackTask.java:12-12

protected static final Pattern pattern = Pattern.compile("^\\s*(?<action>ATTACK)\\s+(?<node1>\\d+)\\s+(?<node2>\\d+)\\s+(?<node3>\\d+)\\s+(?<target>\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var attackPattern = commandPattern("ATTACK", unsignedArg, unsignedArg, unsignedArg, unsignedArg)

// AttackTask uses a triangle to kill all opponent units on a house.
type AttackTask struct {
	TaskBase
	Target   *Node
	Triangle *Triangle
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AttackTask.java:18-28

public AttackTask(Player player, Board board, String command) {
    super(player, board);
    Matcher matcher = pattern.matcher(command);
    matcher.matches();
    Node node1 = getNode(board, matcher.group("node1"));
    Node node2 = getNode(board, matcher.group("node2"));
    Node node3 = getNode(board, matcher.group("node3"));
    this.target = getNode(board, matcher.group("target"));
    this.triangle = getTriangle(board, node1, node2, node3);
    if (!hasFailedParsing() && !triangle.hasNeighbor(target)) addParsingError("Can't attack house " + target.getId() + " from given triangle", InputError.NOT_NEAR_TRIANGLE, false);
}
*/

func newAttackTask(base TaskBase, board *Board, args []int) Task {
	t := &AttackTask{TaskBase: base}
	node1 := t.node(board, args[0])
	node2 := t.node(board, args[1])
	node3 := t.node(board, args[2])
	t.Target = t.node(board, args[3])
	t.Triangle = t.triangle(board, node1, node2, node3)
	if !t.FailedParsing && !t.Triangle.HasNeighbor(t.Target) {
		t.AddParsingError("Can't attack house "+strconv.Itoa(t.Target.ID)+" from given triangle", NOT_NEAR_TRIANGLE, false)
	}
	return t
}

func (t *AttackTask) AllowMultiplePerFrame() bool { return false }
func (t *AttackTask) TaskPriority() int           { return 0 }
func (t *AttackTask) RequiredLeague() int         { return 2 }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AttackTask.java:50-53

public boolean canApply(Board board, boolean strict) {
    if (!strict) return true;
    return !hasFailedParsing() && triangle.canUse(player, 1) && triangle.hasNeighbor(target);
}
*/

func (t *AttackTask) CanApply(_ *Board, strict bool) bool {
	if !strict {
		return true
	}
	return !t.FailedParsing && t.Triangle.CanUse(t.Player.index, 1) && t.Triangle.HasNeighbor(t.Target)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/AttackTask.java:56-62

public void apply(Board board) {
    triangle.use(1);
    amount = target.units[player.getOpponent().getIndex()];
    target.units[player.getOpponent().getIndex()] = 0;
    target.remainingUnits[player.getOpponent().getIndex()] = 0;
    target.updateView(player.getOpponent().getIndex(), true);
}
*/

func (t *AttackTask) Apply(board *Board) {
	id, opponent := t.Player.index, 1-t.Player.index
	t.Triangle.Use(1)
	killed := t.Target.Units[opponent]
	t.Target.Units[opponent] = 0
	t.Target.RemainingUnits[opponent] = 0
	board.trace(id, TraceAttack, AttackData{Triangle: t.Triangle.IDs(), Target: t.Target.ID, Killed: killed})
}

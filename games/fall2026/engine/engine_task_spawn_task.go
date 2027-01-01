// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/SpawnTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/SpawnTask.java:12-12

protected static final Pattern pattern = Pattern.compile("^\\s*(?<action>SPAWN)\\s+(?<spawn>\\d+)\\s+(?<node2>\\d+)\\s+(?<node3>\\d+)\\s*$", Pattern.CASE_INSENSITIVE);
*/

var spawnPattern = commandPattern("SPAWN", unsignedArg, unsignedArg, unsignedArg)

// SpawnTask uses a triangle to add a unit on one of its corners.
type SpawnTask struct {
	TaskBase
	NodeSpawn *Node
	Triangle  *Triangle
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/SpawnTask.java:17-25

public SpawnTask(Player player, Board board, String command) {
    super(player, board);
    Matcher matcher = pattern.matcher(command);
    matcher.matches();
    this.nodeSpawn = getNode(board, matcher.group("spawn"));
    Node node2 = getNode(board, matcher.group("node2"));
    Node node3 = getNode(board, matcher.group("node3"));
    this.triangle = getTriangle(board, nodeSpawn, node2, node3);
}
*/

func newSpawnTask(base TaskBase, board *Board, args []int) Task {
	t := &SpawnTask{TaskBase: base}
	t.NodeSpawn = t.node(board, args[0])
	node2 := t.node(board, args[1])
	node3 := t.node(board, args[2])
	t.Triangle = t.triangle(board, t.NodeSpawn, node2, node3)
	return t
}

func (t *SpawnTask) AllowMultiplePerFrame() bool { return true }
func (t *SpawnTask) TaskPriority() int           { return 2 }
func (t *SpawnTask) RequiredLeague() int         { return 1 }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/SpawnTask.java:43-45

public boolean canApply(Board board, boolean strict) {
    return !hasFailedParsing() && triangle.canUse(player, 0);
}
*/

func (t *SpawnTask) CanApply(_ *Board, _ bool) bool {
	return !t.FailedParsing && t.Triangle.CanUse(t.Player.index, 0)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/SpawnTask.java:48-52

public void apply(Board board) {
    triangle.use(0);
    nodeSpawn.units[player.getIndex()]++;
    nodeSpawn.updateView(player.getIndex(), false);
}
*/

func (t *SpawnTask) Apply(board *Board) {
	id := t.Player.index
	t.Triangle.Use(0)
	t.NodeSpawn.Units[id]++
	board.trace(id, TraceSpawn, SpawnData{House: t.NodeSpawn.ID, Triangle: t.Triangle.IDs()})
}

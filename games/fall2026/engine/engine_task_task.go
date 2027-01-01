// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/Task.java
package engine

import (
	"regexp"
	"strconv"
	"strings"
)

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/Task.java:96-108

public abstract boolean allowMultiplePerFrame();

public abstract int getTaskPriority();

public abstract int getRequiredLeague();

public int getTaskCost() {
    return 0;
}

public abstract boolean canApply(Board board, boolean strict);

public abstract void apply(Board board);
*/

// Task is one parsed command.
type Task interface {
	GetPlayer() *Player
	AllowMultiplePerFrame() bool
	TaskPriority() int
	RequiredLeague() int
	TaskCost() int
	// CanApply with strict checks the full rules. Without strict it only
	// checks what can change while the same batch is applied.
	CanApply(board *Board, strict bool) bool
	Apply(board *Board)
	AddParsingError(message string, errorCode int, critical bool)
}

// TaskBase holds the fields that all tasks share.
type TaskBase struct {
	Player        *Player
	FailedParsing bool
}

func (t *TaskBase) GetPlayer() *Player { return t.Player }
func (t *TaskBase) TaskCost() int      { return 0 }

// taskTypes lists the command patterns with their constructors. A constructor
// gets the numeric arguments of the command. No command matches two patterns.
var taskTypes = []struct {
	pattern *regexp.Regexp
	create  func(base TaskBase, board *Board, args []int) Task
}{
	{movePattern, newMoveTask},
	{spawnPattern, newSpawnTask},
	{attackPattern, newAttackTask},
	{addEdgePattern, newAddEdgeTask},
	{removeEdgePattern, newRemoveEdgeTask},
	{linePattern, newDebugTask},
	{rectPattern, newDebugTask},
	{circlePattern, newDebugTask},
	{textPattern, newDebugTask},
}

// commandPattern builds the pattern of a command from its argument patterns.
func commandPattern(name string, args ...string) *regexp.Regexp {
	const space = `[\s\v]`
	return regexp.MustCompile(`(?i)^` + space + `*` + name + space + `+` +
		strings.Join(args, space+`+`) + space + `*$`)
}

const (
	unsignedArg = `(\d+)`
	signedArg   = `(-?\d+)`
)

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/Task.java:28-66

public static Task parseTask(Player player, Board board, String command, int league) {
    if (command.trim().equals("")) return null;
    if (command.trim().toUpperCase().equals("WAIT")) return null;
    Task task = null;
    try {
        if (MoveTask.pattern.matcher(command).matches())
            task = new MoveTask(player, board, command);
        if (SpawnTask.pattern.matcher(command).matches())
            task = new SpawnTask(player, board, command);
        if (AttackTask.pattern.matcher(command).matches())
            task = new AttackTask(player, board, command);
        if (AddEdgeTask.pattern.matcher(command).matches())
            task = new AddEdgeTask(player, board, command);
        if (RemoveEdgeTask.pattern.matcher(command).matches())
            task = new RemoveEdgeTask(player, board, command);
        if (LineTask.pattern.matcher(command).matches())
            task = new LineTask(player, board, command);
        if (RectTask.pattern.matcher(command).matches())
            task = new RectTask(player, board, command);
        if (CircleTask.pattern.matcher(command).matches())
            task = new CircleTask(player, board, command);
        if (TextTask.pattern.matcher(command).matches())
            task = new TextTask(player, board, command);
    } catch (Exception ex) {
        player.addError(new InputError("Unknown command: " + command, InputError.UNKNOWN_COMMAND, true));
        return null;
    }
    if (task == null) {
        player.addError(new InputError("Unknown command: " + command, InputError.UNKNOWN_COMMAND, true));
        return null;
    }
    if (task.getRequiredLeague() > league) {
        task.addParsingError("Command not available in your league: " + command, InputError.NOT_AVAILABLE, false);
        return null;
    }
    if (!task.canApply(board, true))
        task.addParsingError("Task can't be applied: " + command, InputError.CANT_BE_APPLIED, false);
    return task;
}
*/

// ParseTask returns nil for an empty command, for WAIT and for a command that
// is unknown or not available in the league. Errors go to the player.
func ParseTask(player *Player, board *Board, command string, league int) Task {
	trimmed := strings.TrimFunc(command, func(r rune) bool { return r <= ' ' })
	if trimmed == "" {
		return nil
	}
	if strings.EqualFold(trimmed, "WAIT") {
		board.trace(player.index, TraceWait, nil)
		return nil
	}
	task := matchTask(player, board, command)
	if task == nil {
		player.AddError(NewInputError("Unknown command: "+command, UNKNOWN_COMMAND, true))
		return nil
	}
	if task.RequiredLeague() > league {
		task.AddParsingError("Command not available in your league: "+command, NOT_AVAILABLE, false)
		return nil
	}
	if !task.CanApply(board, true) {
		task.AddParsingError("Task can't be applied: "+command, CANT_BE_APPLIED, false)
	}
	return task
}

// matchTask returns nil for an unknown command and for a number that does not
// fit a Java int, which makes Integer.parseInt fail.
func matchTask(player *Player, board *Board, command string) Task {
	for _, taskType := range taskTypes {
		match := taskType.pattern.FindStringSubmatch(command)
		if match == nil {
			continue
		}
		args := make([]int, len(match)-1)
		for i, text := range match[1:] {
			value, err := strconv.ParseInt(text, 10, 32)
			if err != nil {
				return nil
			}
			args[i] = int(value)
		}
		return taskType.create(TaskBase{Player: player}, board, args)
	}
	return nil
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/Task.java:72-76

protected void addParsingError(String message, int errorCode, boolean critical) {
    if (failedParsing) return;
    failedParsing = true;
    player.addError(new InputError(message, errorCode, critical));
}
*/

// AddParsingError reports only the first error of a task. A task with an error
// is never applied.
func (t *TaskBase) AddParsingError(message string, errorCode int, critical bool) {
	if t.FailedParsing {
		return
	}
	t.FailedParsing = true
	t.Player.AddError(NewInputError(message, errorCode, critical))
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/Task.java:78-85

protected Node getNode(Board board, String node) {
    int nodeId = Integer.parseInt(node);
    if (nodeId < 0 || nodeId >= board.nodes.size()) {
        addParsingError("Invalid node: " + node, InputError.INVALID_NODE, false);
        return null;
    }
    return board.nodes.get(nodeId);
}
*/

func (t *TaskBase) node(board *Board, id int) *Node {
	if id < 0 || id >= len(board.Nodes) {
		t.AddParsingError("Invalid node: "+strconv.Itoa(id), INVALID_NODE, false)
		return nil
	}
	return board.Nodes[id]
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/Task.java:87-94

protected Triangle getTriangle(Board board, Node node1, Node node2, Node node3) {
    if (node1 == null || node2 == null || node3 == null) return null; // made player crash on null-node already
    for (Triangle t : board.triangles) {
        if (t.hasNode(node1) && t.hasNode(node2) && t.hasNode(node3)) return t;
    }
    addParsingError("Invalid triangle: " + node1.getId() + " " + node2.getId() + " " + node3.getId(), InputError.INVALID_TRIANGLE, false);
    return null;
}
*/

// triangle returns the first triangle that contains all given houses. The
// houses can repeat: "5 5 5" selects the first triangle with house 5.
func (t *TaskBase) triangle(board *Board, node1, node2, node3 *Node) *Triangle {
	if node1 == nil || node2 == nil || node3 == nil {
		return nil
	}
	for _, triangle := range board.Triangles {
		if triangle.HasNode(node1) && triangle.HasNode(node2) && triangle.HasNode(node3) {
			return triangle
		}
	}
	t.AddParsingError("Invalid triangle: "+joinInts(node1.ID, node2.ID, node3.ID), INVALID_TRIANGLE, false)
	return nil
}

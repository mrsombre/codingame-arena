// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/TaskManager.java
package engine

import (
	"slices"
	"sort"
	"strings"
)

// TaskManager queues the commands of both players and returns them in batches
// of the same priority.
type TaskManager struct {
	Tasks []Task
	Board *Board
}

func NewTaskManager() *TaskManager { return &TaskManager{} }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/TaskManager.java:13-24

public void parseTasks(Player player, Board board, String command, int league) {
    player.setMessage("");
    this.board = board;
    for (String comm : command.split(";")) {
        if (comm.toUpperCase().startsWith("MSG ")) {
            player.setMessage(comm.substring(4).trim());
            continue;
        }
        Task task = Task.parseTask(player, board, comm, league);
        if (task != null) tasks.add(task);
    }
}
*/

func (m *TaskManager) ParseTasks(player *Player, board *Board, command string, league int) {
	player.SetMessage("")
	m.Board = board
	for _, comm := range strings.Split(command, ";") {
		if len(comm) >= 4 && strings.EqualFold(comm[:4], "MSG ") {
			player.SetMessage(strings.TrimSpace(comm[4:]))
			board.trace(player.index, TraceMessage, MessageData{Text: player.Message})
			continue
		}
		if task := ParseTask(player, board, comm, league); task != nil {
			m.Tasks = append(m.Tasks, task)
		}
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:276-287

public void  applyDebug(TaskManager taskManager) {
    if (view == null) return;
    if (taskManager.hasDebug()) {
        ArrayList<ArrayList<Task>> tasks = taskManager.popTasks();
        for (int player = 0; player < 2; player++) {
            for (Task task : tasks.get(player))
                task.visualize(view);
        }
    } else {
        view.clearDebug();
    }
}
*/

// DropDebug removes the drawing commands, which only the viewer uses.
func (m *TaskManager) DropDebug() {
	if tasks := m.peekTasks(); len(tasks) > 0 && tasks[0].TaskPriority() == -1 {
		m.PopTasks()
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/TaskManager.java:30-32

public boolean hasTasks() {
    return peekTasks().size() > 0;
}
*/

func (m *TaskManager) HasTasks() bool { return len(m.peekTasks()) > 0 }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/TaskManager.java:34-42

public ArrayList<ArrayList<Task>> popTasks() {
    ArrayList<Task> pop = peekTasks();
    for (Task task : pop) tasks.remove(task);
    ArrayList<ArrayList<Task>> result = new ArrayList<>();
    result.add(new ArrayList<>());
    result.add(new ArrayList<>());
    for (Task task : pop) result.get(task.player.getIndex()).add(task);
    return result;
}
*/

// PopTasks removes the next batch from the queue and returns it by player.
func (m *TaskManager) PopTasks() [2][]Task {
	var result [2][]Task
	pop := m.peekTasks()
	m.Tasks = slices.DeleteFunc(m.Tasks, func(t Task) bool { return slices.Contains(pop, t) })
	for _, task := range pop {
		id := task.GetPlayer().index
		result[id] = append(result[id], task)
	}
	return result
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/TaskManager.java:44-58

private ArrayList<Task> peekTasks() {
    for (int i = tasks.size() - 1; i >= 0; i--) {
        if (!tasks.get(i).canApply(board, true)) tasks.remove(i);
    }

    ArrayList<Task> result = new ArrayList<>();
    for (Task task : tasks) {
        if (result.size() > 0 && result.get(0).getTaskPriority() > task.getTaskPriority()) result.clear();
        if ((result.size() == 0 || task.getTaskPriority() == result.get(0).getTaskPriority()))
            result.add(task);
    }
    result.sort(Comparator.comparingInt(Task::getTaskCost));

    return result;
}
*/

// peekTasks drops the commands that became invalid and returns the commands
// with the lowest priority value.
func (m *TaskManager) peekTasks() []Task {
	m.Tasks = slices.DeleteFunc(m.Tasks, func(t Task) bool { return !t.CanApply(m.Board, true) })
	var result []Task
	for _, task := range m.Tasks {
		if len(result) > 0 && result[0].TaskPriority() > task.TaskPriority() {
			result = nil
		}
		if len(result) == 0 || task.TaskPriority() == result[0].TaskPriority() {
			result = append(result, task)
		}
	}
	sortByCost(result)
	return result
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/TaskManager.java:60-62

public void returnTasks(ArrayList<ArrayList<Task>> tasks) {
    for (ArrayList<Task> playerTasks : tasks) this.tasks.addAll(playerTasks);
}
*/

func (m *TaskManager) ReturnTasks(tasks [2][]Task) {
	m.Tasks = append(append(m.Tasks, tasks[0]...), tasks[1]...)
}

func sortByCost(tasks []Task) {
	sort.SliceStable(tasks, func(i, j int) bool { return tasks[i].TaskCost() < tasks[j].TaskCost() })
}

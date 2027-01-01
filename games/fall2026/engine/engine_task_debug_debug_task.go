// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/DebugTask.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/DebugTask.java:20-22

public boolean allowMultiplePerFrame() {
    return true;
}
*/
/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/task/debug/DebugTask.java:25-27

public int getTaskPriority() {
    return -1;
}
*/

// DebugTask is a drawing command: LINE, RECT, CIRCLE or TEXT. The engine only
// checks its syntax and removes it before the first batch of actions.
type DebugTask struct {
	TaskBase
}

func newDebugTask(base TaskBase, _ *Board, _ []int) Task { return &DebugTask{TaskBase: base} }

func (t *DebugTask) AllowMultiplePerFrame() bool    { return true }
func (t *DebugTask) TaskPriority() int              { return -1 }
func (t *DebugTask) RequiredLeague() int            { return 1 }
func (t *DebugTask) CanApply(_ *Board, _ bool) bool { return true }
func (t *DebugTask) Apply(_ *Board)                 {}

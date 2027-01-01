package engine

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrsombre/codingame-arena/internal/util/javarand"
)

// Maps from the upstream tests (src/test/java/engine/BoardTest.java).
var (
	map1 = [3]string{"500,500_500,700_700,600_900,600_1100,500_1100,700", "0,1_0,2_1,2_2,3_3,4_3,5_4,5", "1,0_1,0_2,0_0,2_0,1_0,1"}
	map2 = [3]string{"700,400_700,650_950,400_950,650_950,500_700,550", "0,5_0,2_1,3_2,4_4,3_0,4_3,5_1,5", "1,0_0,1_1,0_0,1_1,0_0,1"}
	map3 = [3]string{"500,500_600,400_600,600_700,500_800,300_800,500", "0,1_0,2_0,3_1,3_2,3_3,4_3,5_4,5", "2,0_2,0_2,0_2,0_0,3_0,3"}
)

type match struct {
	*Board
	tasks *TaskManager
}

func newMatch(nodes, edges, units string) match {
	players := [2]*Player{NewPlayer(0), NewPlayer(1)}
	return match{NewBoardFromParams(players, nodes, edges, units), NewTaskManager()}
}

func loadMap(params [3]string) match { return newMatch(params[0], params[1], params[2]) }

func (m match) play(commands0, commands1 string) {
	m.tasks.ParseTasks(m.Players[0], m.Board, commands0, 5)
	m.tasks.ParseTasks(m.Players[1], m.Board, commands1, 5)
	for m.tasks.HasTasks() {
		m.ApplyActions(m.tasks)
	}
	for m.FinalizeTurn() {
	}
}

func (m match) units(player int) []int {
	var units []int
	for _, n := range m.Nodes {
		units = append(units, n.Units[player])
	}
	return units
}

func (m match) connected(a, b int) bool { return m.Nodes[a].HasNeighbor(m.Nodes[b]) }

func assertUsed(t *testing.T, triangle *Triangle, player int) {
	t.Helper()
	assert.Equal(t, NoOwner, triangle.Owner)
	assert.False(t, triangle.CanCapture[player], "no capture while units stay on the corners")
}

func assertCanRecapture(t *testing.T, triangle *Triangle, player int) {
	t.Helper()
	assert.Equal(t, NoOwner, triangle.Owner)
	assert.True(t, triangle.CanCapture[player], "capture is possible again on empty corners")
}

func TestTriangleHasNoHouseInside(t *testing.T) {
	m := newMatch("200,200_400,400_0,400_200,300", "0,1_0,2_0,3_1,2_1,3_2,3", "0,0_0,0_0,0_0,0")
	assert.Len(t, m.Triangles, 3)
}

func TestMoveFollowsShortestPath(t *testing.T) {
	m := loadMap(map1)
	m.play("MOVE 0 4 1;MOVE 1 4 1;MOVE 2 4 1", "")
	assert.Equal(t, 3, m.Nodes[2].Units[0])
	assert.Equal(t, 1, m.Nodes[3].Units[0])
	assert.Equal(t, 0, m.Triangles[0].Owner)
}

func TestMoveWithoutPathKeepsUnits(t *testing.T) {
	m := newMatch("100,100_200,100_900,900", "0,1", "2,0_0,0_0,0")
	m.play("MOVE 0 2 1", "")
	assert.Equal(t, []int{2, 0, 0}, m.units(0))
}

func TestMovesAreSequentialAndUseOnlyRestedUnits(t *testing.T) {
	m := loadMap(map3)
	m.play("MOVE 3 4 1;MOVE 1 3 2;MOVE 3 5 2", "")
	assert.Equal(t, []int{2, 0, 2, 2, 1, 1}, m.units(0))
}

func TestSpawn(t *testing.T) {
	m := loadMap(map1)
	m.play("SPAWN 2 1 0", "")
	assert.Equal(t, 3, m.Nodes[2].Units[0])
	assertUsed(t, m.Triangles[0], 0)
}

func TestSpawnNeedsOwnTriangle(t *testing.T) {
	m := loadMap(map1)
	m.play("", "SPAWN 2 1 0")
	assert.Equal(t, [2]int{2, 0}, m.Nodes[2].Units)
	assert.Equal(t, 0, m.Triangles[0].Owner)
}

func TestAttackKillsOnlyOpponentUnits(t *testing.T) {
	m := loadMap(map1)
	m.Nodes[3].Units[0] = 1
	m.play("ATTACK 2 1 0 3", "")
	assert.Equal(t, 1, m.Nodes[2].Units[0], "the attack costs one unit on each corner")
	assert.Equal(t, [2]int{1, 0}, m.Nodes[3].Units)
	assertUsed(t, m.Triangles[0], 0)
}

func TestAttackOutOfRange(t *testing.T) {
	m := loadMap(map1)
	m.play("ATTACK 2 1 0 4", "")
	assert.Equal(t, 0, m.Triangles[0].Owner)
}

func TestAttacksOfBothPlayersAreSimultaneous(t *testing.T) {
	m := loadMap(map1)
	m.play("ATTACK 2 1 0 3", "ATTACK 3 4 5 2")
	assert.Equal(t, 0, m.Nodes[3].Units[1])
	assert.Equal(t, 0, m.Nodes[2].Units[0])
	assertCanRecapture(t, m.Triangles[0], 0)
	assertCanRecapture(t, m.Triangles[1], 1)
}

func TestTriangleIsUsedOnce(t *testing.T) {
	m := loadMap(map2)
	m.play("ATTACK 0 2 4 3;ATTACK 0 2 4 5", "")
	assertCanRecapture(t, m.Triangles[0], 0)
	assert.Equal(t, 0, m.Nodes[3].Units[1])
	assert.Equal(t, 1, m.Nodes[5].Units[1])
}

func TestAttacksOfOnePlayerAreSequential(t *testing.T) {
	m := loadMap(map3)
	m.play("ATTACK 0 1 3 4;ATTACK 0 2 3 5", "")
	assert.Equal(t, 0, m.Nodes[0].Units[0])
	assert.Equal(t, 1, m.Nodes[1].Units[0])
	assert.Equal(t, 0, m.Nodes[4].Units[1])
	assert.Equal(t, 0, m.Nodes[5].Units[1])
	assertUsed(t, m.Triangles[0], 0)
	assertUsed(t, m.Triangles[1], 0)
}

func TestFirstAttackCanCancelTheSecond(t *testing.T) {
	m := loadMap(map3)
	m.Nodes[4].Units[1] = 6
	m.play("", "MOVE 4 3 3")
	require.Equal(t, 1, m.Triangles[2].Owner)
	m.play("ATTACK 0 1 3 4;ATTACK 0 2 3 5", "ATTACK 3 4 5 3")
	assert.Equal(t, []int{1, 1, 2, 0, 0, 0}, m.units(0))
	assert.Equal(t, 0, m.Nodes[4].Units[1])
	assert.Equal(t, 2, m.Nodes[5].Units[1])
	assertUsed(t, m.Triangles[0], 0)
	assert.Equal(t, 0, m.Triangles[1].Owner)
}

func TestInvalidAttackDoesNotUseTheSlot(t *testing.T) {
	m := loadMap(map3)
	m.Nodes[3].Units[1] = 3
	m.play("", "")
	m.play("ATTACK 0 1 3 4;ATTACK 0 2 3 5", "ATTACK 3 4 0 3;ATTACK 3 4 5 3")
	assert.Equal(t, 0, m.Nodes[3].Units[0])
	assert.Equal(t, 2, m.Nodes[5].Units[1])
	assertUsed(t, m.Triangles[0], 0)
	assert.Equal(t, 0, m.Triangles[1].Owner)
}

func TestAddPath(t *testing.T) {
	m := loadMap(map2)
	m.play("ADD_PATH 4 2 0 5", "")
	assert.True(t, m.connected(4, 5))
	assertCanRecapture(t, m.Triangles[0], 0)
	assert.Len(t, m.Triangles, 4)
}

func TestShorterPathWinsConflict(t *testing.T) {
	m := loadMap(map2)
	m.play("ADD_PATH 4 2 0 5", "ADD_PATH 3 1 5 0")
	assert.True(t, m.connected(4, 5))
	assert.False(t, m.connected(0, 3))
	assert.Equal(t, 1, m.Triangles[2].Owner)
	assert.Len(t, m.Triangles, 4)

	m = loadMap(map2)
	m.play("ADD_PATH 0 2 4 3", "ADD_PATH 5 1 3 4")
	assert.True(t, m.connected(4, 5))
	assert.False(t, m.connected(0, 3))
	assert.Equal(t, 0, m.Triangles[0].Owner)
}

func TestAddPathWithUnknownHouseIsRejected(t *testing.T) {
	m := loadMap(map2)
	m.play("ADD_PATH 99 2 0 5;ADD_PATH 4 2 0 99", "")
	errors := m.Players[0].PopErrors()
	require.Len(t, errors, 2)
	assert.Equal(t, INVALID_NODE, errors[0].ErrorCode)
	assert.Equal(t, 0, m.Triangles[0].Owner)
}

func TestLinkableListFollowsPathChanges(t *testing.T) {
	m := loadMap(map2)
	assert.Contains(t, m.canLink(m.edges()), "4 5")
	m.play("ADD_PATH 4 2 0 5", "")
	assert.NotContains(t, m.canLink(m.edges()), "4 5")
	assert.NotContains(t, m.canLink(m.edges()), "0 3", "the new path blocks this one")
}

func TestRemovePath(t *testing.T) {
	m := loadMap(map1)
	m.Nodes[3].Units[0] = 1
	m.play("REMOVE_PATH 2 1 0 3", "REMOVE_PATH 3 4 5 2")
	assertUsed(t, m.Triangles[0], 0)
	assertUsed(t, m.Triangles[1], 1)
	assert.False(t, m.connected(2, 3))
}

func TestRemovePathRejectsSideOfUsedTriangle(t *testing.T) {
	m := loadMap(map1)
	m.play("REMOVE_PATH 2 1 0 1", "")
	assert.True(t, m.connected(1, 2))
	assert.Equal(t, 0, m.Triangles[0].Owner)
}

func TestMovedUnitsCanNotPay(t *testing.T) {
	m := loadMap(map1)
	m.Nodes[3].Units[0] = 1
	m.play("MOVE 1 0 1;MOVE 0 1 1;REMOVE_PATH 2 1 0 3", "")
	assert.Equal(t, 0, m.Triangles[0].Owner)
	assert.True(t, m.connected(2, 3))
}

func TestPathsAreAddedBeforeRemoval(t *testing.T) {
	m := loadMap(map2)
	m.play("ADD_PATH 4 2 0 5", "REMOVE_PATH 5 1 3 4")
	assert.True(t, m.connected(4, 5))
}

func TestSkippedActionGivesWayToTheNext(t *testing.T) {
	m := newMatch("500,500_400,600_600,600_400,700_600,700_400,800_600,800",
		"0,1_0,2_1,2_1,3_1,4_2,4_3,4_3,5_3,6_4,6", "1,0_1,0_1,0_0,3_0,3_0,3_0,3")
	m.play("REMOVE_PATH 0 1 2 4", "REMOVE_PATH 3 5 6 1;REMOVE_PATH 4 3 6 2;REMOVE_PATH 3 4 6 1")
	assert.False(t, m.connected(2, 4) && m.connected(6, 1))
}

func TestSurroundedUnitDies(t *testing.T) {
	m := newMatch("100,100_200,100_100,200", "0,1_0,2_1,2", "1,0_1,0_0,1")
	assert.Equal(t, 0, m.Triangles[0].Owner)
	assert.Equal(t, 0, m.Nodes[2].Units[1])
}

func TestIsolatedHouseIsNotSurrounded(t *testing.T) {
	m := newMatch("100,100", "", "1,0")
	m.play("", "")
	assert.Equal(t, 1, m.Nodes[0].Units[0])
}

func TestUnitsCanSurroundEachOther(t *testing.T) {
	m := newMatch("100,100_200,200", "0,1", "1,0_0,1")
	assert.Equal(t, 0, m.Nodes[0].Units[0])
	assert.Equal(t, 0, m.Nodes[1].Units[1])
}

func TestOwnedTriangleScoresEachTurn(t *testing.T) {
	m := loadMap(map1)
	start := m.Players[0].GetScore()
	m.play("", "")
	m.play("", "")
	assert.Equal(t, start+2, m.Players[0].GetScore())
}

func TestInputIsRelativeToThePlayer(t *testing.T) {
	m := loadMap(map1)
	assert.Equal(t, []string{
		"1 1",
		"0 0 1", "1 0 1", "2 0 2", "3 2 0", "4 1 0", "5 1 0",
		"7", "0 1", "0 2", "1 2", "2 3", "3 4", "3 5", "4 5",
		"2", "0 1 2 1 1 0", "3 4 5 0 0 1",
		"0",
	}, m.Input(m.Players[1], false))
	assert.Equal(t, []string{"6", "0 500 500", "1 500 700", "2 700 600", "3 900 600", "4 1100 500", "5 1100 700"}, m.InitialInput())
}

// testdata/java-maps.txt has the output of the Java generator.
func TestMapGenerationMatchesJava(t *testing.T) {
	raw, err := os.ReadFile("testdata/java-maps.txt")
	require.NoError(t, err)
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		want := strings.Split(line, "|")
		t.Run(want[0], func(t *testing.T) {
			seed, err := strconv.ParseInt(want[0], 10, 64)
			require.NoError(t, err)
			board := NewBoard([2]*Player{NewPlayer(0), NewPlayer(1)}, javarand.New(seed))
			nodes, edges, units := board.Params()
			assert.Equal(t, want[1:], []string{nodes, edges, units})
		})
	}
}

func TestGeneratedMapKeepsTheLimits(t *testing.T) {
	for seed := range int64(20) {
		board := NewBoard([2]*Player{NewPlayer(0), NewPlayer(1)}, javarand.New(seed))
		assert.LessOrEqual(t, len(board.Nodes), NODE_COUNT)
		assert.GreaterOrEqual(t, len(board.Triangles), MIN_TRIANGLE_COUNT)
		for _, e := range board.edges() {
			assert.LessOrEqual(t, e.Length(), float64(MAX_PATH_LENGTH))
			assert.True(t, board.mirrorOf(e.N1).HasNeighbor(board.mirrorOf(e.N2)), "the map is symmetric")
		}
		for i, n := range board.Nodes {
			for _, other := range board.Nodes[i+1:] {
				assert.GreaterOrEqual(t, n.Dist(other), float64(NODE_MIN_DIST))
			}
			assert.Equal(t, n.Units[0], board.mirrorOf(n).Units[1])
		}
		assert.Equal(t, 3, board.Players[0].Units)
	}
}

// testdata/java-actions.txt records random commands that ran through the Java
// engine: input hash, commands, number of action frames and errors.
func TestActionsMatchJava(t *testing.T) {
	raw, err := os.ReadFile("testdata/java-actions.txt")
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	params := strings.Split(lines[0], "|")
	m := newMatch(params[1], params[2], params[3])
	var applied []string
	for turn, line := range lines[1:] {
		want := strings.Split(line, "|")
		for m.FinalizeTurn() {
		}
		input := slices.Concat(m.Input(m.Players[0], true), m.Input(m.Players[1], true))
		require.Equal(t, want[1], strconv.Itoa(javaHash(strings.Join(input, "\n")+"\n")), "input of turn %d", turn)

		m.ResetTraces()
		var errors strings.Builder
		for i, player := range m.Players {
			m.tasks.ParseTasks(player, m.Board, want[2+i], 4)
			for _, e := range player.PopErrors() {
				errors.WriteString(strconv.Itoa(e.ErrorCode) + e.Message + "~")
			}
		}
		require.Equal(t, want[5], errors.String(), "errors of turn %d", turn)
		m.tasks.DropDebug()
		frames := 1
		for m.ApplyActions(m.tasks); m.tasks.HasTasks(); frames++ {
			m.ApplyActions(m.tasks)
		}
		require.Equal(t, want[4], strconv.Itoa(frames), "frames of turn %d", turn)
		for _, events := range m.Traces {
			for _, event := range events {
				applied = append(applied, event.Type)
			}
		}
	}
	for _, eventType := range []string{TraceMove, TraceSpawn, TraceAttack, TraceAddPath, TraceRemovePath} {
		assert.Contains(t, applied, eventType)
	}
}

// javaHash is String.hashCode.
func javaHash(s string) int {
	var h int32
	for i := range len(s) {
		h = 31*h + int32(s[i])
	}
	return int(h)
}

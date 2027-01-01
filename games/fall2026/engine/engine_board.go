// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java
package engine

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/mrsombre/codingame-arena/internal/arena"
	"github.com/mrsombre/codingame-arena/internal/util/javarand"
)

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:17-28

public static final int TOP_BORDER = 70;
public static final int BOTTOM_BORDER = 190;
public static final int SIDE_BORDER = 80;
public static final int WIDTH = 1920 - 2 * SIDE_BORDER;
public static final int HEIGHT = 1080 - TOP_BORDER - BOTTOM_BORDER;
public static final int NODE_COUNT = 50;
public static final int NODE_MIN_DIST = 140;
public static final double SPARSE_MIN = 0.1;
public static final double SPARSE_MAX = 0.5;
public static final int MIN_TRIANGLE_COUNT = 20;
public static final int MAX_PATH_LENGTH = 400;
public static final int MAX_ANGLE = 160;
*/

const (
	TOP_BORDER         = 70
	BOTTOM_BORDER      = 190
	SIDE_BORDER        = 80
	WIDTH              = 1920 - 2*SIDE_BORDER
	HEIGHT             = 1080 - TOP_BORDER - BOTTOM_BORDER
	NODE_COUNT         = 50
	NODE_MIN_DIST      = 140
	SPARSE_MIN         = 0.1
	SPARSE_MAX         = 0.5
	MIN_TRIANGLE_COUNT = 20
	MAX_PATH_LENGTH    = 400
	MAX_ANGLE          = 160
)

// Board holds the houses, the triangles and both players.
type Board struct {
	Players   [2]*Player
	Nodes     []*Node
	Triangles []*Triangle
	Traces    [2][]arena.TurnTrace

	killedSurrounded bool
	linkable         []string // cached CanLink lines, nil after a path change
}

// NewBoard generates a random map. It ports the part of the Java constructor
// that runs when the game parameters contain no map.
func NewBoard(players [2]*Player, random *javarand.Random) *Board {
	b := &Board{Players: players}
	existingEdges := b.placeNodes(random)
	b.removeRandomEdges(random, existingEdges)
	b.placeUnits()
	b.start()
	return b
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:46-68

for (String node : ((String) properties.get("nodes")).split("_")) {
    String[] parts = node.split(",");
    nodes.add(new Node(nodes.size(), Integer.parseInt(parts[0]), Integer.parseInt(parts[1])));
}
for (String edge : ((String) properties.get("edges")).split("_")) {
    String[] parts = edge.split(",");
    if (parts.length < 2) continue;
    Node n1 = nodes.get(Integer.parseInt(parts[0]));
    Node n2 = nodes.get(Integer.parseInt(parts[1]));
    new Edge(n1, n2).makeNeighbors();
}
int nodeId = 0;
for (String node : ((String) properties.get("units")).split("_")) {
    String[] parts = node.split(",");
    nodes.get(nodeId).units[0] = Integer.parseInt(parts[0]);
    nodes.get(nodeId).units[1] = Integer.parseInt(parts[1]);
    nodeId++;
}

updateTriangles();
if (graphicEntityModule != null)
    view = new BoardView(this, graphicEntityModule, tooltipModule, toggleModule, nodeModule, taskModule, debugModule);
while (finalizeTurn(null)) ;
*/

// NewBoardFromParams builds the map from the "nodes", "edges" and "units"
// game parameters of the Java referee.
func NewBoardFromParams(players [2]*Player, nodes, edges, units string) *Board {
	b := &Board{Players: players}
	for _, p := range parsePairs(nodes) {
		b.Nodes = append(b.Nodes, NewNode(len(b.Nodes), p[0], p[1]))
	}
	for _, p := range parsePairs(edges) {
		NewEdge(b.Nodes[p[0]], b.Nodes[p[1]]).MakeNeighbors()
	}
	for i, p := range parsePairs(units) {
		b.Nodes[i].Units = p
	}
	b.start()
	return b
}

func parsePairs(param string) [][2]int {
	var out [][2]int
	for _, item := range strings.Split(param, "_") {
		first, second, ok := strings.Cut(item, ",")
		if !ok {
			continue
		}
		a, _ := strconv.Atoi(first)
		b, _ := strconv.Atoi(second)
		out = append(out, [2]int{a, b})
	}
	return out
}

// start captures the initial triangles, as the last lines of the Java
// constructor do. Triangles captured here score before the first turn.
func (b *Board) start() {
	b.UpdateTriangles()
	for b.FinalizeTurn() {
	}
	b.ResetTraces()
}

// Params returns the map in the format of the Java game parameters.
func (b *Board) Params() (nodes, edges, units string) {
	var nodeParam, edgeParam, unitParam []string
	for _, n := range b.Nodes {
		nodeParam = append(nodeParam, strconv.Itoa(n.X)+","+strconv.Itoa(n.Y))
		unitParam = append(unitParam, strconv.Itoa(n.Units[0])+","+strconv.Itoa(n.Units[1]))
	}
	for _, e := range b.edges() {
		edgeParam = append(edgeParam, strconv.Itoa(e.N1.ID)+","+strconv.Itoa(e.N2.ID))
	}
	return strings.Join(nodeParam, "_"), strings.Join(edgeParam, "_"), strings.Join(unitParam, "_")
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:72-117

ArrayList<Edge> exsitingEdges;
while (true) {
    // place nodes on map, ensure minimum distance and unique distances
    int tries = 0;
    nodes.clear();
    HashSet<Integer> nodeDistances = new HashSet<>();
    while (nodes.size() < NODE_COUNT && tries++ < 10000) {
        Node n1 = new Node(nodes.size(), SIDE_BORDER + random.nextInt(WIDTH), TOP_BORDER + random.nextInt(HEIGHT));
        Node n2 = n1.mirror();
        if (nodes.stream().anyMatch(n -> n.dist(n1) < NODE_MIN_DIST) ||
                n1.dist(n2) < NODE_MIN_DIST ||
                nodeDistances.contains(n1.dist2(n2)) ||
                nodes.stream().anyMatch(n -> nodeDistances.contains(n.dist2(n1)))) continue;
        if (obtuseAngle(nodes, n1, n2)) continue;
        nodeDistances.add(n1.dist2(n2));
        for (Node n : nodes) nodeDistances.add(n.dist2(n1));
        nodes.add(n1);
        nodes.add(n2);
    }

    // add edges to create triangles
    ArrayList<Edge> edges = new ArrayList<Edge>();
    for (int i = 0; i < nodes.size(); i++) {
        for (int j = i + 1; j < nodes.size(); j++) {
            Node n1 = nodes.get(i);
            Node n2 = nodes.get(j);
            edges.add(new Edge(n1, n2));
        }
    }
    Collections.sort(edges, (o1, o2) -> (int) Math.signum(o1.length() - o2.length()));
    exsitingEdges = new ArrayList<>();
    for (int i = 0; i < edges.size(); i++) {
        if (edges.get(i).isBlocked(exsitingEdges)) {
            edges.remove(i);
            i--;
        } else {
            edges.get(i).makeNeighbors();
            exsitingEdges.add(edges.get(i));
        }
    }

    updateTriangles();
    if (isStronglyConnected() && triangles.size() >= MIN_TRIANGLE_COUNT) break;
}

// randomly remove some edges again
*/

// placeNodes places mirrored houses and connects them, until the map is
// connected and has enough triangles. It returns the created paths.
func (b *Board) placeNodes(random *javarand.Random) []*Edge {
	for {
		b.Nodes = nil
		nodeDistances := make(map[int]struct{})
		for tries := 0; len(b.Nodes) < NODE_COUNT && tries < 10000; tries++ {
			x := SIDE_BORDER + random.NextInt(WIDTH)
			y := TOP_BORDER + random.NextInt(HEIGHT)
			n1 := NewNode(len(b.Nodes), x, y)
			n2 := n1.Mirror()
			if !b.canPlace(n1, n2, nodeDistances) || b.obtuseAngle(n1, n2) {
				continue
			}
			nodeDistances[n1.Dist2(n2)] = struct{}{}
			for _, n := range b.Nodes {
				nodeDistances[n.Dist2(n1)] = struct{}{}
			}
			b.Nodes = append(b.Nodes, n1, n2)
		}

		var edges []*Edge
		for i, n1 := range b.Nodes {
			for _, n2 := range b.Nodes[i+1:] {
				edges = append(edges, NewEdge(n1, n2))
			}
		}
		// Mirrored edges have the same length: the sort must be stable.
		sort.SliceStable(edges, func(i, j int) bool { return edges[i].Length() < edges[j].Length() })
		var existingEdges []*Edge
		for _, edge := range edges {
			if !edge.IsBlocked(existingEdges) {
				edge.MakeNeighbors()
				existingEdges = append(existingEdges, edge)
			}
		}

		b.UpdateTriangles()
		if b.isStronglyConnected() && len(b.Triangles) >= MIN_TRIANGLE_COUNT {
			return existingEdges
		}
	}
}

func (b *Board) canPlace(n1, n2 *Node, nodeDistances map[int]struct{}) bool {
	if n1.Dist(n2) < NODE_MIN_DIST {
		return false
	}
	if _, used := nodeDistances[n1.Dist2(n2)]; used {
		return false
	}
	for _, n := range b.Nodes {
		if n.Dist(n1) < NODE_MIN_DIST {
			return false
		}
		if _, used := nodeDistances[n.Dist2(n1)]; used {
			return false
		}
	}
	return true
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:117-147

// randomly remove some edges again
HashSet<Edge> testedEdges = new HashSet<>();
int removeEdgeCount = (int) (exsitingEdges.size() * (random.nextDouble() * (SPARSE_MAX - SPARSE_MIN) + SPARSE_MIN));
while (removeEdgeCount > 0) {
    removeEdgeCount -= 2;
    Edge toDisconnect = exsitingEdges.get(random.nextInt(exsitingEdges.size()));
    if (testedEdges.contains(toDisconnect)) continue;
    Node mirror1 = getMirror(toDisconnect.getN1());
    Node mirror2 = getMirror(toDisconnect.getN2());
    Edge partner = null;
    for (Edge edge : exsitingEdges) {
        if (edge.getN1() == mirror1 && edge.getN2() == mirror2 || edge.getN1() == mirror2 && edge.getN2() == mirror1)
            partner = edge;
    }
    testedEdges.add(toDisconnect);
    testedEdges.add(partner);

    updateTriangles();
    toDisconnect.unmakeNeighbors();
    partner.unmakeNeighbors();
    updateTriangles();
    if (triangles.size() >= MIN_TRIANGLE_COUNT && isStronglyConnected()) {
        exsitingEdges.remove(toDisconnect);
        exsitingEdges.remove(partner);
    } else {
        toDisconnect.makeNeighbors();
        partner.makeNeighbors();
    }
}

ArrayList<Node> nodesByX = new ArrayList<Node>(nodes);
*/

func (b *Board) removeRandomEdges(random *javarand.Random, existingEdges []*Edge) {
	testedEdges := make(map[*Edge]struct{})
	// The conversion stops the compiler from fusing the multiply and the add,
	// which would round differently from Java.
	share := float64(random.NextDouble()*(SPARSE_MAX-SPARSE_MIN)) + SPARSE_MIN
	for count := int(float64(len(existingEdges)) * share); count > 0; {
		count -= 2
		toDisconnect := existingEdges[random.NextInt(len(existingEdges))]
		if _, tested := testedEdges[toDisconnect]; tested {
			continue
		}
		mirror1 := b.mirrorOf(toDisconnect.N1)
		mirror2 := b.mirrorOf(toDisconnect.N2)
		var partner *Edge
		for _, edge := range existingEdges {
			if edge.N1 == mirror1 && edge.N2 == mirror2 || edge.N1 == mirror2 && edge.N2 == mirror1 {
				partner = edge
			}
		}
		testedEdges[toDisconnect] = struct{}{}
		testedEdges[partner] = struct{}{}

		toDisconnect.UnmakeNeighbors()
		partner.UnmakeNeighbors()
		b.UpdateTriangles()
		if len(b.Triangles) >= MIN_TRIANGLE_COUNT && b.isStronglyConnected() {
			existingEdges = slices.DeleteFunc(existingEdges, func(e *Edge) bool {
				return e == toDisconnect || e == partner
			})
		} else {
			toDisconnect.MakeNeighbors()
			partner.MakeNeighbors()
		}
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:147-152

ArrayList<Node> nodesByX = new ArrayList<Node>(nodes);
Collections.sort(nodesByX, Comparator.comparingInt(Node::getX));
for (int i = 0; i < 3; i++) {
    Node node = nodesByX.get(i);
    node.units[0] = 1;
    getMirror(node).units[1] = 1;
*/

func (b *Board) placeUnits() {
	nodesByX := slices.Clone(b.Nodes)
	sort.SliceStable(nodesByX, func(i, j int) bool { return nodesByX[i].X < nodesByX[j].X })
	for _, node := range nodesByX[:3] {
		node.Units[0] = 1
		b.mirrorOf(node).Units[1] = 1
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:175-187

private boolean isStronglyConnected() {
    for (Node blocked : nodes) {
        Node start = nodes.get(0);
        if (start == blocked) start = nodes.get(1);
        int[] dist = start.bfs(blocked);
        int unreachable = 0;
        for (int i = 0; i < nodes.size(); i++) {
            if (dist[i] == dist.length) unreachable++;
        }
        if (unreachable > 1) return false;
    }
    return true;
}
*/

// isStronglyConnected reports whether the map stays connected after the
// removal of any single house.
func (b *Board) isStronglyConnected() bool {
	for _, blocked := range b.Nodes {
		start := b.Nodes[0]
		if start == blocked {
			start = b.Nodes[1]
		}
		dist := start.Bfs(blocked)
		unreachable := 0
		for i := range b.Nodes {
			if dist[i] == NODE_COUNT {
				unreachable++
			}
		}
		if unreachable > 1 {
			return false
		}
	}
	return true
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:189-209

private boolean obtuseAngle(ArrayList<Node> nodes, Node n1, Node n2) {
    ArrayList<Node> list = new ArrayList<Node>(nodes);
    list.add(n1);
    list.add(n2);
    for (int i1 = 0; i1 < list.size(); i1++) {
        for (int i2 = i1 + 1; i2 < list.size(); i2++) {
            for (int i3 = i2 + 1; i3 < list.size(); i3++) {
                double a = list.get(i1).dist(list.get(i2));
                double b = list.get(i1).dist(list.get(i3));
                double c = list.get(i2).dist(list.get(i3));
                if (a > MAX_PATH_LENGTH || b > MAX_PATH_LENGTH || c > MAX_PATH_LENGTH) continue;
                double alpha = Math.toDegrees(Math.acos((b * b + c * c - a * a) / (2 * b * c)));
                double beta = Math.toDegrees(Math.acos((a * a + c * c - b * b) / (2 * a * c)));
                double gamma = Math.toDegrees(Math.acos((a * a + b * b - c * c) / (2 * a * b)));
                if (alpha > MAX_ANGLE || beta > MAX_ANGLE || gamma > MAX_ANGLE)
                    return true;
            }
        }
    }
    return false;
}
*/

// obtuseAngle reports whether the new houses make a nearly flat triangle. Java
// tests all triples again for each candidate. Triples without a new house
// passed the test before, so only triples with n1 or n2 are tested here.
func (b *Board) obtuseAngle(n1, n2 *Node) bool {
	for i, a := range b.Nodes {
		if flatTriple(a, n1, n2) {
			return true
		}
		for _, c := range b.Nodes[i+1:] {
			if flatTriple(a, c, n1) || flatTriple(a, c, n2) {
				return true
			}
		}
	}
	return false
}

func flatTriple(n1, n2, n3 *Node) bool {
	a, b, c := n1.Dist(n2), n1.Dist(n3), n2.Dist(n3)
	if a > MAX_PATH_LENGTH || b > MAX_PATH_LENGTH || c > MAX_PATH_LENGTH {
		return false
	}
	degrees := func(cos float64) float64 { return math.Acos(cos) * 180 / math.Pi }
	a2, b2, c2 := float64(a*a), float64(b*b), float64(c*c)
	return degrees((b2+c2-a2)/(2*b*c)) > MAX_ANGLE ||
		degrees((a2+c2-b2)/(2*a*c)) > MAX_ANGLE ||
		degrees((a2+b2-c2)/(2*a*b)) > MAX_ANGLE
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:211-220

public boolean canConnect(Node from, Node to) {
    ArrayList<Edge> exsitingEdges = new ArrayList<>();
    for (Node n1 : nodes) {
        for (Node n2 : n1.neighbors) {
            if (n2.getId() > n1.getId()) exsitingEdges.add(new Edge(n1, n2));
        }
    }
    Edge connect = new Edge(from, to);
    return !connect.isBlocked(exsitingEdges);
}
*/

func (b *Board) CanConnect(from, to *Node) bool { return !NewEdge(from, to).IsBlocked(b.edges()) }

// edges lists the current paths, ordered by the smaller and then the larger
// house id.
func (b *Board) edges() []*Edge {
	var edges []*Edge
	for _, n1 := range b.Nodes {
		for _, n2 := range n1.Neighbors {
			if n2.ID > n1.ID {
				edges = append(edges, NewEdge(n1, n2))
			}
		}
	}
	return edges
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:222-225

private Node getMirror(Node node) {
    if (node.getId() % 2 == 0) return nodes.get(node.getId() + 1);
    return nodes.get(node.getId() - 1);
}
*/

func (b *Board) mirrorOf(node *Node) *Node { return b.Nodes[node.ID^1] }

func (b *Board) Opponent(player *Player) *Player { return b.Players[1-player.index] }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:227-245

public void updateTriangles() {
    ArrayList<Triangle> oldTriangles = triangles;
    ArrayList<Triangle> newTriangles = findTriangles();
    triangles = new ArrayList<>();
    for (Triangle t : newTriangles) {
        Triangle old = null;
        for (Triangle t2 : oldTriangles) {
            if (t.equals(t2)) old = t2;
        }
        if (old == null) triangles.add(t);
        else triangles.add(old); // keep triangle stats like the owner
    }

    if (view != null) {
        for (Triangle old : oldTriangles) {
            if (!triangles.contains(old)) old.delete();
        }
    }
}
*/

// UpdateTriangles finds the triangles again after a path change. Triangles
// that existed before keep their owner and capture state.
func (b *Board) UpdateTriangles() {
	triangles := b.findTriangles()
	for i, t := range triangles {
		for _, old := range b.Triangles {
			if t.Equals(old) {
				triangles[i] = old
			}
		}
	}
	b.Triangles = triangles
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:247-259

private ArrayList<Triangle> findTriangles() {
    ArrayList<Triangle> result = new ArrayList<>();
    for (Node node1 : nodes) {
        for (Node node2 : node1.neighbors) {
            for (Node node3 : node2.neighbors) {
                if (node1.getId() < node2.getId() && node2.getId() < node3.getId() && node1.neighbors.contains(node3) &&
                        !nodes.stream().anyMatch(n -> isInside(n, node1, node2, node3)))
                    result.add(new Triangle(node1, node2, node3, graphicEntityModule, tooltipModule));
            }
        }
    }
    return result;
}
*/

func (b *Board) findTriangles() []*Triangle {
	var result []*Triangle
	for _, n1 := range b.Nodes {
		for _, n2 := range n1.Neighbors {
			if n1.ID >= n2.ID {
				continue
			}
			for _, n3 := range n2.Neighbors {
				if n2.ID < n3.ID && n1.HasNeighbor(n3) &&
					!slices.ContainsFunc(b.Nodes, func(n *Node) bool { return isInside(n, n1, n2, n3) }) {
					result = append(result, NewTriangle(n1, n2, n3))
				}
			}
		}
	}
	return result
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:261-271

private boolean isInside(Node n, Node a, Node b, Node c) {
    if (n == a || n == b || n == c) return false;
    boolean ccw1 = Edge.ccw(n, a, b);
    boolean ccw2 = Edge.ccw(n, b, c);
    boolean ccw3 = Edge.ccw(n, c, a);

    boolean has_neg = !ccw1 || !ccw2 || !ccw3;
    boolean has_pos = ccw1 || ccw2 || ccw3;

    return !(has_neg && has_pos);
}
*/

func isInside(n, a, b, c *Node) bool {
	if n == a || n == b || n == c {
		return false
	}
	ccw1, ccw2, ccw3 := Ccw(n, a, b), Ccw(n, b, c), Ccw(n, c, a)
	return ccw1 == ccw2 && ccw2 == ccw3
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:290-333

public void applyActions(TaskManager taskManager, MultiplayerGameManager<Player> gameManager) {
    killedSurrounded = false;
    Player.getPlayer(0).updateView();
    Player.getPlayer(1).updateView();

    boolean move = false;
    ArrayList<ArrayList<Task>> tasks = taskManager.popTasks();
    ArrayList<Task> toApply = new ArrayList<>();
    for (int player = 0; player < 2; player++) {
        while (tasks.get(player).size() > 0) {
            Task task = tasks.get(player).get(0);
            tasks.get(player).remove(0);
            if (view != null) view.updateTurn(gameTurn, task.getName());
            if (!task.canApply(this, true)) continue; // double check because of multiple actions per turn
            toApply.add(task);
            if (!task.allowMultiplePerFrame()) break;
        }
    }
    toApply.sort(Comparator.comparingInt(Task::getTaskCost));
    for (Task task : toApply) {
        if (!task.canApply(this, false)) continue;
        if (task.allowMultiplePerFrame() && !task.canApply(this, true)) continue;

        if (task instanceof SpawnTask) addSummary(task.getPlayer().getNicknameToken() + " spawned %d unit", 1);
        if (task instanceof AddEdgeTask) addSummary(task.getPlayer().getNicknameToken() + " added %d path", 1);
        if (task instanceof RemoveEdgeTask) addSummary(task.getPlayer().getNicknameToken() + " removed %d path", 1);
        task.apply(this);
        if (task instanceof AttackTask) addSummary(task.getPlayer().getNicknameToken() + " attacked %d unit", ((AttackTask)task).getAmount());

        if (view != null) task.visualize(view);
        move |= task instanceof MoveTask;

    }
    taskManager.returnTasks(tasks);

    if (move && view != null) {
        view.startMove();
        view.animateMoves();
    }
    makeStats();
    if (view != null) view.endMove();

    if (!taskManager.hasTasks()) summarizeTurn(gameManager);
}
*/

// ApplyActions applies the next batch of queued actions: all moves or all
// spawns, or one attack, path addition or path removal for each player.
func (b *Board) ApplyActions(taskManager *TaskManager) {
	b.killedSurrounded = false

	tasks := taskManager.PopTasks()
	var toApply []Task
	for player := range tasks {
		for len(tasks[player]) > 0 {
			task := tasks[player][0]
			tasks[player] = tasks[player][1:]
			if !task.CanApply(b, true) {
				continue
			}
			toApply = append(toApply, task)
			if !task.AllowMultiplePerFrame() {
				break
			}
		}
	}
	sortByCost(toApply)
	for _, task := range toApply {
		if !task.CanApply(b, false) {
			continue
		}
		if task.AllowMultiplePerFrame() && !task.CanApply(b, true) {
			continue
		}
		task.Apply(b)
	}
	taskManager.ReturnTasks(tasks)
	b.makeStats()
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:339-355

private void makeStats() {
    if (graphicEntityModule == null) return;
    for (int playerIndex = 0; playerIndex < 2; playerIndex++) {
        Player player = Player.getPlayer(playerIndex);
        player.setTriangles(0);
        player.setUnits(0);
        player.setNodes(0);
        for (Node node : nodes) {
            player.setUnits(player.getUnits() + node.units[playerIndex]);
            if (node.ownedBy(player)) player.setNodes(1 + player.getNodes());
        }
        for (Triangle triangle : triangles) {
            if (triangle.getOwner() == player) player.setTriangles(player.getTriangles() + 1);
        }
        player.updateView();
    }
}
*/

func (b *Board) makeStats() {
	for id, player := range b.Players {
		player.Triangles, player.Units, player.Nodes = 0, 0, 0
		for _, node := range b.Nodes {
			player.Units += node.Units[id]
			if node.OwnedBy(id) {
				player.Nodes++
			}
		}
		for _, triangle := range b.Triangles {
			if triangle.Owner == id {
				player.Triangles++
			}
		}
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:357-377

public boolean finalizeTurn(MultiplayerGameManager<Player> gameManager) {
    for (Node node : nodes) node.finalizeTurn();
    if (view != null) view.clearMoves();

    for (Triangle triangle : triangles) {
        triangle.updateAllowedCaptures();
    }
    if (surroundNodes() || captureTriangles()) {
        makeStats();
        summarizeTurn(gameManager);
        return true;
    }

    for (Triangle triangle : triangles) {
        if (triangle.getOwner() != null) triangle.getOwner().increaseScore();
        triangle.finalizeTurn();
    }
    makeStats();
    summarizeTurn(gameManager);
    return false;
}
*/

// FinalizeTurn runs after all actions of a turn. It returns true when units
// died or triangles changed their owner: the caller must then call it again.
// It gives the points and returns false when nothing changes any more.
func (b *Board) FinalizeTurn() bool {
	for _, node := range b.Nodes {
		node.FinalizeTurn()
	}
	for _, triangle := range b.Triangles {
		triangle.UpdateAllowedCaptures()
	}
	if b.surroundNodes() || b.captureTriangles() {
		b.makeStats()
		return true
	}
	for _, triangle := range b.Triangles {
		if triangle.Owner != NoOwner {
			b.Players[triangle.Owner].IncreaseScore()
		}
		triangle.FinalizeTurn()
	}
	b.makeStats()
	return false
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:390-417

private boolean surroundNodes() {
    if (killedSurrounded) return false;
    killedSurrounded = true;
    ArrayList<Node>[] playerAdvantage = new ArrayList[2];
    for (int i = 0; i < 2; i++) {
        playerAdvantage[i] = new ArrayList<>();
        for (Node node : nodes) {
            if (node.units[i] > node.units[(i + 1) % 2]) playerAdvantage[i].add(node);
        }
    }

    boolean surrounded = false;
    for (int i = 0; i < 2; i++) {
        for (Node node : nodes) {
            int opponentIndex = (i + 1) % 2;
            if (node.units[i] > 0 && node.neighbors.size() > 0 && node.neighbors.stream().allMatch(n -> playerAdvantage[opponentIndex].contains(n))) {
                addSummary(Player.getPlayer(opponentIndex).getNicknameToken() + " surrounded %d unit", node.units[i]);
                if (view != null) view.animateTask(new SurroundTask(node, Player.getPlayer(i), node.units[i]));
                node.units[i] = 0;
                node.updateView(i, true);
                surrounded = true;
                if (view != null) view.updateTurn(gameTurn, "SURROUND");
            }
        }
    }

    return surrounded;
}
*/

// surroundNodes kills units when the opponent has more units on each neighbor
// house. It runs at most once after each batch of actions.
func (b *Board) surroundNodes() bool {
	if b.killedSurrounded {
		return false
	}
	b.killedSurrounded = true
	// The advantage is fixed before the first kill: units can surround each
	// other.
	var advantage [2][NODE_COUNT]bool
	for i := range advantage {
		for _, node := range b.Nodes {
			advantage[i][node.ID] = node.Units[i] > node.Units[1-i]
		}
	}

	surrounded := false
	for i := range 2 {
		opponent := 1 - i
		for _, node := range b.Nodes {
			if node.Units[i] > 0 && len(node.Neighbors) > 0 &&
				!slices.ContainsFunc(node.Neighbors, func(n *Node) bool { return !advantage[opponent][n.ID] }) {
				b.trace(opponent, TraceSurround, SurroundData{House: node.ID, Killed: node.Units[i]})
				node.Units[i] = 0
				surrounded = true
			}
		}
	}
	return surrounded
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:419-428

private boolean captureTriangles() {
    boolean result = false;
    for (Triangle triangle : triangles) {
        boolean capture = triangle.capture();
        result |= capture;
        if (capture)  addSummary(triangle.getOwner().getNicknameToken() + " captured %d triangle", 1);
    }
    if (result && view != null) view.updateTurn(gameTurn, "CAPTURE");
    return result;
}
*/

func (b *Board) captureTriangles() bool {
	result := false
	for _, triangle := range b.Triangles {
		if triangle.Capture() {
			result = true
			b.trace(triangle.Owner, TraceCapture, CaptureData{Triangle: triangle.IDs()})
		}
	}
	return result
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:430-469

public String getInput(boolean initial, Player player, boolean allowNewEdges) {
    if (player.getIndex() == 0) gameTurn++;

    StringBuilder sb = new StringBuilder();
    if (initial) {
        sb.append(nodes.size() + "\n");
        for (Node node : nodes) {
            sb.append(node.getId() + " " + node.getX() + " " + node.getY() + "\n");
        }
    }

    ArrayList<String> links = new ArrayList<>();
    for (Node n1 : nodes) {
        for (Node n2 : n1.neighbors) {
            if (n2.getId() <= n1.getId()) continue;
            links.add(n1.getId() + " " + n2.getId());
        }
    }

    ArrayList<String> canLink = new ArrayList<>();
    for (Node n1 : nodes) {
        for (Node n2 : nodes) {
            if (n1.getId() < n2.getId() && !n1.neighbors.contains(n2) && canConnect(n1, n2)) {
                canLink.add(n1.getId() + " " + n2.getId());
            }
        }
    }
    if (!allowNewEdges) canLink.clear();

    sb.append(player.getScore() + " " + player.getOpponent().getScore() + "\n");
    for (Node node : nodes) sb.append(node.getInput(player) + "\n");
    sb.append(links.size() + "\n");
    for (String link : links) sb.append(link + "\n");
    sb.append(triangles.size() + "\n");
    for (Triangle triangle : triangles) sb.append(triangle.getInput(player) + "\n");
    sb.append(canLink.size() + "\n");
    for (String link : canLink) sb.append(link + "\n");

    return sb.toString();
}
*/

// InitialInput returns the lines that each player gets once, before the first
// turn.
func (b *Board) InitialInput() []string {
	lines := []string{strconv.Itoa(len(b.Nodes))}
	for _, n := range b.Nodes {
		lines = append(lines, joinInts(n.ID, n.X, n.Y))
	}
	return lines
}

// Input returns the lines of one turn, as the given player sees them.
func (b *Board) Input(player *Player, allowNewEdges bool) []string {
	me, opponent := player.index, 1-player.index
	lines := []string{joinInts(player.score, b.Players[opponent].score)}
	for _, n := range b.Nodes {
		lines = append(lines, joinInts(n.ID, n.Units[me], n.Units[opponent]))
	}
	links := b.edges()
	lines = append(lines, strconv.Itoa(len(links)))
	for _, e := range links {
		lines = append(lines, joinInts(e.N1.ID, e.N2.ID))
	}
	lines = append(lines, strconv.Itoa(len(b.Triangles)))
	for _, t := range b.Triangles {
		owner := t.Owner
		if owner != NoOwner {
			owner ^= me
		}
		lines = append(lines, joinInts(t.Nodes[0].ID, t.Nodes[1].ID, t.Nodes[2].ID, owner,
			boolInt(t.CanCapture[me]), boolInt(t.CanCapture[opponent])))
	}
	if !allowNewEdges {
		return append(lines, "0")
	}
	canLink := b.canLink(links)
	lines = append(lines, strconv.Itoa(len(canLink)))
	return append(lines, canLink...)
}

// canLink lists the paths that can be added. links are the current paths.
func (b *Board) canLink(links []*Edge) []string {
	if b.linkable == nil {
		b.linkable = []string{}
		for i, n1 := range b.Nodes {
			for _, n2 := range b.Nodes[i+1:] {
				if !n1.HasNeighbor(n2) && !NewEdge(n1, n2).IsBlocked(links) {
					b.linkable = append(b.linkable, joinInts(n1.ID, n2.ID))
				}
			}
		}
	}
	return b.linkable
}

func joinInts(values ...int) string {
	var sb strings.Builder
	for i, v := range values {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(strconv.Itoa(v))
	}
	return sb.String()
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:471-475

public void connect(Node from, Node to) {
    from.addNeighbor(to);
    updateTriangles();
    if (view != null) view.connect(from, to);
}
*/

func (b *Board) Connect(from, to *Node) {
	from.AddNeighbor(to)
	b.pathsChanged()
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Board.java:477-481

public void disconnect(Node from, Node to) {
    from.removeNeighbor(to);
    updateTriangles();
    if (view != null) view.disconnect(from, to);
}
*/

func (b *Board) Disconnect(from, to *Node) {
	from.RemoveNeighbor(to)
	b.pathsChanged()
}

func (b *Board) pathsChanged() {
	b.linkable = nil
	b.UpdateTriangles()
}

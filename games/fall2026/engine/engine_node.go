// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java
package engine

import (
	"math"
	"slices"
	"sort"
)

// NoOwner marks a house or a triangle that belongs to no player. It replaces
// the Java null player. Other owner values are player indexes.
const NoOwner = -1

// Node is a house.
type Node struct {
	ID             int
	X              int
	Y              int
	Neighbors      []*Node
	Units          [2]int
	RemainingUnits [2]int // units that did not move or arrive this turn
}

func NewNode(id, x, y int) *Node { return &Node{ID: id, X: x, Y: y} }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:38-40

public Node mirror() {
    return new Node(id + 1, Board.WIDTH - 1 - (x - Board.SIDE_BORDER) + Board.SIDE_BORDER, Board.HEIGHT - 1 - (y - Board.TOP_BORDER) + Board.TOP_BORDER);
}
*/

func (n *Node) Mirror() *Node {
	return NewNode(n.ID+1, WIDTH-1-(n.X-SIDE_BORDER)+SIDE_BORDER, HEIGHT-1-(n.Y-TOP_BORDER)+TOP_BORDER)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:42-46

public int dist2(Node node) {
    int dx = this.x - node.x;
    int dy = this.y - node.y;
    return dx * dx + dy * dy;
}
*/

func (n *Node) Dist2(node *Node) int {
	dx := n.X - node.X
	dy := n.Y - node.Y
	return dx*dx + dy*dy
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:48-50

public double dist(Node node) {
    return Math.sqrt(dist2(node));
}
*/

func (n *Node) Dist(node *Node) float64 { return math.Sqrt(float64(n.Dist2(node))) }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:52-55

public void finalizeTurn() {
    remainingUnits[0] = units[0];
    remainingUnits[1] = units[1];
}
*/

func (n *Node) FinalizeTurn() { n.RemainingUnits = n.Units }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:61-77

public int[] bfs(Node blocked) {
    int[] dist = new int[Board.NODE_COUNT];
    for (int i = 0; i < dist.length; i++) dist[i] = dist.length;
    dist[this.id] = 0;
    Queue<Node> queue = new ConcurrentLinkedDeque<>();
    queue.add(this);
    while (queue.size() > 0) {
        Node current = queue.poll();
        for (Node next : current.neighbors) {
            if (dist[next.id] < dist.length || next == blocked) continue;
            dist[next.id] = 1 + dist[current.id];
            queue.add(next);
        }
    }

    return dist;
}
*/

// Bfs returns the path length from this house to each house. NODE_COUNT means
// that there is no path. Paths do not go through the blocked house.
func (n *Node) Bfs(blocked *Node) [NODE_COUNT]int {
	var dist [NODE_COUNT]int
	for i := range dist {
		dist[i] = NODE_COUNT
	}
	dist[n.ID] = 0
	queue := make([]*Node, 0, NODE_COUNT)
	queue = append(queue, n)
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, next := range current.Neighbors {
			if dist[next.ID] < NODE_COUNT || next == blocked {
				continue
			}
			dist[next.ID] = 1 + dist[current.ID]
			queue = append(queue, next)
		}
	}
	return dist
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:83-88

public boolean canMoveTo(int id, Node target) {
    if (this == target) return false;
    if (remainingUnits[id] <= 0) return false;
    int[] dist = target.bfs();
    return dist[this.id] > 0;
}
*/

// CanMoveTo does not check that a path exists: the Java distance test is true
// for every other house.
func (n *Node) CanMoveTo(id int, target *Node) bool {
	return n != target && n.RemainingUnits[id] > 0
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:90-92

public int getMoveAmount(int playerId, int plannedAmount) {
    return Math.min(plannedAmount, this.remainingUnits[playerId]);
}
*/

func (n *Node) MoveAmount(playerID, plannedAmount int) int {
	return min(plannedAmount, n.RemainingUnits[playerID])
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:94-110

public Node moveTo(int playerId, Node target, int amount) {
    if (this == target) return null;
    amount = getMoveAmount(playerId, amount);
    if (amount <= 0) return null;
    int[] dist = target.bfs();

    for (Node next : this.neighbors) {
        if (dist[next.id] < dist[this.id]) {
            this.units[playerId] -= amount;
            this.remainingUnits[playerId] -= amount;
            next.units[playerId] += amount;
            return next;
        }
    }

    return null;
}
*/

// MoveTo moves units one step toward the target. It returns the house the
// units moved to, or nil when they stay.
func (n *Node) MoveTo(playerID int, target *Node, amount int) *Node {
	if n == target {
		return nil
	}
	amount = n.MoveAmount(playerID, amount)
	if amount <= 0 {
		return nil
	}
	dist := target.Bfs(nil)
	for _, next := range n.Neighbors {
		if dist[next.ID] < dist[n.ID] {
			n.Units[playerID] -= amount
			n.RemainingUnits[playerID] -= amount
			next.Units[playerID] += amount
			return next
		}
	}
	return nil
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:112-122

public Player getOwner() {
    // surrounded?
    if (neighbors.size() > 0 && neighbors.stream().allMatch(n -> n.units[0] > n.units[1])) return Player.getPlayer(0);
    if (neighbors.size() > 0 && neighbors.stream().allMatch(n -> n.units[1] > n.units[0])) return Player.getPlayer(1);

    // more units?
    if (units[0] > units[1]) return Player.getPlayer(0);
    if (units[1] > units[0]) return Player.getPlayer(1);

    return null;
}
*/

// Owner returns the player that holds all neighbor houses with more units, or
// else the player with more units on this house.
func (n *Node) Owner() int {
	if len(n.Neighbors) > 0 {
		for id := range 2 {
			if !slices.ContainsFunc(n.Neighbors, func(nb *Node) bool { return nb.Units[id] <= nb.Units[1-id] }) {
				return id
			}
		}
	}
	switch {
	case n.Units[0] > n.Units[1]:
		return 0
	case n.Units[1] > n.Units[0]:
		return 1
	}
	return NoOwner
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:124-126

public boolean ownedBy(Player player) {
    return getOwner() == player;
}
*/

func (n *Node) OwnedBy(playerID int) bool { return n.Owner() == playerID }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:132-137

public void addNeighbor(Node node) {
    if (neighbors.contains(node)) return;
    neighbors.add(node);
    neighbors.sort(Comparator.comparing(Node::getId));
    node.addNeighbor(this);
}
*/

func (n *Node) AddNeighbor(node *Node) {
	if n.HasNeighbor(node) {
		return
	}
	n.Neighbors = append(n.Neighbors, node)
	sort.SliceStable(n.Neighbors, func(i, j int) bool { return n.Neighbors[i].ID < n.Neighbors[j].ID })
	node.AddNeighbor(n)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Node.java:139-142

public void removeNeighbor(Node node) {
    this.neighbors.remove(node);
    node.neighbors.remove(this);
}
*/

func (n *Node) RemoveNeighbor(node *Node) {
	n.dropNeighbor(node)
	node.dropNeighbor(n)
}

func (n *Node) dropNeighbor(node *Node) {
	if i := slices.Index(n.Neighbors, node); i >= 0 {
		n.Neighbors = slices.Delete(n.Neighbors, i, i+1)
	}
}

func (n *Node) HasNeighbor(node *Node) bool { return slices.Contains(n.Neighbors, node) }

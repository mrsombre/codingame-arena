// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java
package engine

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:8-14

public class Triangle {
    private Node node1;
    private Node node2;
    private Node node3;
    private Player owner;
    private Player initialOwner;
    private boolean[] canCapture = new boolean[]{true, true};
*/

// Triangle is three connected houses with no other house inside.
type Triangle struct {
	Nodes        [3]*Node
	Owner        int
	InitialOwner int // owner at the start of the turn
	CanCapture   [2]bool
}

func NewTriangle(node1, node2, node3 *Node) *Triangle {
	return &Triangle{
		Nodes:        [3]*Node{node1, node2, node3},
		Owner:        NoOwner,
		InitialOwner: NoOwner,
		CanCapture:   [2]bool{true, true},
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:46-51

public boolean equals(Object other) {
    Triangle triangle = (Triangle) other;
    return this.hasNode(triangle.node1) &&
            this.hasNode(triangle.node2) &&
            this.hasNode(triangle.node3);
}
*/

func (t *Triangle) Equals(other *Triangle) bool {
	return t.HasNode(other.Nodes[0]) && t.HasNode(other.Nodes[1]) && t.HasNode(other.Nodes[2])
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:53-55

public void finalizeTurn() {
    this.initialOwner = this.owner;
}
*/

func (t *Triangle) FinalizeTurn() { t.InitialOwner = t.Owner }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:61-68

public boolean capture() {
    Player oldOwner = owner;
    if (canCapture[0] && node1.ownedBy(Player.getPlayer(0)) && node2.ownedBy(Player.getPlayer(0)) && node3.ownedBy(Player.getPlayer(0)))
        doCapture(0);
    if (canCapture[1] && node1.ownedBy(Player.getPlayer(1)) && node2.ownedBy(Player.getPlayer(1)) && node3.ownedBy(Player.getPlayer(1)))
        doCapture(1);
    return owner != oldOwner;
}
*/

// Capture gives the triangle to a player that owns all corners and may
// capture it. It reports whether the owner changed.
func (t *Triangle) Capture() bool {
	oldOwner := t.Owner
	for id := range 2 {
		if t.CanCapture[id] && t.Nodes[0].OwnedBy(id) && t.Nodes[1].OwnedBy(id) && t.Nodes[2].OwnedBy(id) {
			t.Owner = id
		}
	}
	return t.Owner != oldOwner
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:70-80

public void use(int units) {
    for (Node node : new Node[]{node1, node2, node3}) {
        int take = Math.min(units, node.units[owner.getIndex()]);
        node.units[owner.getIndex()] -= take;
        node.remainingUnits[owner.getIndex()] -= take;
    }
    canCapture[owner.getIndex()] = false;
    view.use();
    owner = null;
    view.update();
}
*/

// Use takes the unit cost from each corner and makes the triangle neutral.
func (t *Triangle) Use(units int) {
	for _, node := range t.Nodes {
		take := min(units, node.Units[t.Owner])
		node.Units[t.Owner] -= take
		node.RemainingUnits[t.Owner] -= take
	}
	t.CanCapture[t.Owner] = false
	t.Owner = NoOwner
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:82-87

public boolean canUse(Player player, int units) {
    return owner == player && initialOwner == player &&
            node1.remainingUnits[player.getIndex()] >= units &&
            node2.remainingUnits[player.getIndex()] >= units &&
            node3.remainingUnits[player.getIndex()] >= units;
}
*/

func (t *Triangle) CanUse(playerID, units int) bool {
	return t.Owner == playerID && t.InitialOwner == playerID &&
		t.Nodes[0].RemainingUnits[playerID] >= units &&
		t.Nodes[1].RemainingUnits[playerID] >= units &&
		t.Nodes[2].RemainingUnits[playerID] >= units
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:102-104

public boolean hasNode(Node node) {
    return node1 == node || node2 == node || node3 == node;
}
*/

func (t *Triangle) HasNode(node *Node) bool {
	return t.Nodes[0] == node || t.Nodes[1] == node || t.Nodes[2] == node
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:106-111

public void updateAllowedCaptures() {
    for (int i = 0; i < 2; i++) {
        if (owner != null) canCapture[i] = owner.getIndex() != i;
        else canCapture[i] |= node1.units[i] == 0 && node2.units[i] == 0 && node3.units[i] == 0;
    }
}
*/

func (t *Triangle) UpdateAllowedCaptures() {
	for i := range t.CanCapture {
		if t.Owner != NoOwner {
			t.CanCapture[i] = t.Owner != i
		} else if t.Nodes[0].Units[i] == 0 && t.Nodes[1].Units[i] == 0 && t.Nodes[2].Units[i] == 0 {
			t.CanCapture[i] = true
		}
	}
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Triangle.java:113-117

public boolean hasNeighbor(Node node) {
    return node1.neighbors.contains(node) ||
            node2.neighbors.contains(node) ||
            node3.neighbors.contains(node);
}
*/

func (t *Triangle) HasNeighbor(node *Node) bool {
	return t.Nodes[0].HasNeighbor(node) || t.Nodes[1].HasNeighbor(node) || t.Nodes[2].HasNeighbor(node)
}

// IDs returns the corner house ids, in ascending order.
func (t *Triangle) IDs() [3]int { return [3]int{t.Nodes[0].ID, t.Nodes[1].ID, t.Nodes[2].ID} }

// Package engine
// Source: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java
package engine

// Edge is a path between two houses.
type Edge struct {
	N1 *Node
	N2 *Node
}

func NewEdge(n1, n2 *Node) *Edge { return &Edge{N1: n1, N2: n2} }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java:22-24

public void makeNeighbors() {
    n1.addNeighbor(n2);
}
*/

func (e *Edge) MakeNeighbors() { e.N1.AddNeighbor(e.N2) }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java:26-28

public void unmakeNeighbors() {
    n1.removeNeighbor(n2);
}
*/

func (e *Edge) UnmakeNeighbors() { e.N1.RemoveNeighbor(e.N2) }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java:30-32

public static boolean ccw(Node a, Node b, Node c) {
    return (c.getY() - a.getY()) * (b.getX() - a.getX()) > (b.getY() - a.getY()) * (c.getX() - a.getX());
}
*/

func Ccw(a, b, c *Node) bool {
	return (c.Y-a.Y)*(b.X-a.X) > (b.Y-a.Y)*(c.X-a.X)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java:34-41

public boolean isCrossing(Edge edge) {
    if (this.n1 == this.n2) return false;
    // make sure that the edges don't "cross" by touching, i.e. sharing the same starting point
    if (this.n1 == edge.n1 || this.n2 == edge.n1 || this.n1 == edge.n2 || this.n2 == edge.n2) return false;

    // check for crossing edges
    return ccw(this.n1, edge.n1, edge.n2) != ccw(this.n2, edge.n1, edge.n2) && ccw(this.n1, this.n2, edge.n1) != ccw(this.n1, this.n2, edge.n2);
}
*/

func (e *Edge) IsCrossing(edge *Edge) bool {
	if e.N1 == e.N2 {
		return false
	}
	// Edges that share an end point do not cross.
	if e.N1 == edge.N1 || e.N2 == edge.N1 || e.N1 == edge.N2 || e.N2 == edge.N2 {
		return false
	}
	return Ccw(e.N1, edge.N1, edge.N2) != Ccw(e.N2, edge.N1, edge.N2) &&
		Ccw(e.N1, e.N2, edge.N1) != Ccw(e.N1, e.N2, edge.N2)
}

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java:43-45

public double length() {
    return n1.dist(n2);
}
*/

func (e *Edge) Length() float64 { return e.N1.Dist(e.N2) }

/*
Java: FallChallenge2026-TryAngleCatch/src/main/java/engine/Edge.java:47-52

public boolean isBlocked(ArrayList<Edge> edges) {
    if (length() > Board.MAX_PATH_LENGTH) return true;
    if (edges.stream().anyMatch(l -> this.isCrossing(l))) return true;

    return false;
}
*/

func (e *Edge) IsBlocked(edges []*Edge) bool {
	if e.Length() > MAX_PATH_LENGTH {
		return true
	}
	for _, edge := range edges {
		if e.IsCrossing(edge) {
			return true
		}
	}
	return false
}

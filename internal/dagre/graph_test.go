package dagre

import "testing"

func TestGraphOrderAndEdges(t *testing.T) {
	g := NewGraph(true, true)
	g.SetNode("A", &Label{Width: 10, Height: 10})
	g.SetNode("B", &Label{Width: 20, Height: 20})
	g.SetNode("C", nil)
	g.SetEdge("A", "B", &Label{Weight: 2, MinLen: 1})
	g.SetEdgeNamed("A", "B", "x", &Label{Weight: 3, MinLen: 2})

	if got := g.Nodes(); len(got) != 3 || got[0] != "A" || got[2] != "C" {
		t.Fatalf("nodes = %v", got)
	}
	if got := g.Edges(); len(got) != 2 || got[1].Name != "x" {
		t.Fatalf("edges = %v", got)
	}
	if got := g.Predecessors("B"); len(got) != 1 || got[0] != "A" {
		t.Fatalf("predecessors = %v", got)
	}
	if got := g.Successors("A"); len(got) != 1 || got[0] != "B" {
		t.Fatalf("successors = %v", got)
	}

	g.SetParent("B", "A")
	if g.Parent("B") != "A" || len(g.Children("A")) != 1 {
		t.Fatalf("compound parent/children = %q/%v", g.Parent("B"), g.Children("A"))
	}
	g.RemoveNode("A")
	if g.HasNode("A") || g.EdgeCount() != 0 {
		t.Fatalf("remove node left state: nodes=%v edges=%v", g.Nodes(), g.Edges())
	}
	if g.Parent("B") != "" {
		t.Errorf("child should be re-parented to root, got %q", g.Parent("B"))
	}
}

func TestLayerHelpers(t *testing.T) {
	g := NewGraph(false, false)
	g.SetNode("A", &Label{Rank: 2, Order: 0})
	g.SetNode("B", &Label{Rank: 2, Order: 1})
	g.SetNode("C", &Label{Rank: 5, Order: 0})
	if got := MaxRank(g); got != 5 {
		t.Fatalf("max rank = %d", got)
	}
	layers := BuildLayerMatrix(g)
	if len(layers) != 6 || len(layers[2]) != 2 || layers[2][1] != "B" {
		t.Fatalf("layers = %v", layers)
	}
	NormalizeRanks(g)
	if g.Node("A").Rank != 0 || g.Node("C").Rank != 3 {
		t.Fatalf("normalize ranks: A=%d C=%d", g.Node("A").Rank, g.Node("C").Rank)
	}
	if got := Range(0, 3); len(got) != 3 || got[2] != 2 {
		t.Fatalf("range = %v", got)
	}
	p := IntersectRect(&Label{X: 0, Y: 0, Width: 10, Height: 10}, Point{X: 100, Y: 0})
	if p.X != 5 || p.Y != 0 {
		t.Fatalf("intersect = %+v", p)
	}
}

func TestNetworkSimplexRanks(t *testing.T) {
	g := NewGraph(true, false)
	g.Graph().Ranker = "network-simplex"
	for _, v := range []string{"A", "B", "C", "D"} {
		g.SetNode(v, &Label{Width: 10, Height: 10})
	}
	g.SetEdge("A", "B", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("B", "C", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("A", "D", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("D", "C", &Label{Weight: 1, MinLen: 1})
	NetworkSimplex(g)
	NormalizeRanks(g)
	if g.Node("A").Rank != 0 || g.Node("C").Rank != 2 {
		t.Fatalf("ranks A=%d C=%d, want 0/2", g.Node("A").Rank, g.Node("C").Rank)
	}
	if g.Node("B").Rank != 1 || g.Node("D").Rank != 1 {
		t.Fatalf("middle ranks B=%d D=%d, want 1/1", g.Node("B").Rank, g.Node("D").Rank)
	}
}

func TestAcyclicAndNormalize(t *testing.T) {
	g := NewGraph(true, false)
	g.SetNode("A", &Label{Rank: 0})
	g.SetNode("B", &Label{Rank: 1})
	g.SetNode("C", &Label{Rank: 3})
	g.SetEdge("A", "B", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("B", "A", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("A", "C", &Label{Weight: 1, MinLen: 1})
	RunAcyclic(g)
	if g.HasEdge("B", "A") {
		t.Fatal("feedback edge B->A was not reversed")
	}
	UndoAcyclic(g)
	if !g.HasEdge("A", "B") || !g.HasEdge("B", "A") {
		t.Fatalf("edges after undo = %v", g.Edges())
	}
	NormalizeEdges(g)
	if len(g.DummyChains) == 0 {
		t.Fatal("normalize did not create dummy chain")
	}
	DenormalizeEdges(g)
	if g.Node("C") == nil {
		t.Fatal("denormalize lost node")
	}
}

func TestCrossCountAndOrder(t *testing.T) {
	g := NewGraph(true, false)
	for _, v := range []string{"A", "B", "C", "D"} {
		g.SetNode(v, &Label{})
	}
	g.Node("A").Rank, g.Node("A").Order = 0, 0
	g.Node("B").Rank, g.Node("B").Order = 0, 1
	g.Node("C").Rank, g.Node("C").Order = 1, 1
	g.Node("D").Rank, g.Node("D").Order = 1, 0
	g.SetEdge("A", "D", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("B", "C", &Label{Weight: 1, MinLen: 1})
	layers := [][]string{{"A", "B"}, {"D", "C"}}
	if got := CrossCount(g, layers); got != 0 {
		t.Fatalf("cross count = %d, want 0", got)
	}
	layers = [][]string{{"A", "B"}, {"C", "D"}}
	if got := CrossCount(g, layers); got != 1 {
		t.Fatalf("cross count = %d, want 1", got)
	}
	Order(g)
	if g.Node("C").Order == g.Node("D").Order {
		t.Fatal("order did not assign distinct positions")
	}
}

func TestLayoutPipeline(t *testing.T) {
	g := NewGraph(true, false)
	for _, v := range []string{"A", "B", "C", "D"} {
		g.SetNode(v, &Label{Width: 80, Height: 40})
	}
	g.SetEdge("A", "B", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("A", "C", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("B", "D", &Label{Weight: 1, MinLen: 1})
	g.SetEdge("C", "D", &Label{Weight: 1, MinLen: 1})
	Layout(g)
	if g.Graph().Width <= 0 || g.Graph().Height <= 0 {
		t.Fatalf("graph size = %v x %v", g.Graph().Width, g.Graph().Height)
	}
	if g.Node("A").Y >= g.Node("B").Y || g.Node("B").Y >= g.Node("D").Y {
		t.Fatalf("ranks not reflected in Y: A=%v B=%v D=%v", g.Node("A").Y, g.Node("B").Y, g.Node("D").Y)
	}
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if len(l.Points) == 0 {
			t.Errorf("edge %v has no points", e)
		}
	}
	if g.Node("A").X == g.Node("D").X && g.Node("A").Y == g.Node("D").Y {
		t.Error("nodes overlap")
	}
}

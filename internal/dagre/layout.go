package dagre

import (
	"math"
	"strings"
)

// Layout runs the Dagre pipeline on g and stores final node/edge coordinates.
// The graph must already contain nodes with Width/Height and edges with
// Weight/MinLen.
func Layout(g *Graph) {
	applyDefaults(g)
	makeSpaceForEdgeLabels(g)
	RunAcyclic(g)
	RunNesting(g)
	Rank(AsNonCompoundGraph(g))
	injectEdgeLabelProxies(g)
	RemoveEmptyRanks(g)
	CleanupNesting(g)
	NormalizeRanks(g)
	AssignRankMinMax(g)
	removeEdgeLabelProxies(g)
	NormalizeEdges(g)
	ParentDummyChains(g)
	AddBorderSegments(g)
	Order(g)
	adjustCoordinateSystem(g)
	Position(g)
	RemoveBorderNodes(g)
	DenormalizeEdges(g)
	fixupEdgeLabelCoords(g)
	undoCoordinateSystem(g)
	translateGraph(g)
	assignNodeIntersects(g)
	reversePoints(g)
	UndoAcyclic(g)
}

func applyDefaults(g *Graph) {
	if g.Graph() == nil {
		g.SetGraph(&Label{})
	}
	label := g.Graph()
	if label.Nodesep == 0 {
		label.Nodesep = 50
	}
	if label.Edgesep == 0 {
		label.Edgesep = 20
	}
	if label.Ranksep == 0 {
		label.Ranksep = 50
	}
	if label.RankAlign == "" {
		label.RankAlign = "center"
	}
	if label.RankDir == "" {
		label.RankDir = "TB"
	}
	for _, v := range g.Nodes() {
		n := g.Node(v)
		if n == nil {
			continue
		}
		if n.Width == 0 {
			n.Width = 1
		}
		if n.Height == 0 {
			n.Height = 1
		}
	}
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil {
			continue
		}
		if l.Weight == 0 {
			l.Weight = 1
		}
		if l.MinLen == 0 {
			l.MinLen = 1
		}
		if l.LabelPos == "" {
			l.LabelPos = "r"
		}
		if l.LabelOffset == 0 {
			l.LabelOffset = 10
		}
	}
}

func makeSpaceForEdgeLabels(g *Graph) {
	if g.Graph() != nil {
		g.Graph().Ranksep /= 2
	}
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil {
			continue
		}
		l.MinLen *= 2
		if l.LabelPos != "c" {
			dir := strings.ToLower(g.Graph().RankDir)
			if dir == "tb" || dir == "bt" || dir == "" {
				l.Width += l.LabelOffset
			} else {
				l.Height += l.LabelOffset
			}
		}
	}
}

func injectEdgeLabelProxies(g *Graph) {
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil || l.Width == 0 || l.Height == 0 {
			continue
		}
		v, w := g.Node(e.V), g.Node(e.W)
		if v == nil || w == nil {
			continue
		}
		rank := (w.Rank-v.Rank)/2 + v.Rank
		obj := e
		AddDummyNode(g, "edge-proxy", &Label{Rank: rank, EdgeObj: &obj}, "_ep")
	}
}

func removeEdgeLabelProxies(g *Graph) {
	for _, v := range append([]string(nil), g.Nodes()...) {
		n := g.Node(v)
		if n == nil || n.Dummy != "edge-proxy" || n.EdgeObj == nil {
			continue
		}
		if l := g.EdgeNamed(n.EdgeObj.V, n.EdgeObj.W, n.EdgeObj.Name); l != nil {
			l.LabelRank = n.Rank
		}
		g.RemoveNode(v)
	}
}

func fixupEdgeLabelCoords(g *Graph) {
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil {
			continue
		}
		switch l.LabelPos {
		case "l":
			l.Width -= l.LabelOffset
			l.X -= l.Width/2 + l.LabelOffset
		case "r":
			l.Width -= l.LabelOffset
			l.X += l.Width/2 + l.LabelOffset
		}
	}
}

func adjustCoordinateSystem(g *Graph) {
	dir := strings.ToLower(g.Graph().RankDir)
	if dir != "lr" && dir != "rl" {
		return
	}
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil {
			n.Width, n.Height = n.Height, n.Width
		}
	}
	for _, e := range g.Edges() {
		if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil {
			l.Width, l.Height = l.Height, l.Width
		}
	}
}

func undoCoordinateSystem(g *Graph) {
	dir := strings.ToLower(g.Graph().RankDir)
	if dir == "bt" || dir == "rl" {
		for _, v := range g.Nodes() {
			if n := g.Node(v); n != nil {
				n.Y = -n.Y
			}
		}
		for _, e := range g.Edges() {
			l := g.EdgeNamed(e.V, e.W, e.Name)
			if l == nil {
				continue
			}
			for i := range l.Points {
				l.Points[i].Y = -l.Points[i].Y
			}
			if l.Width > 0 || l.Height > 0 {
				l.Y = -l.Y
			}
		}
	}
	if dir != "lr" && dir != "rl" {
		return
	}
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil {
			n.X, n.Y = n.Y, n.X
			n.Width, n.Height = n.Height, n.Width
		}
	}
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil {
			continue
		}
		for i := range l.Points {
			l.Points[i].X, l.Points[i].Y = l.Points[i].Y, l.Points[i].X
		}
		if l.Width > 0 || l.Height > 0 {
			l.X, l.Y = l.Y, l.X
			l.Width, l.Height = l.Height, l.Width
		}
	}
}

func translateGraph(g *Graph) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	include := func(x, y, w, h float64) {
		minX = math.Min(minX, x-w/2)
		maxX = math.Max(maxX, x+w/2)
		minY = math.Min(minY, y-h/2)
		maxY = math.Max(maxY, y+h/2)
	}
	for _, v := range g.Nodes() {
		n := g.Node(v)
		if n == nil {
			continue
		}
		include(n.X, n.Y, n.Width, n.Height)
	}
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil {
			continue
		}
		for _, p := range l.Points {
			include(p.X, p.Y, 0, 0)
		}
		if l.Width > 0 || l.Height > 0 {
			include(l.X, l.Y, l.Width, l.Height)
		}
	}
	if math.IsInf(minX, 1) {
		return
	}
	mx, my := 0.0, 0.0
	if g.Graph() != nil {
		mx, my = g.Graph().MarginX, g.Graph().MarginY
	}
	dx, dy := mx-minX, my-minY
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil {
			n.X += dx
			n.Y += dy
		}
	}
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil {
			continue
		}
		for i := range l.Points {
			l.Points[i].X += dx
			l.Points[i].Y += dy
		}
		if l.Width > 0 || l.Height > 0 {
			l.X += dx
			l.Y += dy
		}
	}
	if g.Graph() != nil {
		g.Graph().Width = maxX - minX + 2*mx
		g.Graph().Height = maxY - minY + 2*my
	}
}

func assignNodeIntersects(g *Graph) {
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil || e.V == e.W {
			continue
		}
		from, to := g.Node(e.V), g.Node(e.W)
		if from == nil || to == nil {
			continue
		}
		var p1, p2 Point
		if len(l.Points) == 0 {
			p1 = Point{X: to.X, Y: to.Y}
			p2 = Point{X: from.X, Y: from.Y}
		} else {
			p1 = l.Points[0]
			p2 = l.Points[len(l.Points)-1]
		}
		l.Points = append([]Point{IntersectRect(from, p1)}, l.Points...)
		l.Points = append(l.Points, IntersectRect(to, p2))
	}
}

func reversePoints(g *Graph) {
	for _, e := range g.Edges() {
		l := g.EdgeNamed(e.V, e.W, e.Name)
		if l == nil || !l.Reversed {
			continue
		}
		for i, j := 0, len(l.Points)-1; i < j; i, j = i+1, j-1 {
			l.Points[i], l.Points[j] = l.Points[j], l.Points[i]
		}
	}
}

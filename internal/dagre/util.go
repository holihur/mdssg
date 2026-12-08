package dagre

import "math"

var uniqueCounter int

func ResetUniqueID() { uniqueCounter = 0 }

func UniqueID(prefix string) string {
	uniqueCounter++
	return prefix + itoa(uniqueCounter)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// AddDummyNode adds a node whose id is unique for prefix.
func AddDummyNode(g *Graph, typ string, label *Label, prefix string) string {
	v := prefix
	for g.HasNode(v) {
		v = UniqueID(prefix)
	}
	if label == nil {
		label = &Label{}
	}
	label.Dummy = typ
	g.SetNode(v, label)
	return v
}

// Simplify returns a graph with only simple edges, aggregating weights and
// taking the maximum minlen.
func Simplify(g *Graph) *Graph {
	out := NewGraph(false, false)
	out.SetGraph(g.Graph())
	for _, v := range g.Nodes() {
		out.SetNode(v, g.Node(v))
	}
	for _, e := range g.Edges() {
		label := g.EdgeNamed(e.V, e.W, e.Name)
		cur := out.Edge(e.V, e.W)
		if cur == nil {
			cur = &Label{Weight: 0, MinLen: 1}
		}
		w, minlen := cur.Weight, cur.MinLen
		if label != nil {
			w += label.Weight
			if label.MinLen > minlen {
				minlen = label.MinLen
			}
		}
		out.SetEdge(e.V, e.W, &Label{Weight: w, MinLen: minlen})
	}
	return out
}

// AsNonCompoundGraph drops parents and cluster-only nodes.
func AsNonCompoundGraph(g *Graph) *Graph {
	out := NewGraph(g.IsMultigraph(), false)
	out.SetGraph(g.Graph())
	for _, v := range g.Nodes() {
		if len(g.Children(v)) == 0 {
			out.SetNode(v, g.Node(v))
		}
	}
	for _, e := range g.Edges() {
		out.SetEdgeNamed(e.V, e.W, e.Name, g.EdgeNamed(e.V, e.W, e.Name))
	}
	return out
}

func SuccessorWeights(g *Graph) map[string]map[string]float64 {
	out := make(map[string]map[string]float64, g.NodeCount())
	for _, v := range g.Nodes() {
		weights := make(map[string]float64)
		for _, e := range g.OutEdges(v) {
			w := 0.0
			if label := g.EdgeNamed(e.V, e.W, e.Name); label != nil {
				w = label.Weight
			}
			weights[e.W] += w
		}
		out[v] = weights
	}
	return out
}

func PredecessorWeights(g *Graph) map[string]map[string]float64 {
	out := make(map[string]map[string]float64, g.NodeCount())
	for _, v := range g.Nodes() {
		weights := make(map[string]float64)
		for _, e := range g.InEdges(v) {
			w := 0.0
			if label := g.EdgeNamed(e.V, e.W, e.Name); label != nil {
				w = label.Weight
			}
			weights[e.V] += w
		}
		out[v] = weights
	}
	return out
}

// IntersectRect returns the intersection of a ray from a rectangle centre
// towards point with the rectangle boundary.
func IntersectRect(rect *Label, point Point) Point {
	if rect == nil {
		return point
	}
	x, y := rect.X, rect.Y
	dx, dy := point.X-x, point.Y-y
	w, h := rect.Width/2, rect.Height/2
	if dx == 0 && dy == 0 {
		return Point{X: x, Y: y}
	}
	var sx, sy float64
	if dx == 0 || math.Abs(dy)*w > math.Abs(dx)*h {
		if dy < 0 {
			h = -h
		}
		sx = h * dx / dy
		sy = h
	} else {
		if dx < 0 {
			w = -w
		}
		sx = w
		sy = w * dy / dx
	}
	return Point{X: x + sx, Y: y + sy}
}

// Point is a layout coordinate.
type Point struct {
	X, Y float64
}

func BuildLayerMatrix(g *Graph) [][]string {
	layers := make([][]string, MaxRank(g)+1)
	for _, v := range g.Nodes() {
		n := g.Node(v)
		if n == nil {
			continue
		}
		if n.Rank < 0 {
			continue
		}
		for len(layers) <= n.Rank {
			layers = append(layers, nil)
		}
		if len(layers[n.Rank]) <= n.Order {
			layers[n.Rank] = append(layers[n.Rank], make([]string, n.Order+1-len(layers[n.Rank]))...)
		}
		layers[n.Rank][n.Order] = v
	}
	return layers
}

func NormalizeRanks(g *Graph) {
	min := math.MaxInt
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil && n.Rank < min {
			min = n.Rank
		}
	}
	if min == math.MaxInt {
		return
	}
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil {
			n.Rank -= min
		}
	}
}

func RemoveEmptyRanks(g *Graph) {
	min := math.MaxInt
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil && n.Rank < min {
			min = n.Rank
		}
	}
	if min == math.MaxInt {
		return
	}
	var layers [][]string
	for _, v := range g.Nodes() {
		n := g.Node(v)
		if n == nil {
			continue
		}
		r := n.Rank - min
		for len(layers) <= r {
			layers = append(layers, nil)
		}
		layers[r] = append(layers[r], v)
	}
	delta := 0
	factor := 1
	if g.Graph() != nil && g.Graph().NodeRankFactor > 0 {
		factor = g.Graph().NodeRankFactor
	}
	for i, vs := range layers {
		if vs == nil && i%factor != 0 {
			delta--
		} else if vs != nil && delta != 0 {
			for _, v := range vs {
				if n := g.Node(v); n != nil {
					n.Rank += delta
				}
			}
		}
	}
}

func MaxRank(g *Graph) int {
	max := math.MinInt
	for _, v := range g.Nodes() {
		if n := g.Node(v); n != nil && n.Rank > max {
			max = n.Rank
		}
	}
	if max == math.MinInt {
		return -1
	}
	return max
}

func AddBorderNode(g *Graph, prefix string, rank, order int, hasRank bool) string {
	node := &Label{Width: 0, Height: 0}
	if hasRank {
		node.Rank = rank
		node.Order = order
	}
	return AddDummyNode(g, "border", node, prefix)
}

func Range(start, limit int) []int {
	out := make([]int, 0, limit-start)
	for i := start; i < limit; i++ {
		out = append(out, i)
	}
	return out
}

func Partition(items []string, fn func(string) bool) (lhs, rhs []string) {
	for _, item := range items {
		if fn(item) {
			lhs = append(lhs, item)
		} else {
			rhs = append(rhs, item)
		}
	}
	return
}

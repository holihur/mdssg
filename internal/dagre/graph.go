// Package dagre is a Go port of the layered layout algorithm used by
// @dagrejs/dagre 3.x / dagre-d3-es. It is internal to the Mermaid renderer.
package dagre

const (
	graphNode    = "\x00"
	defaultEdge  = "\x00"
	edgeKeyDelim = "\x01"
)

// Edge identifies a directed edge.
type Edge struct {
	V, W string
	Name string
}

// Label is shared by nodes, edges and the graph. Not every field applies to
// every object; Data holds rare or renderer-specific values without forcing a
// second generic type.
type Label struct {
	Width, Height float64
	X, Y          float64
	Rank, Order   int
	Low, Lim      int

	Dummy string // root, edge, border, edge-label, edge-proxy, selfedge

	Weight                  float64
	MinLen                  int
	LabelRank               int
	LabelPos                string
	LabelOffset             float64
	LabelWidth, LabelHeight float64

	BorderTop, BorderBottom                     string
	BorderLeft, BorderRight                     []string
	BorderType                                  string
	NestingRoot                                 string
	NestingEdge                                 bool
	MinRank, MaxRank                            int
	RankDir                                     string
	Parent                                      string
	NodeRankFactor                              int
	Ranker                                      string
	CutValue                                    float64
	Nodesep, Ranksep, Edgesep, MarginX, MarginY float64
	Align, RankAlign, Acyclicer                 string
	Reversed                                    bool
	ForwardName                                 string
	Points                                      []Point
	EdgeLabel                                   *Label
	EdgeObj                                     *Edge

	Data map[string]any
}

// Graph is an insertion-ordered directed multigraph with optional compound
// nodes.
type Graph struct {
	directed   bool
	multigraph bool
	compound   bool

	graphLabel  *Label
	nodes       map[string]*Label
	nodeOrder   []string
	edgeLabels  map[string]*Label
	edgeOrder   []string
	edgeObjs    map[string]Edge
	DummyChains []string

	parent   map[string]string
	children map[string][]string
}

// NewGraph creates a directed multigraph. Compound support is enabled when
// compound is true.
func NewGraph(multigraph, compound bool) *Graph {
	g := &Graph{
		directed:   true,
		multigraph: multigraph,
		compound:   compound,
		graphLabel: &Label{},
		nodes:      make(map[string]*Label),
		edgeLabels: make(map[string]*Label),
		edgeObjs:   make(map[string]Edge),
	}
	if compound {
		g.parent = make(map[string]string)
		g.children = map[string][]string{graphNode: nil}
	}
	return g
}

func NewUndirected() *Graph {
	return &Graph{
		directed:   false,
		graphLabel: &Label{},
		nodes:      make(map[string]*Label),
		edgeLabels: make(map[string]*Label),
		edgeObjs:   make(map[string]Edge),
	}
}

func (g *Graph) IsDirected() bool   { return g.directed }
func (g *Graph) IsMultigraph() bool { return g.multigraph }
func (g *Graph) IsCompound() bool   { return g.compound }

func (g *Graph) SetGraph(label *Label) {
	if label != nil {
		g.graphLabel = label
	}
}
func (g *Graph) Graph() *Label { return g.graphLabel }

func (g *Graph) NodeCount() int { return len(g.nodeOrder) }
func (g *Graph) EdgeCount() int { return len(g.edgeOrder) }
func (g *Graph) Nodes() []string {
	return append([]string(nil), g.nodeOrder...)
}

func (g *Graph) HasNode(v string) bool {
	_, ok := g.nodes[v]
	return ok
}

func (g *Graph) Node(v string) *Label { return g.nodes[v] }

func (g *Graph) SetNode(v string, label *Label) {
	if _, ok := g.nodes[v]; ok {
		if label != nil {
			g.nodes[v] = label
		}
		return
	}
	if label == nil {
		label = &Label{}
	}
	g.nodes[v] = label
	g.nodeOrder = append(g.nodeOrder, v)
	if g.compound {
		g.parent[v] = graphNode
		g.children[v] = nil
		g.children[graphNode] = append(g.children[graphNode], v)
	}
}

func (g *Graph) RemoveNode(v string) {
	if _, ok := g.nodes[v]; !ok {
		return
	}
	for _, e := range g.NodeEdges(v) {
		g.RemoveEdgeNamed(e.V, e.W, e.Name)
	}
	if g.compound {
		for _, child := range append([]string(nil), g.children[v]...) {
			g.SetParent(child, g.parent[v])
		}
		delete(g.children, v)
		if old, ok := g.parent[v]; ok {
			g.children[old] = removeString(g.children[old], v)
		}
		delete(g.parent, v)
	}
	delete(g.nodes, v)
	g.nodeOrder = removeString(g.nodeOrder, v)
}

func (g *Graph) SetParent(v, parent string) {
	if !g.compound {
		return
	}
	if parent == "" {
		parent = graphNode
	}
	if old, ok := g.parent[v]; ok && old != "" {
		g.children[old] = removeString(g.children[old], v)
	}
	g.parent[v] = parent
	for _, c := range g.children[parent] {
		if c == v {
			return
		}
	}
	g.children[parent] = append(g.children[parent], v)
}

func (g *Graph) Parent(v string) string {
	if !g.compound {
		return ""
	}
	p := g.parent[v]
	if p == graphNode {
		return ""
	}
	return p
}

func (g *Graph) Children(v string) []string {
	if !g.compound {
		return nil
	}
	key := v
	if key == "" {
		key = graphNode
	}
	return append([]string(nil), g.children[key]...)
}

func edgeKey(e Edge) string {
	name := e.Name
	if name == "" {
		name = defaultEdge
	}
	return e.V + edgeKeyDelim + e.W + edgeKeyDelim + name
}

func (g *Graph) SetEdge(v, w string, label *Label) {
	g.SetEdgeNamed(v, w, "", label)
}

func (g *Graph) SetEdgeNamed(v, w, name string, label *Label) {
	g.SetNode(v, nil)
	g.SetNode(w, nil)
	e := Edge{V: v, W: w, Name: name}
	key := edgeKey(e)
	if _, ok := g.edgeLabels[key]; ok {
		if label != nil {
			g.edgeLabels[key] = label
		}
		return
	}
	if label == nil {
		label = &Label{}
	}
	g.edgeLabels[key] = label
	g.edgeObjs[key] = e
	g.edgeOrder = append(g.edgeOrder, key)
}

func (g *Graph) HasEdge(v, w string) bool {
	if _, ok := g.edgeLabels[edgeKey(Edge{V: v, W: w})]; ok {
		return true
	}
	if !g.directed {
		_, ok := g.edgeLabels[edgeKey(Edge{V: w, W: v})]
		return ok
	}
	return false
}

func (g *Graph) Edge(v, w string) *Label {
	if l := g.edgeLabels[edgeKey(Edge{V: v, W: w})]; l != nil {
		return l
	}
	if !g.directed {
		return g.edgeLabels[edgeKey(Edge{V: w, W: v})]
	}
	return nil
}

func (g *Graph) EdgeNamed(v, w, name string) *Label {
	return g.edgeLabels[edgeKey(Edge{V: v, W: w, Name: name})]
}

func (g *Graph) Edges() []Edge {
	out := make([]Edge, 0, len(g.edgeOrder))
	for _, k := range g.edgeOrder {
		out = append(out, g.edgeObjs[k])
	}
	return out
}

func (g *Graph) RemoveEdge(v, w string) {
	if g.directed || g.HasEdge(v, w) && g.edgeObjs[edgeKey(Edge{V: v, W: w})].V == v {
		g.RemoveEdgeNamed(v, w, "")
		return
	}
	if !g.directed {
		g.RemoveEdgeNamed(w, v, "")
	}
}

func (g *Graph) RemoveEdgeNamed(v, w, name string) {
	key := edgeKey(Edge{V: v, W: w, Name: name})
	if _, ok := g.edgeLabels[key]; !ok {
		return
	}
	delete(g.edgeLabels, key)
	delete(g.edgeObjs, key)
	g.edgeOrder = removeString(g.edgeOrder, key)
}

func (g *Graph) OutEdges(v string) []Edge {
	var out []Edge
	for _, k := range g.edgeOrder {
		if e := g.edgeObjs[k]; e.V == v {
			out = append(out, e)
		}
	}
	return out
}

func (g *Graph) InEdges(v string) []Edge {
	var out []Edge
	for _, k := range g.edgeOrder {
		if e := g.edgeObjs[k]; e.W == v {
			out = append(out, e)
		}
	}
	return out
}

func (g *Graph) NodeEdges(v string) []Edge {
	out := g.OutEdges(v)
	seen := make(map[Edge]bool, len(out))
	for _, e := range out {
		seen[e] = true
	}
	for _, e := range g.InEdges(v) {
		if !seen[e] {
			out = append(out, e)
		}
	}
	return out
}

func (g *Graph) Neighbors(v string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, e := range g.edgeOrder {
		obj := g.edgeObjs[e]
		var other string
		if obj.V == v {
			other = obj.W
		} else if obj.W == v {
			other = obj.V
		} else {
			continue
		}
		if !seen[other] {
			seen[other] = true
			out = append(out, other)
		}
	}
	return out
}

func (g *Graph) Predecessors(v string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, e := range g.InEdges(v) {
		if !seen[e.V] {
			seen[e.V] = true
			out = append(out, e.V)
		}
	}
	return out
}

func (g *Graph) Successors(v string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, e := range g.OutEdges(v) {
		if !seen[e.W] {
			seen[e.W] = true
			out = append(out, e.W)
		}
	}
	return out
}

func (g *Graph) Sources() []string {
	var out []string
	for _, v := range g.nodeOrder {
		if len(g.InEdges(v)) == 0 {
			out = append(out, v)
		}
	}
	return out
}

func (g *Graph) Sinks() []string {
	var out []string
	for _, v := range g.nodeOrder {
		if len(g.OutEdges(v)) == 0 {
			out = append(out, v)
		}
	}
	return out
}

func (g *Graph) SetPath(edges []Edge, label *Label) {
	for _, e := range edges {
		g.SetEdgeNamed(e.V, e.W, e.Name, label)
	}
}

func removeString(list []string, s string) []string {
	for i, v := range list {
		if v == s {
			return append(list[:i], list[i+1:]...)
		}
	}
	return list
}

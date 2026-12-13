package dagre

import "math"

// Rank assigns ranks using the graph's configured ranker (network simplex by
// default).
func Rank(g *Graph) {
	ranker := ""
	if g.Graph() != nil {
		ranker = g.Graph().Ranker
	}
	switch ranker {
	case "longest-path":
		LongestPath(g)
	case "tight-tree":
		LongestPath(g)
		FeasibleTree(g)
	case "none":
		return
	case "forward-longest-path":
		ForwardLongest(g)
	default:
		NetworkSimplex(g)
	}
	minRank := 0
	have := false
	for _, v := range g.Nodes() {
		if len(g.InEdges(v)) == 0 && len(g.OutEdges(v)) == 0 {
			continue
		}
		if n := g.Node(v); n != nil {
			if !have || n.Rank < minRank {
				minRank = n.Rank
				have = true
			}
		}
	}
	for _, v := range g.Nodes() {
		if len(g.InEdges(v)) == 0 && len(g.OutEdges(v)) == 0 {
			if n := g.Node(v); n != nil {
				n.Rank = minRank
			}
		}
	}
}

func LongestPath(g *Graph) {
	visited := make(map[string]bool)
	var dfs func(string) int
	dfs = func(v string) int {
		n := g.Node(v)
		if visited[v] {
			return n.Rank
		}
		visited[v] = true
		best := math.MaxInt
		for _, e := range g.OutEdges(v) {
			label := g.EdgeNamed(e.V, e.W, e.Name)
			minlen := 1
			if label != nil {
				minlen = label.MinLen
			}
			if r := dfs(e.W) - minlen; r < best {
				best = r
			}
		}
		if best == math.MaxInt {
			best = 0
		}
		n.Rank = best
		return best
	}
	for _, v := range g.Sources() {
		dfs(v)
	}
}

func Slack(g *Graph, e Edge) float64 {
	label := g.EdgeNamed(e.V, e.W, e.Name)
	minlen := 1
	if label != nil {
		minlen = label.MinLen
	}
	return float64(g.Node(e.W).Rank - g.Node(e.V).Rank - minlen)
}

// FeasibleTree adjusts ranks until all edges are tight in a spanning tree.
func FeasibleTree(g *Graph) *Graph {
	tree := NewUndirected()
	nodes := g.Nodes()
	if len(nodes) == 0 {
		return tree
	}
	tree.SetNode(nodes[0], &Label{})
	size := g.NodeCount()
	for tightTree(tree, g) < size {
		e, ok := findMinSlackEdge(tree, g)
		if !ok {
			break
		}
		delta := Slack(g, e)
		if !tree.HasNode(e.V) {
			delta = -delta
		}
		for _, v := range tree.Nodes() {
			g.Node(v).Rank += int(math.Round(delta))
		}
	}
	return tree
}

func tightTree(tree, g *Graph) int {
	var dfs func(string)
	dfs = func(v string) {
		for _, e := range g.NodeEdges(v) {
			w := e.W
			if v == e.W {
				w = e.V
			}
			if !tree.HasNode(w) && Slack(g, e) == 0 {
				tree.SetNode(w, &Label{})
				tree.SetEdge(v, w, &Label{})
				dfs(w)
			}
		}
	}
	for _, v := range tree.Nodes() {
		dfs(v)
	}
	return tree.NodeCount()
}

func findMinSlackEdge(tree, g *Graph) (Edge, bool) {
	bestSlack := math.Inf(1)
	var best Edge
	found := false
	for _, e := range g.Edges() {
		if tree.HasNode(e.V) == tree.HasNode(e.W) {
			continue
		}
		if s := Slack(g, e); s < bestSlack {
			bestSlack, best, found = s, e, true
		}
	}
	return best, found
}

// NetworkSimplex ranks a DAG using the network simplex algorithm.
func NetworkSimplex(g *Graph) {
	g = Simplify(g)
	LongestPath(g)
	tree := FeasibleTree(g)
	initLowLim(tree)
	initCutValues(tree, g)
	for {
		e, ok := leaveEdge(tree)
		if !ok {
			break
		}
		f, ok := enterEdge(tree, g, e)
		if !ok {
			break
		}
		exchangeEdges(tree, g, e, f)
	}
}

func initCutValues(tree, g *Graph) {
	vs := Postorder(tree, tree.Nodes())
	if len(vs) > 0 {
		vs = vs[:len(vs)-1]
	}
	for _, v := range vs {
		child := tree.Node(v)
		if child == nil || child.Parent == "" {
			continue
		}
		e := tree.Edge(v, child.Parent)
		if e == nil {
			e = tree.Edge(child.Parent, v)
		}
		if e != nil {
			e.CutValue = calcCutValue(tree, g, v)
		}
	}
}

func calcCutValue(tree, g *Graph, child string) float64 {
	childLabel := tree.Node(child)
	parent := childLabel.Parent
	childIsTail := true
	graphEdge := g.Edge(child, parent)
	if graphEdge == nil {
		childIsTail = false
		graphEdge = g.Edge(parent, child)
	}
	if graphEdge == nil {
		return 0
	}
	cut := graphEdge.Weight
	inEdges := g.InEdges(child)
	outEdges := g.OutEdges(child)
	for i := 0; i < len(inEdges)+len(outEdges); i++ {
		var e Edge
		isOut := i >= len(inEdges)
		if isOut {
			e = outEdges[i-len(inEdges)]
			if e.W == child {
				continue
			}
		} else {
			e = inEdges[i]
		}
		other := e.V
		if isOut {
			other = e.W
		}
		if other == parent {
			continue
		}
		pointsToHead := isOut == childIsTail
		weight := 0.0
		if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil {
			weight = l.Weight
		}
		if pointsToHead {
			cut += weight
		} else {
			cut -= weight
		}
		if te := tree.Edge(child, other); te != nil {
			if pointsToHead {
				cut -= te.CutValue
			} else {
				cut += te.CutValue
			}
		}
	}
	return cut
}

func initLowLim(tree *Graph) {
	root := tree.Nodes()[0]
	visited := make(map[string]bool)
	next := 1
	var dfs func(string, string) int
	dfs = func(v, parent string) int {
		low := next
		visited[v] = true
		for _, w := range tree.Neighbors(v) {
			if !visited[w] {
				next = dfs(w, v)
			}
		}
		label := tree.Node(v)
		label.Low = low
		label.Lim = next
		next++
		label.Parent = parent
		return next
	}
	dfs(root, "")
}

func leaveEdge(tree *Graph) (Edge, bool) {
	for _, e := range tree.Edges() {
		if l := tree.EdgeNamed(e.V, e.W, e.Name); l != nil && l.CutValue < 0 {
			return e, true
		}
	}
	return Edge{}, false
}

func enterEdge(tree, g *Graph, edge Edge) (Edge, bool) {
	v, w := edge.V, edge.W
	if !g.HasEdge(v, w) {
		v, w = w, v
	}
	vLabel := tree.Node(v)
	wLabel := tree.Node(w)
	tailLabel := vLabel
	flip := false
	if vLabel.Lim > wLabel.Lim {
		tailLabel = wLabel
		flip = true
	}
	var candidates []Edge
	for _, e := range g.Edges() {
		if flip == isDescendant(tree.Node(e.V), tailLabel) && flip != isDescendant(tree.Node(e.W), tailLabel) {
			candidates = append(candidates, e)
		}
	}
	if len(candidates) == 0 {
		return Edge{}, false
	}
	best := candidates[0]
	for _, e := range candidates[1:] {
		if Slack(g, e) < Slack(g, best) {
			best = e
		}
	}
	return best, true
}

func exchangeEdges(tree, g *Graph, e, f Edge) {
	tree.RemoveEdge(e.V, e.W)
	tree.SetEdge(f.V, f.W, &Label{})
	initLowLim(tree)
	initCutValues(tree, g)
	updateRanks(tree, g)
}

func updateRanks(tree, g *Graph) {
	var root string
	for _, v := range tree.Nodes() {
		if tree.Node(v).Parent == "" {
			root = v
			break
		}
	}
	if root == "" {
		return
	}
	vs := Preorder(tree, []string{root})
	if len(vs) > 0 {
		vs = vs[1:]
	}
	for _, v := range vs {
		parent := tree.Node(v).Parent
		e := g.Edge(v, parent)
		flipped := false
		if e == nil {
			e = g.Edge(parent, v)
			flipped = true
		}
		if e == nil {
			continue
		}
		minlen := e.MinLen
		if flipped {
			g.Node(v).Rank = g.Node(parent).Rank + minlen
		} else {
			g.Node(v).Rank = g.Node(parent).Rank - minlen
		}
	}
}

func isDescendant(vLabel, rootLabel *Label) bool {
	if vLabel == nil || rootLabel == nil {
		return false
	}
	return rootLabel.Low <= vLabel.Lim && vLabel.Lim <= rootLabel.Lim
}

// Preorder returns DFS preorder of the graph.
func Preorder(g *Graph, roots []string) []string {
	var out []string
	visited := make(map[string]bool)
	var dfs func(string)
	dfs = func(v string) {
		if visited[v] {
			return
		}
		visited[v] = true
		out = append(out, v)
		for _, e := range g.OutEdges(v) {
			dfs(e.W)
		}
	}
	for _, v := range roots {
		dfs(v)
	}
	return out
}

// Postorder returns DFS postorder of the graph.
func Postorder(g *Graph, roots []string) []string {
	var out []string
	visited := make(map[string]bool)
	var dfs func(string)
	dfs = func(v string) {
		if visited[v] {
			return
		}
		visited[v] = true
		for _, e := range g.OutEdges(v) {
			dfs(e.W)
		}
		out = append(out, v)
	}
	for _, v := range roots {
		dfs(v)
	}
	return out
}

// ForwardLongest assigns every source rank 0 and each successor the longest
// incoming path. This matches Mermaid's class layout, where independent
// inheritance trees start on the same top rank.
func ForwardLongest(g *Graph) {
	indegree := make(map[string]int, g.NodeCount())
	for _, v := range g.Nodes() {
		indegree[v] = len(g.InEdges(v))
		if n := g.Node(v); n != nil {
			n.Rank = 0
		}
	}
	queue := make([]string, 0, g.NodeCount())
	for _, v := range g.Nodes() {
		if indegree[v] == 0 {
			queue = append(queue, v)
		}
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		vn := g.Node(v)
		if vn == nil {
			continue
		}
		for _, e := range g.OutEdges(v) {
			minLen := 1
			if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil && l.MinLen > 0 {
				minLen = l.MinLen
			}
			if rank := vn.Rank + minLen; g.Node(e.W) != nil && rank > g.Node(e.W).Rank {
				g.Node(e.W).Rank = rank
			}
			indegree[e.W]--
			if indegree[e.W] == 0 {
				queue = append(queue, e.W)
			}
		}
	}
}

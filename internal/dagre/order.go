package dagre

import "sort"

// Order assigns an order to each node within its rank using alternating
// barycenter sweeps. This is the non-compound subset of Dagre's ordering
// phase; cluster constraints are applied separately once subgraphs are ported.
func Order(g *Graph) {
	maxRank := MaxRank(g)
	if maxRank < 0 {
		return
	}
	layers := initialOrder(g, maxRank)
	assignOrder(g, layers)
	best := cloneLayers(layers)
	bestCC := CrossCount(g, layers)
	biasRight := true
	for i := 0; i < 8; i++ {
		if i%2 == 0 {
			sweep(g, layers, true, biasRight)
		} else {
			sweep(g, layers, false, biasRight)
		}
		assignOrder(g, layers)
		cc := CrossCount(g, layers)
		if cc <= bestCC {
			bestCC = cc
			best = cloneLayers(layers)
			if cc < bestCC {
				biasRight = !biasRight
			}
		}
	}
	assignOrder(g, best)
	placeClusterBorders(g, best)
}

func placeClusterBorders(g *Graph, layers [][]string) {
	for i, layer := range layers {
		var left, mid, right []string
		for _, v := range layer {
			n := g.Node(v)
			if n == nil {
				continue
			}
			switch n.BorderType {
			case "borderLeft":
				left = append(left, v)
			case "borderRight":
				right = append(right, v)
			default:
				mid = append(mid, v)
			}
		}
		layers[i] = append(append(left, mid...), right...)
	}
	assignOrder(g, layers)
}

func initialOrder(g *Graph, maxRank int) [][]string {
	layers := make([][]string, maxRank+1)
	visited := make(map[string]bool)
	var dfs func(string)
	dfs = func(v string) {
		if visited[v] {
			return
		}
		visited[v] = true
		n := g.Node(v)
		if n != nil && n.Rank >= 0 && n.Rank <= maxRank {
			layers[n.Rank] = append(layers[n.Rank], v)
		}
		for _, w := range g.Successors(v) {
			dfs(w)
		}
	}
	nodes := g.Nodes()
	sort.SliceStable(nodes, func(i, j int) bool {
		return g.Node(nodes[i]).Rank < g.Node(nodes[j]).Rank
	})
	for _, v := range nodes {
		dfs(v)
	}
	return layers
}

func assignOrder(g *Graph, layers [][]string) {
	for _, layer := range layers {
		for i, v := range layer {
			if n := g.Node(v); n != nil {
				n.Order = i
			}
		}
	}
}

func cloneLayers(layers [][]string) [][]string {
	out := make([][]string, len(layers))
	for i, layer := range layers {
		out[i] = append([]string(nil), layer...)
	}
	return out
}

func sweep(g *Graph, layers [][]string, down bool, biasRight bool) {
	if down {
		for rank := 1; rank < len(layers); rank++ {
			reorderLayer(g, layers, rank, g.InEdges, biasRight)
		}
	} else {
		for rank := len(layers) - 2; rank >= 0; rank-- {
			reorderLayer(g, layers, rank, g.OutEdges, biasRight)
		}
	}
}

func reorderLayer(g *Graph, layers [][]string, rank int, edges func(string) []Edge, biasRight bool) {
	layer := layers[rank]
	if len(layer) < 2 {
		return
	}
	type entry struct {
		v          string
		barycenter float64
		weight     float64
		index      int
		hasBary    bool
	}
	entries := make([]entry, 0, len(layer))
	for i, v := range layer {
		e := entry{v: v, index: i}
		var sum, weight float64
		for _, edge := range edges(v) {
			other := edge.V
			if other == v {
				other = edge.W
			}
			label := g.EdgeNamed(edge.V, edge.W, edge.Name)
			if label == nil {
				continue
			}
			sum += label.Weight * float64(g.Node(other).Order)
			weight += label.Weight
		}
		if weight > 0 {
			e.barycenter = sum / weight
			e.weight = weight
			e.hasBary = true
		}
		entries = append(entries, e)
	}
	var sortable []entry
	for _, e := range entries {
		if e.hasBary {
			sortable = append(sortable, e)
		}
	}
	sort.SliceStable(sortable, func(i, j int) bool {
		a, b := sortable[i], sortable[j]
		if a.barycenter != b.barycenter {
			return a.barycenter < b.barycenter
		}
		if biasRight {
			return a.index > b.index
		}
		return a.index < b.index
	})
	next := 0
	for i, e := range entries {
		if e.hasBary {
			layer[i] = sortable[next].v
			next++
		} else {
			layer[i] = e.v
		}
	}
	for i, e := range entries {
		layer[i] = e.v
	}
}

// CrossCount returns the weighted number of edge crossings in a layering.
func CrossCount(g *Graph, layering [][]string) int {
	cc := 0
	for i := 1; i < len(layering); i++ {
		cc += twoLayerCrossCount(g, layering[i-1], layering[i])
	}
	return cc
}

func twoLayerCrossCount(g *Graph, north, south []string) int {
	southPos := make(map[string]int, len(south))
	for i, v := range south {
		southPos[v] = i
	}
	type entry struct {
		pos    int
		weight float64
	}
	var entries []entry
	for _, v := range north {
		var local []entry
		for _, e := range g.OutEdges(v) {
			pos, ok := southPos[e.W]
			if !ok {
				continue
			}
			w := 1.0
			if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil {
				w = l.Weight
			}
			local = append(local, entry{pos: pos, weight: w})
		}
		sort.Slice(local, func(i, j int) bool { return local[i].pos < local[j].pos })
		entries = append(entries, local...)
	}
	firstIndex := 1
	for firstIndex < len(south) {
		firstIndex <<= 1
	}
	treeSize := 2*firstIndex - 1
	firstIndex--
	tree := make([]float64, treeSize)
	cc := 0.0
	for _, e := range entries {
		index := e.pos + firstIndex
		tree[index] += e.weight
		weightSum := 0.0
		for index > 0 {
			if index%2 == 1 {
				weightSum += tree[index+1]
			}
			index = (index - 1) >> 1
			tree[index] += e.weight
		}
		cc += e.weight * weightSum
	}
	return int(cc)
}

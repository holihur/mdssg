package dagre

import (
	"math"
	"sort"
)

// Position assigns X/Y coordinates to every node.
func Position(g *Graph) {
	g = AsNonCompoundGraph(g)
	positionY(g)
	for v, x := range positionX(g) {
		if n := g.Node(v); n != nil {
			n.X = x
		}
	}
}

func positionY(g *Graph) {
	layers := BuildLayerMatrix(g)
	ranksep := 0.0
	rankAlign := ""
	if g.Graph() != nil {
		ranksep = g.Graph().Ranksep
		rankAlign = g.Graph().RankAlign
	}
	prevY := 0.0
	for _, layer := range layers {
		maxHeight := 0.0
		for _, v := range layer {
			if n := g.Node(v); n != nil && n.Height > maxHeight {
				maxHeight = n.Height
			}
		}
		for _, v := range layer {
			n := g.Node(v)
			if n == nil {
				continue
			}
			switch rankAlign {
			case "top":
				n.Y = prevY + n.Height/2
			case "bottom":
				n.Y = prevY + maxHeight - n.Height/2
			default:
				n.Y = prevY + maxHeight/2
			}
		}
		prevY += maxHeight + ranksep
	}
}

type conflicts map[string]map[string]bool

func addConflict(c conflicts, v, w string) {
	if v > w {
		v, w = w, v
	}
	if c[v] == nil {
		c[v] = make(map[string]bool)
	}
	c[v][w] = true
}

func hasConflict(c conflicts, v, w string) bool {
	if v > w {
		v, w = w, v
	}
	return c[v] != nil && c[v][w]
}

func findType1Conflicts(g *Graph, layering [][]string) conflicts {
	c := conflicts{}
	visit := func(prev, layer []string) []string {
		k0, scanPos := 0, 0
		prevLen := len(prev)
		lastNode := ""
		if len(layer) > 0 {
			lastNode = layer[len(layer)-1]
		}
		for i, v := range layer {
			w := ""
			if n := g.Node(v); n != nil && n.Dummy != "" {
				for _, p := range g.Predecessors(v) {
					if pn := g.Node(p); pn != nil && pn.Dummy != "" {
						w = p
						break
					}
				}
			}
			k1 := prevLen
			if w != "" {
				k1 = g.Node(w).Order
			}
			if w != "" || v == lastNode {
				for _, scanNode := range layer[scanPos : i+1] {
					for _, u := range g.Predecessors(scanNode) {
						un := g.Node(u)
						sn := g.Node(scanNode)
						if un == nil || sn == nil {
							continue
						}
						if (un.Order < k0 || k1 < un.Order) && !(un.Dummy != "" && sn.Dummy != "") {
							addConflict(c, u, scanNode)
						}
					}
				}
				scanPos = i + 1
				k0 = k1
			}
		}
		return layer
	}
	for i := 1; i < len(layering); i++ {
		visit(layering[i-1], layering[i])
	}
	return c
}

type alignment struct {
	root  map[string]string
	align map[string]string
}

func verticalAlignment(g *Graph, layering [][]string, c conflicts, up bool) alignment {
	root := make(map[string]string)
	align := make(map[string]string)
	pos := make(map[string]int)
	for _, layer := range layering {
		for i, v := range layer {
			root[v], align[v], pos[v] = v, v, i
		}
	}
	for _, layer := range layering {
		prevIdx := -1
		for _, v := range layer {
			var ws []string
			if up {
				ws = g.Predecessors(v)
			} else {
				ws = g.Successors(v)
			}
			sort.SliceStable(ws, func(i, j int) bool { return pos[ws[i]] < pos[ws[j]] })
			mid := (len(ws) - 1) / 2
			for i := mid; i <= (len(ws)-1+1)/2 && i < len(ws); i++ {
				w := ws[i]
				if pos[w] > prevIdx && align[v] == v && !hasConflict(c, v, w) {
					align[w] = v
					root[v] = root[w]
					align[v] = root[v]
					prevIdx = pos[w]
				}
			}
		}
	}
	return alignment{root: root, align: align}
}

func horizontalCompaction(g *Graph, layering [][]string, a alignment, reverseSep bool) map[string]float64 {
	xs := make(map[string]float64)
	block := buildBlockGraph(g, layering, a.root, reverseSep)
	preds := func(v string) []string { return block.Predecessors(v) }
	succs := func(v string) []string { return block.Successors(v) }

	var pass1 func(string)
	pass1 = func(v string) {
		max := 0.0
		for _, e := range block.InEdges(v) {
			weight := 0.0
			if l := block.EdgeNamed(e.V, e.W, e.Name); l != nil {
				weight = l.Weight
			}
			if x := xs[e.V] + weight; x > max {
				max = x
			}
		}
		xs[v] = max
	}
	var pass2 func(string)
	pass2 = func(v string) {
		min := math.Inf(1)
		for _, e := range block.OutEdges(v) {
			weight := 0.0
			if l := block.EdgeNamed(e.V, e.W, e.Name); l != nil {
				weight = l.Weight
			}
			if x := xs[e.W] - weight; x < min {
				min = x
			}
		}
		if !math.IsInf(min, 1) && xs[v] < min {
			xs[v] = min
		}
	}
	iterate := func(set func(string), next func(string) []string) {
		stack := block.Nodes()
		visited := make(map[string]bool)
		for len(stack) > 0 {
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if visited[v] {
				set(v)
				continue
			}
			visited[v] = true
			stack = append(stack, v)
			stack = append(stack, next(v)...)
		}
	}
	iterate(pass1, preds)
	iterate(pass2, succs)
	for v, r := range a.root {
		xs[v] = xs[r]
	}
	return xs
}

func buildBlockGraph(g *Graph, layering [][]string, root map[string]string, reverseSep bool) *Graph {
	bg := NewGraph(false, false)
	nodesep, edgesep := 0.0, 0.0
	if g.Graph() != nil {
		nodesep, edgesep = g.Graph().Nodesep, g.Graph().Edgesep
	}
	for _, layer := range layering {
		prev := ""
		for _, v := range layer {
			rv, ok := root[v]
			if !ok {
				continue
			}
			bg.SetNode(rv, nil)
			if prev != "" {
				prevRoot := root[prev]
				w := separation(g, v, prev, nodesep, edgesep, reverseSep)
				if old := bg.Edge(prevRoot, rv); old != nil && old.Weight > w {
					w = old.Weight
				}
				bg.SetEdge(prevRoot, rv, &Label{Weight: w})
			}
			prev = v
		}
	}
	return bg
}

func separation(g *Graph, v, w string, nodesep, edgesep float64, reverseSep bool) float64 {
	vl, wl := g.Node(v), g.Node(w)
	if vl == nil || wl == nil {
		return 0
	}
	sum := vl.Width/2 + wl.Width/2
	delta := 0.0
	switch vl.LabelPos {
	case "l":
		delta = -vl.Width / 2
	case "r":
		delta = vl.Width / 2
	}
	if delta != 0 {
		if reverseSep {
			sum += delta
		} else {
			sum -= delta
		}
	}
	if vl.Dummy != "" {
		sum += edgesep / 2
	} else {
		sum += nodesep / 2
	}
	if wl.Dummy != "" {
		sum += edgesep / 2
	} else {
		sum += nodesep / 2
	}
	delta = 0
	switch wl.LabelPos {
	case "l":
		delta = wl.Width / 2
	case "r":
		delta = -wl.Width / 2
	}
	if delta != 0 {
		if reverseSep {
			sum += delta
		} else {
			sum -= delta
		}
	}
	return sum
}

func positionX(g *Graph) map[string]float64 {
	layering := BuildLayerMatrix(g)
	c := findType1Conflicts(g, layering)
	xss := make(map[string]map[string]float64)
	for _, vert := range []string{"u", "d"} {
		adj := layering
		if vert == "d" {
			adj = reverseLayers(layering)
		}
		for _, horiz := range []string{"l", "r"} {
			if horiz == "r" {
				adj = reverseInner(adj)
			}
			a := verticalAlignment(g, adj, c, vert == "u")
			xs := horizontalCompaction(g, adj, a, horiz == "r")
			if horiz == "r" {
				for v := range xs {
					xs[v] = -xs[v]
				}
			}
			xss[vert+horiz] = xs
		}
	}
	small := smallestWidth(g, xss)
	alignCoordinates(xss, small)
	return balanceX(xss)
}

func reverseLayers(layers [][]string) [][]string {
	out := make([][]string, len(layers))
	for i := range layers {
		out[i] = append([]string(nil), layers[len(layers)-1-i]...)
	}
	return out
}

func reverseInner(layers [][]string) [][]string {
	out := make([][]string, len(layers))
	for i, layer := range layers {
		out[i] = append([]string(nil), layer...)
		for l, r := 0, len(out[i])-1; l < r; l, r = l+1, r-1 {
			out[i][l], out[i][r] = out[i][r], out[i][l]
		}
	}
	return out
}

func smallestWidth(g *Graph, xss map[string]map[string]float64) map[string]float64 {
	var best map[string]float64
	minWidth := math.Inf(1)
	for _, xs := range xss {
		min, max := math.Inf(1), math.Inf(-1)
		for v, x := range xs {
			w := 0.0
			if n := g.Node(v); n != nil {
				w = n.Width
			}
			min = math.Min(min, x-w/2)
			max = math.Max(max, x+w/2)
		}
		if max-min < minWidth {
			minWidth = max - min
			best = xs
		}
	}
	return best
}

func alignCoordinates(xss map[string]map[string]float64, alignTo map[string]float64) {
	min, max := math.Inf(1), math.Inf(-1)
	for _, x := range alignTo {
		min = math.Min(min, x)
		max = math.Max(max, x)
	}
	for _, vert := range []string{"u", "d"} {
		for _, horiz := range []string{"l", "r"} {
			key := vert + horiz
			xs := xss[key]
			if xs == nil {
				continue
			}
			xmin, xmax := math.Inf(1), math.Inf(-1)
			for _, x := range xs {
				xmin = math.Min(xmin, x)
				xmax = math.Max(xmax, x)
			}
			delta := min - xmin
			if horiz != "l" {
				delta = max - xmax
			}
			if delta != 0 {
				for v := range xs {
					xs[v] += delta
				}
			}
		}
	}
}

func balanceX(xss map[string]map[string]float64) map[string]float64 {
	ul := xss["ul"]
	out := make(map[string]float64, len(ul))
	for v := range ul {
		vals := make([]float64, 0, 4)
		for _, key := range []string{"ul", "ur", "dl", "dr"} {
			if xs := xss[key]; xs != nil {
				vals = append(vals, xs[v])
			}
		}
		sort.Float64s(vals)
		if len(vals) >= 3 {
			out[v] = (vals[1] + vals[2]) / 2
		} else if len(vals) > 0 {
			out[v] = vals[len(vals)/2]
		}
	}
	return out
}

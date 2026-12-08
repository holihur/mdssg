package dagre

// NormalizeEdges splits long edges into chains of dummy nodes so every edge
// spans exactly one rank.
func NormalizeEdges(g *Graph) {
	g.DummyChains = nil
	edges := g.Edges()
	for _, e := range edges {
		normalizeEdge(g, e)
	}
}

func normalizeEdge(g *Graph, e Edge) {
	v := e.V
	vNode := g.Node(v)
	wNode := g.Node(e.W)
	if vNode == nil || wNode == nil {
		return
	}
	vRank, wRank := vNode.Rank, wNode.Rank
	label := g.EdgeNamed(e.V, e.W, e.Name)
	if label == nil {
		label = &Label{}
	}
	labelRank := label.LabelRank
	if wRank == vRank+1 {
		return
	}
	g.RemoveEdgeNamed(e.V, e.W, e.Name)
	v = e.V
	i := 0
	for vRank++; vRank < wRank; vRank++ {
		label.Points = nil
		attrs := &Label{
			Width: 0, Height: 0,
			EdgeLabel: label,
			EdgeObj:   &e,
			Rank:      vRank,
		}
		dummy := AddDummyNode(g, "edge", attrs, "_d")
		if vRank == labelRank {
			attrs.Width = label.Width
			attrs.Height = label.Height
			attrs.Dummy = "edge-label"
			attrs.LabelPos = label.LabelPos
		}
		g.SetEdgeNamed(v, dummy, e.Name, &Label{Weight: label.Weight})
		if i == 0 {
			g.DummyChains = append(g.DummyChains, dummy)
		}
		v = dummy
		i++
	}
	g.SetEdgeNamed(v, e.W, e.Name, &Label{Weight: label.Weight})
}

// DenormalizeEdges undoes NormalizeEdges and restores edge bend points.
func DenormalizeEdges(g *Graph) {
	for _, v := range g.DummyChains {
		node := g.Node(v)
		if node == nil || node.EdgeLabel == nil || node.EdgeObj == nil {
			continue
		}
		orig := node.EdgeLabel
		edgeObj := *node.EdgeObj
		g.SetEdgeNamed(edgeObj.V, edgeObj.W, edgeObj.Name, orig)
		for node != nil && node.Dummy != "" {
			succ := g.Successors(v)
			if len(succ) == 0 {
				break
			}
			w := succ[0]
			g.RemoveNode(v)
			orig.Points = append(orig.Points, Point{X: node.X, Y: node.Y})
			if node.Dummy == "edge-label" {
				orig.X = node.X
				orig.Y = node.Y
				orig.Width = node.Width
				orig.Height = node.Height
			}
			v = w
			node = g.Node(v)
		}
	}
}

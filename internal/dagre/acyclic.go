package dagre

// RunAcyclic removes cycles by reversing feedback edges; UndoAcyclic restores
// them after layout.
func RunAcyclic(g *Graph) {
	var fas []Edge
	if g.Graph() != nil && g.Graph().Data != nil && g.Graph().Data["acyclicer"] == "greedy" {
		fas = greedyFAS(g)
	} else {
		fas = dfsFAS(g)
	}
	for _, e := range fas {
		label := g.EdgeNamed(e.V, e.W, e.Name)
		g.RemoveEdgeNamed(e.V, e.W, e.Name)
		if label == nil {
			label = &Label{}
		}
		label.ForwardName = e.Name
		label.Reversed = true
		g.SetEdgeNamed(e.W, e.V, UniqueID("rev"), label)
	}
}

func dfsFAS(g *Graph) []Edge {
	var fas []Edge
	visited := make(map[string]bool)
	stack := make(map[string]bool)
	var dfs func(string)
	dfs = func(v string) {
		if visited[v] {
			return
		}
		visited[v] = true
		stack[v] = true
		for _, e := range g.OutEdges(v) {
			if stack[e.W] {
				fas = append(fas, e)
			} else {
				dfs(e.W)
			}
		}
		delete(stack, v)
	}
	for _, v := range g.Sources() {
		dfs(v)
	}
	for _, v := range g.Nodes() {
		dfs(v)
	}
	return fas
}

// greedyFAS is a simplified version of Eades/Lin/Smyth; it is only used when
// the graph explicitly asks for the greedy acyclicer.
func greedyFAS(g *Graph) []Edge {
	if g.NodeCount() <= 1 {
		return nil
	}
	// Fall back to DFS until the weighted bucket implementation is ported.
	return dfsFAS(g)
}

// UndoAcyclic restores reversed edges and their original labels.
func UndoAcyclic(g *Graph) {
	for _, e := range g.Edges() {
		label := g.EdgeNamed(e.V, e.W, e.Name)
		if label == nil || !label.Reversed {
			continue
		}
		g.RemoveEdgeNamed(e.V, e.W, e.Name)
		label.Reversed = false
		forward := label.ForwardName
		label.ForwardName = ""
		g.SetEdgeNamed(e.W, e.V, forward, label)
	}
}

package dagre

import "math"

// RunNesting makes a compound graph connected and creates border nodes for
// clusters so they can be ranked as first-class containers.
func RunNesting(g *Graph) {
	if !g.IsCompound() {
		return
	}
	root := AddDummyNode(g, "root", &Label{}, "_root")
	depths := treeDepths(g)
	height := 0
	for _, d := range depths {
		if d > height {
			height = d
		}
	}
	height--
	nodeSep := 2*height + 1
	g.Graph().NestingRoot = root
	for _, e := range g.Edges() {
		if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil {
			l.MinLen *= nodeSep
		}
	}
	weight := sumWeights(g) + 1
	for _, child := range g.Children("") {
		nestingDFS(g, root, nodeSep, weight, height, depths, child)
	}
	g.Graph().NodeRankFactor = nodeSep
}

func nestingDFS(g *Graph, root string, nodeSep int, weight float64, height int, depths map[string]int, v string) {
	children := g.Children(v)
	if len(children) == 0 {
		if v != root {
			g.SetEdgeNamed(root, v, "", &Label{Weight: 0, MinLen: nodeSep})
		}
		return
	}
	top := AddDummyNode(g, "border", &Label{}, "_bt")
	bottom := AddDummyNode(g, "border", &Label{}, "_bb")
	label := g.Node(v)
	g.SetParent(top, v)
	label.BorderTop = top
	g.SetParent(bottom, v)
	label.BorderBottom = bottom
	for _, child := range children {
		nestingDFS(g, root, nodeSep, weight, height, depths, child)
		childNode := g.Node(child)
		childTop := child
		if childNode.BorderTop != "" {
			childTop = childNode.BorderTop
		}
		childBottom := child
		if childNode.BorderBottom != "" {
			childBottom = childNode.BorderBottom
		}
		thisWeight := 2 * weight
		if childNode.BorderTop != "" {
			thisWeight = weight
		}
		minlen := height - depths[v] + 1
		if childTop != childBottom {
			minlen = 1
		}
		g.SetEdgeNamed(top, childTop, "", &Label{Weight: thisWeight, MinLen: minlen, NestingEdge: true})
		g.SetEdgeNamed(childBottom, bottom, "", &Label{Weight: thisWeight, MinLen: minlen, NestingEdge: true})
	}
	if g.Parent(v) == "" {
		g.SetEdgeNamed(root, top, "", &Label{Weight: 0, MinLen: height + depths[v]})
	}
}

func treeDepths(g *Graph) map[string]int {
	depths := make(map[string]int)
	var dfs func(string, int)
	dfs = func(v string, depth int) {
		for _, child := range g.Children(v) {
			dfs(child, depth+1)
		}
		depths[v] = depth
	}
	for _, v := range g.Children("") {
		dfs(v, 1)
	}
	return depths
}

func sumWeights(g *Graph) float64 {
	sum := 0.0
	for _, e := range g.Edges() {
		if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil {
			sum += l.Weight
		}
	}
	return sum
}

// CleanupNesting removes the synthetic nesting root and nesting edges.
func CleanupNesting(g *Graph) {
	root := g.Graph().NestingRoot
	if root != "" {
		g.RemoveNode(root)
		g.Graph().NestingRoot = ""
	}
	for _, e := range g.Edges() {
		if l := g.EdgeNamed(e.V, e.W, e.Name); l != nil && l.NestingEdge {
			g.RemoveEdgeNamed(e.V, e.W, e.Name)
		}
	}
}

// AssignRankMinMax records cluster vertical bounds from border nodes.
func AssignRankMinMax(g *Graph) {
	maxRank := 0
	for _, v := range g.Nodes() {
		n := g.Node(v)
		if n == nil || n.BorderTop == "" || n.BorderBottom == "" {
			continue
		}
		n.MinRank = g.Node(n.BorderTop).Rank
		n.MaxRank = g.Node(n.BorderBottom).Rank
		if n.MaxRank > maxRank {
			maxRank = n.MaxRank
		}
	}
}

// AddBorderSegments creates left/right border chains for each cluster rank.
func AddBorderSegments(g *Graph) {
	var dfs func(string)
	dfs = func(v string) {
		children := g.Children(v)
		for _, child := range children {
			dfs(child)
		}
		n := g.Node(v)
		if n == nil || n.MinRank == 0 && n.MaxRank == 0 && n.BorderTop == "" {
			return
		}
		if n.MaxRank >= n.MinRank && (n.MinRank != 0 || n.MaxRank != 0) {
			n.BorderLeft = make([]string, n.MaxRank+1)
			n.BorderRight = make([]string, n.MaxRank+1)
			for rank := n.MinRank; rank <= n.MaxRank; rank++ {
				addClusterBorder(g, "borderLeft", "_bl", v, n, rank)
				addClusterBorder(g, "borderRight", "_br", v, n, rank)
			}
		}
	}
	for _, v := range g.Children("") {
		dfs(v)
	}
}

func addClusterBorder(g *Graph, prop, prefix, parent string, parentLabel *Label, rank int) {
	label := &Label{Width: 0, Height: 0, Rank: rank, BorderType: prop}
	var prev string
	if prop == "borderLeft" && rank-1 >= 0 && rank-1 < len(parentLabel.BorderLeft) {
		prev = parentLabel.BorderLeft[rank-1]
	}
	if prop == "borderRight" && rank-1 >= 0 && rank-1 < len(parentLabel.BorderRight) {
		prev = parentLabel.BorderRight[rank-1]
	}
	curr := AddDummyNode(g, "border", label, prefix)
	if prop == "borderLeft" {
		parentLabel.BorderLeft[rank] = curr
	} else {
		parentLabel.BorderRight[rank] = curr
	}
	g.SetParent(curr, parent)
	if prev != "" {
		g.SetEdge(prev, curr, &Label{Weight: 1})
	}
}

type postorderNum struct{ low, lim int }

// ParentDummyChains assigns long-edge dummies to the cluster path they cross.
func ParentDummyChains(g *Graph) {
	nums := postorderCluster(g)
	for _, v := range g.DummyChains {
		node := g.Node(v)
		if node == nil || node.EdgeObj == nil {
			continue
		}
		path, lca := findDummyPath(g, nums, node.EdgeObj.V, node.EdgeObj.W)
		pathIdx := 0
		ascending := true
		for v != node.EdgeObj.W {
			cur := g.Node(v)
			if cur == nil {
				break
			}
			var pathV string
			if pathIdx < len(path) {
				pathV = path[pathIdx]
			}
			if ascending {
				for pathV != lca && pathIdx < len(path) && g.Node(pathV) != nil && g.Node(pathV).MaxRank < cur.Rank {
					pathIdx++
					if pathIdx < len(path) {
						pathV = path[pathIdx]
					}
				}
				if pathV == lca {
					ascending = false
				}
			}
			if !ascending {
				for pathIdx < len(path)-1 && g.Node(path[pathIdx+1]) != nil && g.Node(path[pathIdx+1]).MinRank <= cur.Rank {
					pathIdx++
				}
				if pathIdx < len(path) {
					pathV = path[pathIdx]
				}
			}
			if pathV != "" {
				g.SetParent(v, pathV)
			}
			succ := g.Successors(v)
			if len(succ) == 0 {
				break
			}
			v = succ[0]
		}
	}
}

func findDummyPath(g *Graph, nums map[string]postorderNum, v, w string) ([]string, string) {
	var vPath, wPath []string
	low := nums[v].low
	if nums[w].low < low {
		low = nums[w].low
	}
	lim := nums[v].lim
	if nums[w].lim > lim {
		lim = nums[w].lim
	}
	parent := v
	for {
		parent = g.Parent(parent)
		vPath = append(vPath, parent)
		if !(parent != "" && (nums[parent].low > low || lim > nums[parent].lim)) {
			break
		}
	}
	lca := parent
	wParent := w
	for {
		wParent = g.Parent(wParent)
		if wParent == lca || wParent == "" {
			break
		}
		wPath = append(wPath, wParent)
	}
	for i, j := 0, len(wPath)-1; i < j; i, j = i+1, j-1 {
		wPath[i], wPath[j] = wPath[j], wPath[i]
	}
	return append(vPath, wPath...), lca
}

func postorderCluster(g *Graph) map[string]postorderNum {
	out := make(map[string]postorderNum)
	lim := 0
	var dfs func(string)
	dfs = func(v string) {
		low := lim
		for _, child := range g.Children(v) {
			dfs(child)
		}
		out[v] = postorderNum{low: low, lim: lim}
		lim++
	}
	for _, v := range g.Children("") {
		dfs(v)
	}
	return out
}

// RemoveBorderNodes computes cluster boxes then removes border nodes.
func RemoveBorderNodes(g *Graph) {
	for _, v := range g.Nodes() {
		n := g.Node(v)
		if n == nil || len(g.Children(v)) == 0 || n.BorderTop == "" || n.BorderBottom == "" {
			continue
		}
		top, bottom := g.Node(n.BorderTop), g.Node(n.BorderBottom)
		if top == nil || bottom == nil || len(n.BorderLeft) == 0 || len(n.BorderRight) == 0 {
			continue
		}
		left := g.Node(n.BorderLeft[len(n.BorderLeft)-1])
		right := g.Node(n.BorderRight[len(n.BorderRight)-1])
		if left == nil || right == nil {
			continue
		}
		n.Width = math.Abs(right.X - left.X)
		n.Height = math.Abs(bottom.Y - top.Y)
		n.X = left.X + n.Width/2
		n.Y = top.Y + n.Height/2
	}
	for _, v := range append([]string(nil), g.Nodes()...) {
		if n := g.Node(v); n != nil && n.Dummy == "border" {
			g.RemoveNode(v)
		}
	}
}

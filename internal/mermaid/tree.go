package mermaid

import (
	"strconv"
	"strings"
)

type treeNode struct {
	label    string
	depth    int
	children []*treeNode
	x, y     float64
	w, h     float64
}

func splitTreeViewLine(raw string) (int, string) {
	line := strings.TrimRight(raw, "\r")
	for _, marker := range []string{"├──", "└──", "├─", "└─"} {
		if idx := strings.Index(line, marker); idx >= 0 {
			prefix := line[:idx]
			return strings.Count(prefix, "│"), strings.TrimSpace(line[idx+len(marker):])
		}
	}
	return len(line) - len(strings.TrimLeft(line, " \t")), strings.TrimSpace(line)
}

func cleanTreeViewLabel(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "##"); idx >= 0 {
		desc := strings.TrimSpace(s[idx+2:])
		if desc != "" {
			s = strings.TrimSpace(s[:idx]) + " — " + desc
		} else {
			s = strings.TrimSpace(s[:idx])
		}
	}
	for {
		idx := strings.Index(s, ":::")
		if idx < 0 {
			break
		}
		end := idx + 3
		for end < len(s) && s[end] != ' ' && s[end] != '\t' {
			end++
		}
		s = strings.TrimSpace(s[:idx] + " " + s[end:])
	}
	for {
		idx := strings.Index(s, "icon(")
		if idx < 0 {
			break
		}
		end := strings.IndexByte(s[idx:], ')')
		if end < 0 {
			break
		}
		s = strings.TrimSpace(s[:idx] + " " + s[idx+end+1:])
	}
	s = unquote(s)
	return strings.TrimSpace(s)
}

func cleanTreeLabel(s string) string {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "::icon(") {
		return ""
	}
	patterns := []struct{ open, close string }{
		{"((", "))"},
		{"[[", "]]"},
		{"{{", "}}"},
		{"((", "))"},
		{"[[", "]]"},
		{"[", "]"},
		{"(", ")"},
		{"{", "}"},
		{"))", "(("},
		{")", "("},
	}
	for _, p := range patterns {
		i := strings.Index(s, p.open)
		if i < 0 {
			continue
		}
		j := strings.LastIndex(s, p.close)
		if j <= i+len(p.open) {
			continue
		}
		body := strings.TrimSpace(s[i+len(p.open) : j])
		if body != "" {
			s = body
			break
		}
	}
	s = unquote(s)
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "`", "")
	return cleanVisibleText(strings.TrimSpace(s))
}

func parseTree(src string) (*Scene, error) {
	treeView := strings.Contains(strings.ToLower(src), "treeview")
	var roots []*treeNode
	var stack []*treeNode
	lines := strings.Split(src, "\n")
	for li := 0; li < len(lines); li++ {
		raw := lines[li]
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "%%") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		label := strings.TrimSpace(raw)
		if !treeView {
			for strings.Count(label, "[") > strings.Count(label, "]") && li+1 < len(lines) {
				li++
				label += "\n" + strings.TrimSpace(lines[li])
			}
		}
		if strings.HasPrefix(strings.ToLower(label), "mindmap") || strings.HasPrefix(strings.ToLower(label), "treeview") {
			continue
		}
		if treeView {
			indent, label = splitTreeViewLine(raw)
			label = cleanTreeViewLabel(label)
		} else {
			if strings.HasPrefix(strings.TrimSpace(label), ":::") {
				continue
			}
			label = stripStyleClass(cleanTreeLabel(label))
		}
		if label == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(label), ")))") ||
			strings.HasPrefix(strings.TrimSpace(label), "!!!") ||
			strings.HasPrefix(strings.TrimSpace(label), "@@@") {
			return nil, diagnose("mindmap", li+1, "invalid mindmap node %q", label)
		}
		n := &treeNode{label: label, depth: indent}
		for len(stack) > 0 && stack[len(stack)-1].depth >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			roots = append(roots, n)
		} else {
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, n)
		}
		stack = append(stack, n)
	}
	if len(roots) == 0 {
		return nil, errEmpty("tree")
	}
	const (
		margin = 24.0
		levelW = 170.0
		rowH   = 42.0
	)
	scene := &Scene{}
	nextY := margin
	var place func(n *treeNode, depth int)
	place = func(n *treeNode, depth int) {
		n.depth = depth
		n.w = maxFloat(90, textWidth(n.label, 12)+28)
		n.h = 32
		n.x = margin + float64(depth)*levelW
		if len(n.children) == 0 {
			n.y = nextY
			nextY += rowH
			return
		}
		for _, c := range n.children {
			place(c, depth+1)
		}
		n.y = (n.children[0].y + n.children[len(n.children)-1].y) / 2
	}
	for _, r := range roots {
		place(r, 0)
	}
	var draw func(n *treeNode)
	draw = func(n *treeNode) {
		left, top := n.x, n.y-n.h/2
		nodeID := "tree-" + strconv.Itoa(len(scene.Nodes))
		scene.Nodes = append(scene.Nodes, SceneNode{ID: nodeID, Label: n.label, X: n.x + n.w/2, Y: n.y, W: n.w, H: n.h})
		fill, stroke, strokeSize := ColorSurface, ColorSurface, 0.0
		if treeView {
			stroke, strokeSize = ColorBorder, 1.2
		}
		scene.addRect(Rect{X: left, Y: top, W: n.w, H: n.h, RX: n.h / 2, Fill: fill, Stroke: stroke, StrokeSize: strokeSize})
		scene.addText(Text{X: left + n.w/2, Y: top + n.h/2 + 4, Content: n.label, Size: 12, Anchor: AnchorMiddle, Color: ColorText})
		for _, c := range n.children {
			scene.addLine(Line{X1: left + n.w, Y1: n.y, X2: c.x, Y2: c.y, Stroke: ColorBorder, Width: 1.2})
			before := len(scene.Nodes)
			draw(c)
			if before < len(scene.Nodes) {
				scene.Edges = append(scene.Edges, SceneEdge{From: nodeID, To: scene.Nodes[before].ID})
			}
		}
	}
	for _, r := range roots {
		draw(r)
	}
	maxX := 0.0
	var walk func(*treeNode)
	walk = func(n *treeNode) {
		maxX = maxFloat(maxX, n.x+n.w)
		for _, c := range n.children {
			walk(c)
		}
	}
	for _, r := range roots {
		walk(r)
	}
	scene.Width = maxX + margin
	scene.Height = nextY + margin
	scene.fit()
	return scene, nil
}

package mermaid

import (
	"strings"
)

type treeNode struct {
	label    string
	depth    int
	children []*treeNode
	x, y     float64
	w, h     float64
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
		{"((", "))"},
		{"[", "]"},
		{"(", ")"},
		{"{", "}"},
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
	return strings.TrimSpace(s)
}

func parseTree(src string) (*Scene, error) {
	var roots []*treeNode
	var stack []*treeNode
	for _, raw := range strings.Split(src, "\n") {
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "%%") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		label := strings.TrimSpace(raw)
		if strings.HasPrefix(strings.ToLower(label), "mindmap") || strings.HasPrefix(strings.ToLower(label), "treeview") {
			continue
		}
		label = cleanTreeLabel(label)
		if label == "" {
			continue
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
		scene.addRect(Rect{X: left, Y: top, W: n.w, H: n.h, RX: n.h / 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		scene.addText(Text{X: left + n.w/2, Y: top + n.h/2 + 4, Content: n.label, Size: 12, Anchor: AnchorMiddle, Color: ColorText})
		for _, c := range n.children {
			scene.addLine(Line{X1: left + n.w, Y1: n.y, X2: c.x, Y2: c.y, Stroke: ColorBorder, Width: 1.2})
			draw(c)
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

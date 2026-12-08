package mermaid

import "strings"

type ishikawaNode struct {
	label    string
	depth    int
	children []*ishikawaNode
}

func parseIshikawa(src string) (*Scene, error) {
	var lines []string
	for _, raw := range strings.Split(src, "\n") {
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "%%") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(raw)), "ishikawa") {
			continue
		}
		lines = append(lines, raw)
	}
	if len(lines) == 0 {
		return nil, errEmpty("ishikawa")
	}
	rootIndent := len(lines[0]) - len(strings.TrimLeft(lines[0], " \t"))
	root := &ishikawaNode{label: strings.TrimSpace(lines[0])}
	var stack []*ishikawaNode
	stack = append(stack, root)
	for _, raw := range lines[1:] {
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		label := strings.TrimSpace(raw)
		if label == "" {
			continue
		}
		n := &ishikawaNode{label: label, depth: indent}
		for len(stack) > 1 && stack[len(stack)-1].depth >= indent {
			stack = stack[:len(stack)-1]
		}
		parent := stack[len(stack)-1]
		// The root has no depth; the first child level is measured relative to it.
		if len(stack) == 1 && indent > rootIndent {
			parent = root
		}
		parent.children = append(parent.children, n)
		stack = append(stack, n)
	}
	if len(root.children) == 0 {
		return nil, errEmpty("ishikawa")
	}
	const (
		margin = 30.0
		spineY = 200.0
		slotW  = 170.0
	)
	scene := &Scene{}
	scene.addText(Text{X: margin + 40, Y: spineY, Content: root.label, Size: 13, Bold: true, Anchor: AnchorEnd, Color: ColorText})
	scene.addLine(Line{X1: margin, Y1: spineY, X2: margin + 280, Y2: spineY, Stroke: ColorText, Width: 2})
	scene.Nodes = append(scene.Nodes, SceneNode{ID: "ishikawa-root", Label: root.label, X: margin + 40, Y: spineY})
	for i, cat := range root.children {
		x := margin + 60 + float64(i)*slotW
		up := i%2 == 0
		dir := 1.0
		if up {
			dir = -1
		}
		scene.addLine(Line{X1: x, Y1: spineY, X2: x + 18, Y2: spineY + dir*72, Stroke: ColorMuted, Width: 1.2})
		scene.addText(Text{X: x + 22, Y: spineY + dir*78, Content: cat.label, Size: 11, Bold: true, Color: ColorMuted})
		catID := "ishikawa-" + sanitizeID(cat.label)
		scene.Nodes = append(scene.Nodes, SceneNode{ID: catID, Label: cat.label, X: x + 22, Y: spineY + dir*78})
		scene.Edges = append(scene.Edges, SceneEdge{From: "ishikawa-root", To: catID})
		drawIshikawaCauses(scene, cat, catID, x+22, spineY+dir*90, dir, 0)
	}
	scene.Width = margin*2 + 60 + float64(len(root.children))*slotW
	scene.Height = 430
	scene.fit()
	return scene, nil
}

func drawIshikawaCauses(scene *Scene, n *ishikawaNode, parentID string, x, y, dir float64, depth int) {
	for i, child := range n.children {
		cy := y + dir*float64(i)*18
		scene.addLine(Line{X1: x, Y1: cy, X2: x + 16, Y2: cy, Stroke: ColorBorder, Width: 1})
		scene.addText(Text{X: x + 20, Y: cy + 3, Content: child.label, Size: 10, Color: ColorText})
		id := parentID + "-" + sanitizeID(child.label)
		scene.Nodes = append(scene.Nodes, SceneNode{ID: id, Label: child.label, X: x + 20, Y: cy})
		scene.Edges = append(scene.Edges, SceneEdge{From: parentID, To: id})
		if len(child.children) > 0 && depth < 2 {
			drawIshikawaCauses(scene, child, id, x+24, cy+dir*14, dir, depth+1)
		}
	}
}

package mermaid

import (
	"strconv"
	"strings"
)

type treemapNode struct {
	label    string
	value    float64
	depth    int
	children []*treemapNode
	parent   *treemapNode
	x, y     float64
	w, h     float64
}

func parseTreemap(src string) (*Scene, error) {
	var roots []*treemapNode
	stack := []*treemapNode{}
	lines := strings.Split(src, "\n")
	for i, raw := range lines {
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "%%") {
			continue
		}
		line := strings.TrimSpace(raw)
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "treemap") || strings.HasPrefix(lower, "title ") ||
			strings.HasPrefix(lower, "classdef ") || strings.HasPrefix(lower, "class ") ||
			strings.HasPrefix(lower, "style ") {
			continue
		}
		if idx := strings.Index(line, ":::"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		labelPart, valuePart, hasValue := splitTreemapLine(line)
		label := unquote(strings.TrimSpace(labelPart))
		if label == "" {
			return nil, diagnose("treemap", i+1, "empty treemap label")
		}
		n := &treemapNode{label: label, depth: indent}
		if hasValue {
			v, err := strconv.ParseFloat(strings.TrimSpace(valuePart), 64)
			if err != nil || v <= 0 {
				return nil, diagnose("treemap", i+1, "invalid treemap value %q", valuePart)
			}
			n.value = v
		}
		for len(stack) > 0 && stack[len(stack)-1].depth >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			n.parent = stack[len(stack)-1]
			n.parent.children = append(n.parent.children, n)
		} else {
			roots = append(roots, n)
		}
		stack = append(stack, n)
	}
	if len(roots) == 0 {
		return nil, diagnose("treemap", headerLine(src), "empty treemap")
	}
	for _, r := range roots {
		if r.value == 0 {
			r.value = treemapSum(r)
		}
		if r.value <= 0 {
			return nil, diagnose("treemap", headerLine(src), "treemap root %q has no positive values", r.label)
		}
	}
	total := 0.0
	for _, r := range roots {
		total += r.value
	}
	const (
		margin = 20.0
		width  = 620.0
		height = 320.0
	)
	scene := &Scene{}
	x := margin
	for i, r := range roots {
		w := width * r.value / total
		if i == len(roots)-1 {
			w = margin + width - x
		}
		if w < 90 {
			w = 90
		}
		r.x, r.y, r.w, r.h = x, margin, w, height
		drawTreemapNode(scene, r, true, i)
		x += w
	}
	scene.Width = margin*2 + width
	scene.Height = margin*2 + height
	scene.fit()
	return scene, nil
}

func splitTreemapLine(line string) (label, value string, hasValue bool) {
	quote := byte(0)
	colon := -1
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == ':' {
			colon = i
			break
		}
	}
	if colon < 0 {
		return line, "", false
	}
	return line[:colon], line[colon+1:], true
}

func treemapSum(n *treemapNode) float64 {
	if len(n.children) == 0 {
		return n.value
	}
	sum := 0.0
	for _, c := range n.children {
		if c.value == 0 {
			c.value = treemapSum(c)
		}
		sum += c.value
	}
	return sum
}

func drawTreemapNode(scene *Scene, n *treemapNode, root bool, colorIndex int) {
	header := 24.0
	if n.children == nil {
		header = 0
	}
	scene.addRect(Rect{X: n.x + 3, Y: n.y + 3, W: n.w - 6, H: n.h - 6, RX: 4,
		Fill: ColorSurface, FillHex: piePalette[colorIndex%len(piePalette)], Stroke: ColorBorder, StrokeSize: 1})
	if header > 0 || n.value > 0 {
		scene.addText(Text{X: n.x + 10, Y: n.y + 18, Content: n.label, Size: 12, Bold: true, Color: ColorSurfaceAlt})
	}
	if len(n.children) == 0 {
		scene.addText(Text{X: n.x + 10, Y: n.y + n.h - 10, Content: strconv.FormatFloat(n.value, 'f', -1, 64), Size: 10, Color: ColorSurfaceAlt})
		scene.Nodes = append(scene.Nodes, SceneNode{ID: treemapID(n), Label: n.label, X: n.x + n.w/2, Y: n.y + n.h/2, W: n.w, H: n.h})
		return
	}
	contentX := n.x + 4
	contentY := n.y + header
	contentW := n.w - 8
	contentH := n.h - header - 4
	sum := 0.0
	for _, c := range n.children {
		sum += c.value
	}
	if sum <= 0 {
		return
	}
	y := contentY
	for i, c := range n.children {
		h := contentH * c.value / sum
		if i == len(n.children)-1 {
			h = contentY + contentH - y
		}
		c.x, c.y, c.w, c.h = contentX, y, contentW, h
		drawTreemapNode(scene, c, false, colorIndex)
		y += h
	}
	scene.Nodes = append(scene.Nodes, SceneNode{ID: treemapID(n), Label: n.label, X: n.x + n.w/2, Y: n.y + n.h/2, W: n.w, H: n.h})
	for _, c := range n.children {
		scene.Edges = append(scene.Edges, SceneEdge{From: treemapID(n), To: treemapID(c)})
	}
}

func treemapID(n *treemapNode) string {
	if n.parent == nil {
		return "tm-" + sanitizeID(n.label)
	}
	return treemapID(n.parent) + "/" + sanitizeID(n.label)
}

func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteByte('-')
		}
	}
	return b.String()
}

package mermaid

import (
	"strings"
)

type vennSet struct {
	id, label string
	offset    Point
}

type vennRegion struct {
	ids   []string
	label string
	kind  string
}

type vennText struct {
	label  string
	anchor string
}

func parseVenn(src string) (*Scene, error) {
	var sets []vennSet
	var regions []vennRegion
	var texts []vennText
	title := ""
	lastAnchor := ""
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "venn") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "title "):
			title = unquote(strings.TrimSpace(line[6:]))
		case strings.HasPrefix(lower, "set "):
			id, label := vennSelector(strings.TrimSpace(line[4:]))
			if id == "" {
				return nil, diagnose("venn", headerLine(src), "set has no id")
			}
			sets = append(sets, vennSet{id: id, label: label})
			lastAnchor = id
		case strings.HasPrefix(lower, "union ") || strings.HasPrefix(lower, "intersection "):
			kind := "union"
			rest := strings.TrimSpace(line[len("union "):])
			if strings.HasPrefix(lower, "intersection ") {
				kind = "intersection"
				rest = strings.TrimSpace(line[len("intersection "):])
			}
			ids, label := vennRegionSelector(rest)
			if len(ids) == 0 {
				continue
			}
			regions = append(regions, vennRegion{ids: ids, label: label, kind: kind})
			lastAnchor = kind + ":" + strings.Join(ids, ",")
		case strings.HasPrefix(lower, "text "):
			id, label := vennSelector(strings.TrimSpace(line[5:]))
			if id != "" {
				texts = append(texts, vennText{label: label, anchor: lastAnchor})
			}
		}
	}
	if len(sets) == 0 {
		return nil, diagnose("venn", headerLine(src), "empty venn diagram")
	}
	if len(sets) > 3 {
		sets = sets[:3]
	}
	const (
		margin = 40.0
		r      = 110.0
	)
	cx, cy := margin+r+40, margin+r+30
	switch len(sets) {
	case 1:
		sets[0].offset = Point{X: 0, Y: 0}
	case 2:
		sets[0].offset = Point{X: -45, Y: 0}
		sets[1].offset = Point{X: 45, Y: 0}
	default:
		sets[0].offset = Point{X: -45, Y: -25}
		sets[1].offset = Point{X: 45, Y: -25}
		sets[2].offset = Point{X: 0, Y: 45}
	}
	scene := &Scene{}
	if title != "" {
		scene.addText(Text{X: cx + r, Y: 22, Content: title, Size: 14, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	for i, s := range sets {
		o := s.offset
		scene.addEllipse(Ellipse{CX: cx + o.X, CY: cy + o.Y, RX: r, RY: r, Fill: ColorNone, Stroke: ColorAccent, StrokeSize: 1.6})
		scene.addText(Text{X: cx + o.X*1.72, Y: cy + o.Y*1.72, Content: s.label, Size: 11, Anchor: AnchorMiddle, Color: ColorText})
		scene.Nodes = append(scene.Nodes, SceneNode{ID: s.id, Label: s.label, X: cx + o.X, Y: cy + o.Y, W: 2 * r, H: 2 * r})
		_ = i
	}
	regionPos := map[string]Point{}
	for _, reg := range regions {
		var x, y float64
		found := 0
		for _, s := range sets {
			for _, id := range reg.ids {
				if s.id == id {
					x += cx + s.offset.X
					y += cy + s.offset.Y
					found++
				}
			}
		}
		if found == 0 {
			continue
		}
		x, y = x/float64(found), y/float64(found)
		if reg.kind == "intersection" {
			y += 12
		}
		scene.addText(Text{X: x, Y: y, Content: reg.label, Size: 12, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
		key := reg.kind + ":" + strings.Join(reg.ids, ",")
		regionPos[key] = Point{X: x, Y: y}
		scene.Nodes = append(scene.Nodes, SceneNode{ID: reg.kind + "-" + strings.Join(reg.ids, "-"), Label: reg.label, X: x, Y: y})
	}
	setPos := map[string]Point{}
	for _, s := range sets {
		setPos[s.id] = Point{X: cx + s.offset.X, Y: cy + s.offset.Y}
	}
	for _, tx := range texts {
		p, ok := setPos[tx.anchor]
		if !ok {
			p, ok = regionPos[tx.anchor]
		}
		if !ok {
			p = Point{X: cx, Y: cy}
		}
		scene.addText(Text{X: p.X, Y: p.Y + 24, Content: tx.label, Size: 10, Anchor: AnchorMiddle, Color: ColorText})
		scene.Nodes = append(scene.Nodes, SceneNode{ID: "venn-text-" + sanitizeID(tx.label), Label: tx.label, X: p.X, Y: p.Y + 24})
	}
	scene.Width = cx + r + 100
	scene.Height = cy + r + 100
	scene.fit()
	return scene, nil
}

func vennSelector(s string) (string, string) {
	s = strings.TrimSpace(s)
	if open := strings.IndexByte(s, '['); open >= 0 {
		id := strings.TrimSpace(s[:open])
		label := id
		if close := strings.LastIndexByte(s, ']'); close > open {
			label = unquote(strings.TrimSpace(s[open+1 : close]))
		}
		return unquote(id), label
	}
	id := unquote(s)
	return id, id
}

func vennRegionSelector(s string) ([]string, string) {
	s = strings.TrimSpace(s)
	label := ""
	if open := strings.IndexByte(s, '['); open >= 0 {
		if close := strings.LastIndexByte(s, ']'); close > open {
			label = unquote(strings.TrimSpace(s[open+1 : close]))
			s = strings.TrimSpace(s[:open])
		}
	}
	var ids []string
	for _, part := range strings.Split(s, ",") {
		id := unquote(strings.TrimSpace(part))
		if id != "" {
			ids = append(ids, id)
		}
	}
	if label == "" {
		label = strings.Join(ids, " ∩ ")
	}
	return ids, label
}

package mermaid

import "strings"

type kanbanCard struct {
	label string
	meta  []string
}

type kanbanColumn struct {
	name  string
	cards []kanbanCard
}

func parseKanban(src string) (*Scene, error) {
	var cols []kanbanColumn
	columnIndent := -1
	inMeta := false
	metaCol, metaCard := -1, -1
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimRight(raw, " \t")
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "%%") {
			continue
		}
		lower := strings.ToLower(trim)
		if strings.HasPrefix(lower, "kanban") {
			continue
		}
		if inMeta {
			if trim == "}" {
				inMeta = false
				metaCol, metaCard = -1, -1
				continue
			}
			if metaCol >= 0 && metaCard >= 0 && metaCol < len(cols) && metaCard < len(cols[metaCol].cards) {
				if v := kanbanMeta(trim); v != "" {
					cols[metaCol].cards[metaCard].meta = append(cols[metaCol].cards[metaCard].meta, v)
				}
			}
			continue
		}
		if strings.HasPrefix(lower, "style ") || strings.HasPrefix(lower, "classdef ") || strings.HasPrefix(lower, "class ") {
			continue
		}
		hasMeta := strings.Contains(trim, "@{")
		base := trim
		if hasMeta {
			base = strings.TrimSpace(trim[:strings.Index(trim, "@{")])
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		label := kanbanLabel(base)
		if hasMeta && !strings.Contains(base, "[") {
			label = ""
		}
		if label == "" {
			if hasMeta {
				inMeta = true
				if strings.HasSuffix(trim, "}") {
					inMeta = false
				}
			}
			continue
		}
		isColumn := len(cols) == 0 || columnIndent < 0 || indent <= columnIndent
		if isColumn {
			cols = append(cols, kanbanColumn{name: label})
			columnIndent = indent
		} else if len(cols) > 0 {
			cols[len(cols)-1].cards = append(cols[len(cols)-1].cards, kanbanCard{label: label})
			metaCol, metaCard = len(cols)-1, len(cols[len(cols)-1].cards)-1
		}
		if hasMeta {
			body := trim[strings.Index(trim, "@{")+2:]
			if end := strings.LastIndexByte(body, '}'); end >= 0 {
				body = body[:end]
			}
			if metaCol >= 0 && metaCard >= 0 {
				for _, part := range strings.Split(body, ",") {
					if v := kanbanMeta(strings.TrimSpace(part)); v != "" {
						cols[metaCol].cards[metaCard].meta = append(cols[metaCol].cards[metaCard].meta, v)
					}
				}
			}
			inMeta = !strings.Contains(trim, "}")
		}
	}
	if len(cols) == 0 {
		return nil, errEmpty("kanban")
	}
	const (
		margin = 24.0
		colW   = 220.0
		gap    = 20.0
	)
	scene := &Scene{}
	maxH := 0.0
	for i, col := range cols {
		x := margin + float64(i)*(colW+gap)
		y := margin
		h := 44.0
		scene.addRect(Rect{X: x, Y: y, W: colW, H: h, RX: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		scene.addText(Text{X: x + 12, Y: y + 26, Content: col.name, Size: 13, Bold: true, Color: ColorText})
		scene.Nodes = append(scene.Nodes, SceneNode{ID: "kanban-col-" + sanitizeID(col.name), Label: col.name, X: x + colW/2, Y: y + h/2})
		y += h + 10
		for _, card := range col.cards {
			ch := 44.0 + float64(len(card.meta))*14
			scene.addRect(Rect{X: x, Y: y, W: colW, H: ch, RX: 5, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
			scene.addText(Text{X: x + 12, Y: y + 24, Content: card.label, Size: 12, Color: ColorText})
			for i, m := range card.meta {
				scene.addText(Text{X: x + 12, Y: y + 40 + float64(i)*14, Content: m, Size: 9, Color: ColorMuted})
			}
			scene.Nodes = append(scene.Nodes, SceneNode{ID: "kanban-card-" + sanitizeID(card.label), Label: card.label, X: x + colW/2, Y: y + ch/2})
			scene.Edges = append(scene.Edges, SceneEdge{From: "kanban-col-" + sanitizeID(col.name), To: "kanban-card-" + sanitizeID(card.label)})
			y += ch + 8
		}
		maxH = maxFloat(maxH, y)
	}
	scene.Width = margin + float64(len(cols))*(colW+gap) - gap + margin
	scene.Height = maxH + margin
	scene.fit()
	return scene, nil
}

func kanbanMeta(s string) string {
	if s == "" {
		return ""
	}
	key, val, ok := strings.Cut(s, ":")
	if !ok {
		return unquote(s)
	}
	return strings.TrimSpace(key) + ": " + unquote(strings.TrimSpace(val))
}

func kanbanLabel(s string) string {
	s = strings.TrimSpace(s)
	// id[label] / id[label]@{...}
	if open := strings.IndexByte(s, '['); open > 0 || open == 0 {
		if close := strings.LastIndexByte(s, ']'); close > open {
			return strings.TrimSpace(s[open+1 : close])
		}
	}
	return s
}

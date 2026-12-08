package mermaid

import (
	"strings"
)

type emFrame struct {
	id, kind, label, dataRef string
	fields                   []string
	chain                    []string
}

func parseEventModeling(src string) (*Scene, error) {
	var frames []emFrame
	data := map[string][]string{}
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "eventmodeling") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "data ") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			id := strings.TrimSuffix(fields[1], "{")
			var attrs []string
			for i+1 < len(lines) {
				i++
				attr := strings.TrimSpace(lines[i])
				if attr == "}" {
					break
				}
				if attr != "" {
					attrs = append(attrs, attr)
				}
			}
			data[id] = attrs
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "tf ") || strings.HasPrefix(lower, "rf ") || strings.HasPrefix(lower, "timeframe ") || strings.HasPrefix(lower, "frame ") {
			fields := strings.Fields(line)
			if len(fields) < 3 {
				continue
			}
			f := emFrame{id: fields[1], kind: fields[0], label: strings.Join(fields[2:], " ")}
			if open := strings.Index(f.label, "[["); open >= 0 {
				if close := strings.Index(f.label[open:], "]]"); close >= 0 {
					f.dataRef = f.label[open+2 : open+close]
					f.label = strings.TrimSpace(f.label[:open] + f.label[open+close+2:])
				}
			}
			if idx := strings.Index(f.label, "->>"); idx >= 0 {
				chain := strings.Split(f.label[idx+3:], "->>")
				f.label = strings.TrimSpace(f.label[:idx])
				for _, c := range chain {
					c = strings.TrimSpace(c)
					if c != "" {
						f.chain = append(f.chain, c)
					}
				}
			}
			// `ui CartUI`, `command AddItem`, `event ItemAdded` retain kind.
			parts := strings.Fields(f.label)
			if len(parts) > 1 {
				f.kind = parts[0]
				f.label = strings.Join(parts[1:], " ")
			}
			f.fields = data[f.dataRef]
			frames = append(frames, f)
		}
	}
	// Attach data declared after the timeframe.
	for i := range frames {
		if frames[i].dataRef != "" && len(frames[i].fields) == 0 {
			frames[i].fields = data[frames[i].dataRef]
		}
	}
	if len(frames) == 0 {
		return nil, errEmpty("eventmodeling")
	}
	const (
		margin = 24.0
		w      = 220.0
		h      = 58.0
		gap    = 34.0
		rowGap = 26.0
	)
	scene := &Scene{}
	maxRows := 0
	for i, f := range frames {
		x := margin + float64(i%4)*(w+gap)
		y := margin + float64(i/4)*(h+rowGap)
		if i/4+1 > maxRows {
			maxRows = i/4 + 1
		}
		scene.addRect(Rect{X: x, Y: y, W: w, H: h + float64(len(f.fields))*15, RX: 5, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		scene.addText(Text{X: x + 10, Y: y + 18, Content: strings.ToUpper(f.kind) + " " + f.id, Size: 10, Color: ColorMuted})
		scene.addText(Text{X: x + 10, Y: y + 36, Content: f.label, Size: 12, Bold: true, Color: ColorText})
		for j, field := range f.fields {
			scene.addText(Text{X: x + 10, Y: y + 54 + float64(j)*15, Content: field, Size: 9, Color: ColorMuted})
		}
		id := "em-" + f.id
		scene.Nodes = append(scene.Nodes, SceneNode{ID: id, Label: f.label, X: x + w/2, Y: y + h/2, W: w, H: h})
		if i > 0 {
			px := margin + float64((i-1)%4)*(w+gap)
			py := margin + float64((i-1)/4)*(h+rowGap)
			scene.addLine(Line{X1: px + w, Y1: py + h/2, X2: x, Y2: y + h/2, Stroke: ColorAccent, Width: 1.5})
			scene.addPolygon(arrowPolygon(Point{X: x, Y: y + h/2}, Point{X: px + w, Y: y + h/2}, 8))
			scene.Edges = append(scene.Edges, SceneEdge{From: "em-" + frames[i-1].id, To: id})
		}
	}
	index := map[string]int{}
	for i, f := range frames {
		index[f.id] = i
	}
	for i, f := range frames {
		for _, target := range f.chain {
			j, ok := index[target]
			if !ok || j == i {
				continue
			}
			x1 := margin + float64(i%4)*(w+gap) + w
			y1 := margin + float64(i/4)*(h+rowGap) + h/2
			x2 := margin + float64(j%4)*(w+gap)
			y2 := margin + float64(j/4)*(h+rowGap) + h/2
			scene.addLine(Line{X1: x1, Y1: y1, X2: x2, Y2: y2, Stroke: ColorAccent, Width: 1, Dash: []float64{4, 3}})
			scene.Edges = append(scene.Edges, SceneEdge{From: "em-" + f.id, To: "em-" + frames[j].id})
		}
	}
	scene.Width = margin*2 + 4*w + 3*gap
	scene.Height = margin*2 + float64(maxRows)*h + float64(maxRows-1)*rowGap + 30
	scene.fit()
	return scene, nil
}

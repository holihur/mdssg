package mermaid

import (
	"strconv"
	"strings"
)

func visibilityValue(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func stripWardleyDecorators(s string) string {
	for _, d := range []string{"(build)", "(buy)", "(outsource)", "(market)", "(inertia)"} {
		s = strings.ReplaceAll(s, d, "")
	}
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func parseWardley(src string) (*Scene, error) {
	type comp struct {
		name       string
		label      string
		x, y       float64
		offX, offY float64
	}
	type extraMark struct {
		text string
		num  string
		x, y float64
		kind string
	}
	type evolutionStage struct {
		label string
		x     float64
	}
	var comps []comp
	type link struct {
		from, to, label string
		dashed          bool
	}
	var links []link
	inPipeline := false
	pipelineParent := ""
	pipelineVisibility := 0.5
	pipelineMembers := map[string][]string{}
	var annotationBox *Point
	type evolveMark struct {
		name string
		x    float64
	}
	type noteMark struct {
		text string
		x, y float64
	}
	var evolves []evolveMark
	var notes []noteMark
	var extras []extraMark
	var stages []evolutionStage
	title := ""
	for _, raw := range strings.Split(src, "\n") {
		line := stripMermaidComment(strings.TrimSpace(raw))
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "wardley") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "pipeline ") {
			pipelineParent = unquote(strings.TrimSpace(strings.TrimSuffix(line[len("pipeline "):], "{")))
			inPipeline = true
			pipelineVisibility = 0.5
			for _, c := range comps {
				if strings.EqualFold(c.name, pipelineParent) {
					pipelineVisibility = c.y
					break
				}
			}
			continue
		}
		if inPipeline && line == "}" {
			inPipeline = false
			pipelineParent = ""
			continue
		}
		switch {
		case strings.HasPrefix(lower, "evolution "):
			rest := strings.TrimSpace(line[len("evolution "):])
			for i, part := range strings.Split(rest, "->") {
				part = strings.TrimSpace(part)
				label := part
				x := float64(i) / 3
				if at := strings.IndexByte(part, '@'); at >= 0 {
					label = strings.TrimSpace(part[:at])
					if v, err := strconv.ParseFloat(strings.TrimSpace(part[at+1:]), 64); err == nil {
						x = v
					}
				}
				stages = append(stages, evolutionStage{label: label, x: x})
			}
		case strings.HasPrefix(lower, "accelerator "), strings.HasPrefix(lower, "deaccelerator "):
			kind := "accelerator"
			prefix := "accelerator "
			if strings.HasPrefix(lower, "deaccelerator ") {
				kind, prefix = "deaccelerator", "deaccelerator "
			}
			rest := strings.TrimSpace(line[len(prefix):])
			open := strings.LastIndexByte(rest, '[')
			if open > 0 {
				text := unquote(strings.TrimSpace(rest[:open]))
				nums := strings.Split(strings.Trim(rest[open:], "[]"), ",")
				if len(nums) == 2 {
					x, _ := strconv.ParseFloat(strings.TrimSpace(nums[0]), 64)
					y, _ := strconv.ParseFloat(strings.TrimSpace(nums[1]), 64)
					extras = append(extras, extraMark{text: text, x: x, y: y, kind: kind})
				}
			}
		case strings.HasPrefix(lower, "annotation "):
			rest := strings.TrimSpace(line[len("annotation "):])
			open := strings.IndexByte(rest, '[')
			close := strings.IndexByte(rest, ']')
			if open >= 0 && close > open {
				text := ""
				num := ""
				if comma := strings.IndexByte(rest[:open], ','); comma >= 0 {
					num = strings.TrimSpace(rest[:comma])
				}
				if q := strings.IndexAny(rest[close+1:], `"'`); q >= 0 {
					q += close + 1
					if end := strings.IndexByte(rest[q+1:], rest[q]); end >= 0 {
						text = rest[q+1 : q+1+end]
					}
				}
				nums := strings.Split(rest[open+1:close], ",")
				if len(nums) == 2 && text != "" {
					x, _ := strconv.ParseFloat(strings.TrimSpace(nums[0]), 64)
					y, _ := strconv.ParseFloat(strings.TrimSpace(nums[1]), 64)
					extras = append(extras, extraMark{text: text, num: num, x: x, y: y, kind: "annotation"})
				}
			}
		case strings.HasPrefix(lower, "annotations "):
			rest := strings.TrimSpace(line[len("annotations "):])
			if open := strings.IndexByte(rest, '['); open >= 0 {
				if close := strings.IndexByte(rest[open:], ']'); close >= 0 {
					nums := strings.Split(rest[open+1:open+close], ",")
					if len(nums) == 2 {
						x, _ := strconv.ParseFloat(strings.TrimSpace(nums[0]), 64)
						y, _ := strconv.ParseFloat(strings.TrimSpace(nums[1]), 64)
						annotationBox = &Point{X: x, Y: y}
					}
				}
			}
		case strings.HasPrefix(lower, "size "):
			continue
		case strings.HasPrefix(lower, "title "):
			title = unquote(strings.TrimSpace(line[6:]))
		case strings.HasPrefix(lower, "anchor "), strings.HasPrefix(lower, "component "):
			body := line[strings.IndexByte(line, ' ')+1:]
			open := strings.IndexByte(body, '[')
			if open < 0 {
				continue
			}
			name := unquote(strings.TrimSpace(body[:open]))
			closeIdx := strings.IndexByte(body[open:], ']')
			if closeIdx < 0 {
				continue
			}
			closeIdx += open
			nums := body[open+1 : closeIdx]
			parts := strings.Split(nums, ",")
			// Official order is [visibility, evolution]: the first value is
			// the vertical axis and the second is the horizontal evolution axis.
			visibility, _ := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			evolution := 0.5
			if inPipeline {
				// Pipeline children share the parent's visibility and their one
				// coordinate is the evolution position.
				visibility = pipelineVisibility
				evolution = visibilityValue(parts[0])
			} else if len(parts) > 1 {
				evolution, _ = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			}
			label := name
			offX, offY := 0.0, 0.0
			rest := strings.TrimSpace(body[closeIdx+1:])
			if lpos := strings.Index(rest, "label ["); lpos >= 0 {
				if lend := strings.IndexByte(rest[lpos:], ']'); lend >= 0 {
					nums := strings.Split(rest[lpos+7:lpos+lend], ",")
					if len(nums) == 2 {
						offX, _ = strconv.ParseFloat(strings.TrimSpace(nums[0]), 64)
						offY, _ = strconv.ParseFloat(strings.TrimSpace(nums[1]), 64)
					}
					rest = strings.TrimSpace(rest[:lpos] + rest[lpos+lend+1:])
				}
			}
			label = name
			if rest != "" {
				label += " " + rest
			}
			label = stripWardleyDecorators(label)
			comps = append(comps, comp{name: name, label: label, x: evolution, y: visibility, offX: offX, offY: offY})
			if inPipeline && pipelineParent != "" {
				pipelineMembers[pipelineParent] = append(pipelineMembers[pipelineParent], name)
			}
		case strings.HasPrefix(lower, "evolve "):
			rest := strings.TrimSpace(line[len("evolve "):])
			fields := strings.Fields(rest)
			if len(fields) >= 2 {
				if v, err := strconv.ParseFloat(fields[len(fields)-1], 64); err == nil {
					evolves = append(evolves, evolveMark{name: strings.Join(fields[:len(fields)-1], " "), x: v})
				}
			}
		case strings.HasPrefix(lower, "note "):
			rest := strings.TrimSpace(line[len("note "):])
			open := strings.LastIndexByte(rest, '[')
			close := strings.LastIndexByte(rest, ']')
			if open > 0 && close > open {
				text := unquote(strings.TrimSpace(rest[:open]))
				nums := strings.Split(rest[open+1:close], ",")
				if len(nums) == 2 {
					x, _ := strconv.ParseFloat(strings.TrimSpace(nums[0]), 64)
					y, _ := strconv.ParseFloat(strings.TrimSpace(nums[1]), 64)
					notes = append(notes, noteMark{text: text, x: x, y: y})
				}
			}
		case strings.Contains(line, "+'"):
			if start := strings.Index(line, "+'"); start > 0 {
				if end := strings.Index(line[start+2:], "'>"); end >= 0 {
					label := line[start+2 : start+2+end]
					rest := strings.TrimSpace(line[start+2+end+2:])
					links = append(links, link{from: unquote(strings.TrimSpace(line[:start])), to: unquote(rest), label: label})
					continue
				}
			}
			parts := strings.SplitN(line, "->", 2)
			if len(parts) == 2 {
				links = append(links, link{from: unquote(strings.TrimSpace(parts[0])), to: unquote(strings.TrimSpace(parts[1]))})
			}
		case strings.Contains(line, "+<>"):
			parts := strings.SplitN(line, "+<>", 2)
			links = append(links, link{from: unquote(strings.TrimSpace(parts[0])), to: unquote(strings.TrimSpace(parts[1]))})
		case strings.Contains(line, "+<"):
			parts := strings.SplitN(line, "+<", 2)
			links = append(links, link{from: unquote(strings.TrimSpace(parts[0])), to: unquote(strings.TrimSpace(parts[1]))})
		case strings.Contains(line, "+>"):
			parts := strings.SplitN(line, "+>", 2)
			links = append(links, link{from: unquote(strings.TrimSpace(parts[0])), to: unquote(strings.TrimSpace(parts[1]))})
		case strings.Contains(line, "-.->"):
			parts := strings.SplitN(line, "-.->", 2)
			links = append(links, link{from: unquote(strings.TrimSpace(parts[0])), to: unquote(strings.TrimSpace(parts[1])), dashed: true})
		case strings.Contains(line, "-->"):
			parts := strings.SplitN(line, "-->", 2)
			links = append(links, link{from: unquote(strings.TrimSpace(parts[0])), to: unquote(strings.TrimSpace(parts[1]))})
		case strings.Contains(line, "->"), strings.Contains(line, "→"):
			sep := "->"
			if strings.Contains(line, "→") {
				sep = "→"
			}
			parts := strings.SplitN(line, sep, 2)
			from := unquote(strings.TrimSpace(parts[0]))
			to := strings.TrimSpace(parts[1])
			label := ""
			if semi := strings.IndexByte(to, ';'); semi >= 0 {
				label = unquote(strings.TrimSpace(to[semi+1:]))
				to = strings.TrimSpace(to[:semi])
			}
			links = append(links, link{from: from, to: unquote(to), label: label})
		}
	}
	if len(comps) == 0 && len(notes) == 0 && len(extras) == 0 && len(stages) == 0 && title == "" {
		return nil, errEmpty("wardley")
	}
	const (
		margin = 40.0
		size   = 360.0
	)
	scene := &Scene{}
	if title != "" {
		scene.addText(Text{X: margin + size/2, Y: 22, Content: title, Size: 14, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	left, top := margin+40, 50.0
	scene.addRect(Rect{X: left, Y: top, W: size, H: size, RX: 2, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
	scene.addText(Text{X: left + size/2, Y: top + size + 18, Content: "Evolution", Size: 10, Anchor: AnchorMiddle, Color: ColorMuted})
	scene.addText(Text{X: left - 14, Y: top + size/2, Content: "Visibility", Size: 10, Anchor: AnchorMiddle, Color: ColorMuted, Rotate: -90})
	pos := map[string]Point{}
	for _, c := range comps {
		p := Point{X: left + c.x*size, Y: top + (1-c.y)*size}
		pos[strings.ToLower(c.name)] = p
		scene.addEllipse(Ellipse{CX: p.X, CY: p.Y, RX: 5, RY: 5, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
		scene.addText(Text{X: p.X + 8 + c.offX, Y: p.Y + 4 + c.offY, Content: c.label, Size: 10, Color: ColorText})
	}
	for _, l := range links {
		a, ok1 := pos[strings.ToLower(l.from)]
		b, ok2 := pos[strings.ToLower(l.to)]
		if ok1 && ok2 {
			line := Line{X1: a.X, Y1: a.Y, X2: b.X, Y2: b.Y, Stroke: ColorMuted, Width: 1}
			if l.dashed {
				line.Dash = []float64{4, 3}
			}
			scene.addLine(line)
			if l.label != "" {
				scene.lineLabel(l.label, (a.X+b.X)/2, (a.Y+b.Y)/2, 9)
			}
			scene.Edges = append(scene.Edges, SceneEdge{From: l.from, To: l.to, Label: l.label, Points: []Point{a, b}})
		}
	}
	for _, e := range evolves {
		p, ok := pos[strings.ToLower(e.name)]
		if !ok {
			continue
		}
		tx := left + e.x*size
		scene.addLine(Line{X1: p.X, Y1: p.Y, X2: tx, Y2: p.Y, Stroke: ColorAccent, Width: 1.2, Dash: []float64{4, 3}})
		scene.addPolygon(arrowPolygon(Point{X: tx, Y: p.Y}, p, 7))
	}
	for _, n := range notes {
		x := left + n.y*size
		y := top + (1-n.x)*size
		w := maxFloat(90, textWidth(n.text, 9)+16)
		scene.addRect(Rect{X: x, Y: y - 10, W: w, H: 22, RX: 3, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
		scene.addText(Text{X: x + 8, Y: y + 4, Content: n.text, Size: 9, Color: ColorText})
		scene.Nodes = append(scene.Nodes, SceneNode{ID: "note-" + sanitizeID(n.text), Label: n.text, X: x + w/2, Y: y})
	}
	for _, st := range stages {
		x := left + st.x*size
		scene.addText(Text{X: x, Y: top + size + 34, Content: st.label, Size: 9, Anchor: AnchorMiddle, Color: ColorMuted})
	}
	for _, e := range extras {
		x := left + e.y*size
		y := top + (1-e.x)*size
		w := maxFloat(80, textWidth(e.text, 9)+16)
		fill := ColorSurfaceAlt
		if e.kind == "accelerator" {
			fill = ColorSurface
		}
		if e.kind == "annotation" && e.num != "" {
			scene.addEllipse(Ellipse{CX: x + 8, CY: y, RX: 8, RY: 8, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
			scene.addText(Text{X: x + 8, Y: y + 3, Content: e.num, Size: 9, Anchor: AnchorMiddle, Color: ColorSurfaceAlt})
			scene.addText(Text{X: x + 20, Y: y + 3, Content: e.text, Size: 9, Color: ColorText})
			x += 20
		} else {
			scene.addRect(Rect{X: x, Y: y - 10, W: w, H: 22, RX: 3, Fill: fill, Stroke: ColorBorder, StrokeSize: 1})
			scene.addText(Text{X: x + 8, Y: y + 4, Content: e.text, Size: 9, Color: ColorText})
		}
		scene.Nodes = append(scene.Nodes, SceneNode{ID: "wardley-" + e.kind + "-" + sanitizeID(e.text), Label: e.text, X: x + w/2, Y: y})
	}
	for _, c := range comps {
		p := Point{X: left + c.x*size, Y: top + (1-c.y)*size}
		scene.Nodes = append(scene.Nodes, SceneNode{ID: "wardley-" + sanitizeID(c.name), Label: c.label, X: p.X, Y: p.Y})
	}
	for parent, members := range pipelineMembers {
		if len(members) == 0 {
			continue
		}
		minX, maxX, minY, maxY := 1e9, -1e9, 1e9, -1e9
		for _, m := range members {
			if p, ok := pos[strings.ToLower(m)]; ok {
				if p.X < minX {
					minX = p.X
				}
				if p.X > maxX {
					maxX = p.X
				}
				if p.Y < minY {
					minY = p.Y
				}
				if p.Y > maxY {
					maxY = p.Y
				}
			}
		}
		if maxX < minX {
			continue
		}
		scene.addRect(Rect{X: minX - 14, Y: minY - 18, W: maxX - minX + 28, H: maxY - minY + 30, RX: 6, Fill: ColorNone, Stroke: ColorBorder, StrokeSize: 1})
		scene.addText(Text{X: minX - 10, Y: minY - 24, Content: parent, Size: 9, Color: ColorMuted})
		var mps []Point
		for _, m := range members {
			if p, ok := pos[strings.ToLower(m)]; ok {
				mps = append(mps, p)
			}
		}
		for i := 0; i+1 < len(mps); i++ {
			scene.addLine(Line{X1: mps[i].X, Y1: mps[i].Y, X2: mps[i+1].X, Y2: mps[i+1].Y, Stroke: ColorBorder, Width: 1, Dash: []float64{4, 3}})
			scene.Edges = append(scene.Edges, SceneEdge{From: members[i], To: members[i+1]})
		}
	}
	if annotationBox != nil {
		x := left + annotationBox.Y*size
		y := top + (1-annotationBox.X)*size
		var items []string
		for _, e := range extras {
			if e.kind == "annotation" {
				if e.num != "" {
					items = append(items, e.num+". "+e.text)
				} else {
					items = append(items, e.text)
				}
			}
		}
		h := 20 + float64(len(items))*14
		w := 150.0
		scene.addRect(Rect{X: x, Y: y, W: w, H: h, RX: 4, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
		for i, item := range items {
			scene.addText(Text{X: x + 8, Y: y + 16 + float64(i)*14, Content: item, Size: 9, Color: ColorText})
		}
	}
	scene.Width = left + size + margin
	scene.Height = top + size + 40
	scene.fit()
	return scene, nil
}

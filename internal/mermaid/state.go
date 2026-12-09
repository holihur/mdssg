package mermaid

import (
	"fmt"
	"strings"
)

type stateNote struct{ text, anchor, pos string }

// parseState handles stateDiagram and stateDiagram-v2 using the same Dagre
// layout and scene primitives as flowcharts.
func parseState(src string) (*Scene, error) {
	p := &flowParser{
		nodes:       make(map[string]*flowNode),
		clusterByID: make(map[string]*flowCluster),
		classDefs:   make(map[string]flowStyle),
		nodeStyles:  make(map[string]flowStyle),
		linkStyles:  make(map[int]flowStyle),
	}
	direction := "TB"
	var stack []*flowCluster
	var notes []stateNote
	inNote := false
	var currentNote stateNote

	for lineNo, raw := range strings.Split(src, "\n") {
		line := stripMermaidComment(strings.TrimSpace(raw))
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if inNote {
			if strings.EqualFold(line, "end note") {
				notes = append(notes, currentNote)
				inNote = false
			} else if line != "" {
				if currentNote.text != "" {
					currentNote.text += "\n"
				}
				currentNote.text += line
			}
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "statediagram") {
			continue
		}
		if strings.HasPrefix(lower, "direction ") {
			direction = strings.TrimSpace(line[len("direction "):])
			continue
		}
		if strings.HasPrefix(lower, "classdef ") || strings.HasPrefix(lower, "class ") || strings.HasPrefix(lower, "style ") {
			handleStyleLine(p, line)
			continue
		}
		if strings.HasPrefix(lower, "note ") {
			rest := strings.TrimSpace(line[5:])
			pos := "right"
			switch {
			case strings.HasPrefix(strings.ToLower(rest), "left of "):
				pos, rest = "left", strings.TrimSpace(rest[8:])
			case strings.HasPrefix(strings.ToLower(rest), "right of "):
				pos, rest = "right", strings.TrimSpace(rest[9:])
			case strings.HasPrefix(strings.ToLower(rest), "over "):
				pos, rest = "over", strings.TrimSpace(rest[5:])
			}
			anchor, text := rest, ""
			if colon := strings.IndexByte(rest, ':'); colon >= 0 {
				anchor = strings.TrimSpace(rest[:colon])
				text = strings.TrimSpace(rest[colon+1:])
			}
			currentNote = stateNote{text: unquote(text), anchor: unquote(anchor), pos: pos}
			if text == "" {
				inNote = true
			} else {
				notes = append(notes, currentNote)
			}
			continue
		}
		if strings.HasPrefix(lower, "hide ") || strings.HasPrefix(lower, "scale ") {
			continue
		}
		if line == "--" || line == "---" {
			continue
		}
		if line == "}" {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if strings.HasPrefix(lower, "state ") {
			body := strings.TrimSpace(line[len("state "):])
			composite := strings.HasSuffix(body, "{")
			if composite {
				body = strings.TrimSpace(strings.TrimSuffix(body, "{"))
			}
			id, label, st := parseStateDecl(body)
			if id == "" {
				return nil, diagnose("stateDiagram", lineNo+1, "state declaration has no id")
			}
			if st != "" {
				if n := p.node(id); n != nil {
					n.shape = shapeFromStateType(st)
				}
				continue
			}
			if composite {
				c := &flowCluster{id: "__sg_" + id, title: label}
				if len(stack) > 0 {
					c.parent = stack[len(stack)-1].id
				}
				c.node = &flowNode{id: c.id, label: c.title, shape: shapeState, cluster: c, parent: c.parent, order: len(p.order)}
				p.clusters = append(p.clusters, c)
				p.clusterByID[id] = c
				p.clusterByID[c.id] = c
				p.nodes[c.id] = c.node
				p.order = append(p.order, c.node)
				stack = append(stack, c)
				continue
			}
			n := p.node(id)
			n.label = label
			n.shape = shapeState
			if len(stack) > 0 {
				n.parent = stack[len(stack)-1].id
			}
			continue
		}
		if idx := strings.Index(line, "-->"); idx >= 0 {
			left, leftClass := splitStyleClass(strings.TrimSpace(line[:idx]))
			right, rightClass := splitStyleClass(strings.TrimSpace(line[idx+3:]))
			if left == "" || right == "" {
				return nil, diagnose("stateDiagram", lineNo+1, "transition is missing a source or target")
			}
			label := ""
			if colon := strings.IndexByte(right, ':'); colon >= 0 {
				label = stripStyleClass(strings.TrimSpace(right[colon+1:]))
				right = stripStyleClass(strings.TrimSpace(right[:colon]))
			}
			var from, to *flowNode
			if left == "[*]" {
				from = p.node("__start")
				from.shape = shapeStart
				from.label = ""
			} else if left == "" {
				return nil, diagnose("stateDiagram", lineNo+1, "transition is missing a source")
			} else {
				from = p.node(unquote(left))
				from.shape = shapeState
			}
			if right == "[*]" {
				to = p.node("__end")
				to.shape = shapeEnd
				to.label = ""
			} else if right == "" {
				return nil, diagnose("stateDiagram", lineNo+1, "transition is missing a target")
			} else {
				to = p.node(unquote(right))
				to.shape = shapeState
			}
			if len(stack) > 0 {
				if from.parent == "" {
					from.parent = stack[len(stack)-1].id
				}
				if to.parent == "" {
					to.parent = stack[len(stack)-1].id
				}
			}
			if leftClass != "" {
				from.classes = append(from.classes, leftClass)
			}
			if rightClass != "" {
				to.classes = append(to.classes, rightClass)
			}
			p.edges = append(p.edges, &flowEdge{from: from, to: to, label: label, arrow: true})
			continue
		}
		if idx := strings.Index(line, ":"); idx > 0 && !strings.Contains(line[:idx], "-->") {
			name := stripStyleClass(unquote(strings.TrimSpace(line[:idx])))
			desc := unquote(strings.TrimSpace(line[idx+1:]))
			n := p.node(name)
			n.shape = shapeState
			n.label = desc
			continue
		}
		if !strings.HasPrefix(lower, "state ") {
			name := stripStyleClass(unquote(line))
			if strings.Contains(name, " ") && !strings.HasPrefix(strings.TrimSpace(line), "\"") {
				return nil, diagnose("stateDiagram", lineNo+1, "invalid state statement %q", line)
			}
			if name == "" || !validStateName(name) {
				return nil, diagnose("stateDiagram", lineNo+1, "invalid state statement %q", line)
			}
			n := p.node(name)
			n.shape = shapeState
			n.label = name
		}
	}
	if len(p.order) == 0 {
		return nil, fmt.Errorf("empty state diagram")
	}
	p.resolveStyles()
	p.measure()
	for _, n := range p.order {
		if n.shape == shapeState {
			n.w = maxFloat(50, flowTextWidth(n.label, 16)+20)
			n.h = maxFloat(40, float64(len(n.lines))*24+16)
		}
	}
	scene := p.layout(direction)
	drawStateNotes(scene, notes, p.nodes)
	scene.fit()
	scene.Translate(4.7, 0)
	if scene.Width < 105.4 {
		scene.Width = 105.4
	}
	return scene, nil
}

func validStateName(s string) bool {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return false
	}
	switch r[0] {
	case '!', ')', '(', '@', '#', '$', '%', '^', '&', '*':
		return false
	}
	return true
}

func drawStateNotes(scene *Scene, notes []stateNote, nodes map[string]*flowNode) {
	for _, note := range notes {
		if note.text == "" {
			continue
		}
		anchor := nodes[note.anchor]
		if anchor == nil {
			continue
		}
		lines := strings.Split(note.text, "\n")
		w := 120.0
		for _, line := range lines {
			w = maxFloat(w, textWidth(line, 10)+20)
		}
		h := float64(len(lines))*15 + 12
		x := anchor.x + anchor.w/2 + 16
		if note.pos == "left" {
			x = anchor.x - anchor.w/2 - 16 - w
		}
		if note.pos == "over" {
			x = anchor.x - w/2
		}
		y := anchor.y - h/2
		scene.addRect(Rect{X: x, Y: y, W: w, H: h, RX: 4, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
		for i, line := range lines {
			scene.addText(Text{X: x + 10, Y: y + 17 + float64(i)*15, Content: line, Size: 10, Color: ColorText})
		}
		scene.Width = maxFloat(scene.Width, x+w+8)
		scene.Height = maxFloat(scene.Height, y+h+8)
	}
}

func parseStateDecl(body string) (id, label, typ string) {
	body = strings.TrimSpace(body)
	if strings.HasPrefix(body, `"`) {
		if end := strings.Index(body[1:], `"`); end >= 0 {
			label = body[1 : 1+end]
			rest := strings.TrimSpace(body[end+2:])
			if strings.HasPrefix(strings.ToLower(rest), "as ") {
				rest = strings.TrimSpace(rest[3:])
			}
			id = strings.Fields(rest)[0]
			return id, label, ""
		}
	}
	if idx := strings.Index(body, "<<"); idx >= 0 {
		if end := strings.Index(body[idx+2:], ">>"); end >= 0 {
			typ = strings.TrimSpace(body[idx+2 : idx+2+end])
			body = strings.TrimSpace(body[:idx])
		}
	}
	fields := strings.Fields(body)
	if len(fields) == 0 {
		return "", "", typ
	}
	return fields[0], unquote(body), typ
}

func shapeFromStateType(typ string) nodeShape {
	switch strings.ToLower(typ) {
	case "fork":
		return shapeFork
	case "join":
		return shapeJoin
	case "choice":
		return shapeChoice
	case "end":
		return shapeEnd
	case "start":
		return shapeStart
	}
	return shapeState
}

package mermaid

import (
	"strconv"
	"strings"
)

type timelineSection struct {
	name   string
	events []timelineEvent
}

type timelineEvent struct {
	text string
	desc string
}

func parseTimeline(src string) (*Scene, error) {
	title := ""
	var sections []timelineSection
	cur := -1
	lastText := ""
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "timeline"):
			continue
		case strings.HasPrefix(lower, "title "):
			title = strings.TrimSpace(line[6:])
		case strings.HasPrefix(lower, "section "):
			sections = append(sections, timelineSection{name: strings.TrimSpace(line[8:])})
			cur = len(sections) - 1
		default:
			if cur < 0 {
				sections = append(sections, timelineSection{})
				cur = 0
			}
			text, desc := line, ""
			if strings.HasPrefix(line, ":") {
				text = lastText
				line = ":" + line
			}
			if idx := strings.IndexByte(line, ':'); idx >= 0 {
				if strings.TrimSpace(line[:idx]) != "" {
					text = strings.TrimSpace(line[:idx])
				}
				parts := strings.Split(line[idx+1:], ":")
				var events []string
				for _, p := range parts {
					if p = strings.TrimSpace(p); p != "" {
						events = append(events, p)
					}
				}
				if len(events) > 0 {
					for _, event := range events {
						sections[cur].events = append(sections[cur].events, timelineEvent{text: text, desc: event})
					}
					lastText = text
					continue
				}
			}
			sections[cur].events = append(sections[cur].events, timelineEvent{text: text, desc: desc})
			lastText = text
		}
	}
	if len(sections) == 0 {
		return nil, errEmpty("timeline")
	}

	const (
		margin = 24.0
		lineX  = 90.0
		top    = 48.0
		rowGap = 16.0
		boxPad = 12.0
		font   = 12.0
	)
	scene := &Scene{}
	y := top
	if title != "" {
		scene.addText(Text{X: margin, Y: 24, Content: title, Size: 16, Bold: true, Color: ColorText})
		y = 52
	}
	startY := y
	for _, sec := range sections {
		scene.addText(Text{X: margin, Y: y + 14, Content: sec.name, Size: 13, Bold: true, Color: ColorAccent})
		y += 30
		for i, ev := range sec.events {
			h := 38.0
			if ev.desc != "" {
				h = 54
			}
			left := lineX + 24
			w := maxFloat(180, textWidth(ev.text, font)+2*boxPad)
			w = maxFloat(w, textWidth(ev.desc, 11)+2*boxPad)
			scene.addRect(Rect{X: left, Y: y, W: w, H: h, RX: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1})
			scene.addText(Text{X: left + boxPad, Y: y + 20, Content: ev.text, Size: font, Bold: true, Color: ColorText})
			if ev.desc != "" {
				scene.addText(Text{X: left + boxPad, Y: y + 38, Content: ev.desc, Size: 11, Color: ColorMuted})
			}
			scene.Nodes = append(scene.Nodes, SceneNode{ID: "timeline-" + strconv.Itoa(len(scene.Nodes)), Label: ev.text, X: left + w/2, Y: y + h/2})
			cy := y + h/2
			scene.addEllipse(Ellipse{CX: lineX, CY: cy, RX: 5, RY: 5, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
			y += h + rowGap
			_ = i
		}
	}
	scene.addLine(Line{X1: lineX, Y1: startY, X2: lineX, Y2: y - rowGap, Stroke: ColorBorder, Width: 2})
	scene.Width = lineX + 24 + 300
	scene.Height = y + margin
	scene.fit()
	return scene, nil
}

func errEmpty(kind string) error { return &sceneError{kind: kind} }

type sceneError struct{ kind string }

func (e *sceneError) Error() string { return "empty " + e.kind + " diagram" }

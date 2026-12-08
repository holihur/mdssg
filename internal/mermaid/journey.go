package mermaid

import (
	"strconv"
	"strings"
)

type journeyTask struct {
	text  string
	score int
	actor string
}

type journeySection struct {
	name  string
	tasks []journeyTask
}

func parseJourney(src string) (*Scene, error) {
	title := ""
	var sections []journeySection
	cur := -1
	for lineNo, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "journey"):
			continue
		case strings.HasPrefix(lower, "title "):
			title = strings.TrimSpace(line[6:])
		case strings.HasPrefix(lower, "section "):
			sections = append(sections, journeySection{name: strings.TrimSpace(line[8:])})
			cur = len(sections) - 1
		default:
			if cur < 0 {
				sections = append(sections, journeySection{})
				cur = 0
			}
			parts := strings.Split(line, ":")
			if len(parts) < 2 {
				return nil, diagnose("journey", lineNo+1, "task %q is missing a score", line)
			}
			text := strings.TrimSpace(parts[0])
			score, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil {
				return nil, diagnose("journey", lineNo+1, "task %q has an invalid score", line)
			}
			actor := ""
			if len(parts) > 2 {
				actor = strings.TrimSpace(parts[2])
			}
			sections[cur].tasks = append(sections[cur].tasks, journeyTask{text: text, score: score, actor: actor})
		}
	}
	if len(sections) == 0 {
		return nil, errEmpty("journey")
	}
	const margin = 24.0
	scene := &Scene{}
	y := 48.0
	if title != "" {
		scene.addText(Text{X: margin, Y: 24, Content: title, Size: 16, Bold: true, Color: ColorText})
	}
	colors := []string{"#e15759", "#f28e2b", "#edc948", "#59a14f", "#4e79a7"}
	for _, sec := range sections {
		scene.addText(Text{X: margin, Y: y, Content: sec.name, Size: 13, Bold: true, Color: ColorAccent})
		y += 26
		for _, task := range sec.tasks {
			w := maxFloat(180, textWidth(task.text, 12)+40)
			h := 40.0
			idx := task.score - 1
			if idx < 0 {
				idx = 0
			}
			if idx >= len(colors) {
				idx = len(colors) - 1
			}
			scene.addRect(Rect{X: margin, Y: y, W: w, H: h, RX: 6, Fill: ColorSurface, FillHex: colors[idx], Stroke: ColorBorder, StrokeSize: 1})
			scene.addText(Text{X: margin + 12, Y: y + 18, Content: task.text, Size: 12, Bold: true, Color: ColorSurfaceAlt})
			meta := "Score " + strconv.Itoa(task.score)
			if task.actor != "" {
				meta += " · " + task.actor
			}
			scene.addText(Text{X: margin + 12, Y: y + 32, Content: meta, Size: 10, Color: ColorSurfaceAlt})
			y += h + 10
		}
		y += 10
	}
	scene.Width = margin + 420
	scene.Height = y + margin
	scene.fit()
	return scene, nil
}

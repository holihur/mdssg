package mermaid

import "strings"

func parseIshikawa(src string) (*Scene, error) {
	lines := []string{}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "ishikawa") {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = []string{"Cause"}
	}
	root := lines[0]
	var cats []string
	var causes [][]string
	for _, line := range lines[1:] {
		indent := 0
		_ = indent
		if len(causes) == 0 || !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			cats = append(cats, line)
			causes = append(causes, nil)
		} else {
			causes[len(causes)-1] = append(causes[len(causes)-1], line)
		}
	}
	const (
		margin = 24.0
		spineY = 220.0
	)
	scene := &Scene{}
	scene.addText(Text{X: margin + 260, Y: spineY, Content: root, Size: 13, Bold: true, Anchor: AnchorEnd, Color: ColorText})
	scene.addLine(Line{X1: margin, Y1: spineY, X2: margin + 280, Y2: spineY, Stroke: ColorText, Width: 2})
	for i, c := range cats {
		x := margin + 40 + float64(i)*90
		up := i%2 == 0
		dir := 1.0
		if up {
			dir = -1
		}
		scene.addLine(Line{X1: x, Y1: spineY, X2: x + 20, Y2: spineY + dir*70, Stroke: ColorMuted, Width: 1.2})
		scene.addText(Text{X: x + 24, Y: spineY + dir*74, Content: c, Size: 11, Bold: true, Color: ColorMuted})
		for j, cause := range causes[i] {
			scene.addText(Text{X: x + 24, Y: spineY + dir*(90+float64(j)*16), Content: cause, Size: 10, Color: ColorText})
		}
	}
	scene.Width = margin*2 + 560
	scene.Height = 420
	scene.fit()
	return scene, nil
}

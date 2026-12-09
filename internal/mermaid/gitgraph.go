package mermaid

import (
	"strings"
)

type gitBranch struct {
	name  string
	x     float64
	lastY float64
	has   bool
}

type gitCommit struct {
	branch string
	x, y   float64
	label  string
	tag    string
	typ    string
	merge  string
}

func parseGitGraph(src, mainBranch string) (*Scene, error) {
	if strings.TrimSpace(mainBranch) == "" {
		mainBranch = "main"
	}
	branches := []*gitBranch{{name: mainBranch}}
	byName := map[string]*gitBranch{mainBranch: branches[0]}
	cur := mainBranch
	var commits []gitCommit
	y := 0.0
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "gitgraph") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "commit"):
			label, tag, typ := parseCommitAttrs(line)
			y += 44
			commits = append(commits, gitCommit{branch: cur, label: label, tag: tag, typ: typ, y: y})
			if b := byName[cur]; b != nil {
				b.lastY = y
				b.has = true
			}
		case strings.HasPrefix(lower, "cherry-pick "):
			label, tag, typ := parseCommitAttrs(line)
			if label == "" {
				label = gitRef(line[len("cherry-pick "):])
			}
			y += 44
			commits = append(commits, gitCommit{branch: cur, y: y, label: label, tag: tag, typ: typ})
			if b := byName[cur]; b != nil {
				b.lastY = y
				b.has = true
			}
		case strings.HasPrefix(lower, "branch "):
			name := gitRef(line[len("branch "):])
			if byName[name] == nil {
				b := &gitBranch{name: name, lastY: byName[cur].lastY}
				branches = append(branches, b)
				byName[name] = b
			}
		case strings.HasPrefix(lower, "checkout "), strings.HasPrefix(lower, "switch "):
			name := gitRef(line[strings.IndexByte(line, ' ')+1:])
			if byName[name] != nil {
				cur = name
			}
		case strings.HasPrefix(lower, "merge "):
			name := gitRef(line[len("merge "):])
			label, tag, typ := parseCommitAttrs(line)
			y += 44
			commits = append(commits, gitCommit{branch: cur, y: y, merge: name, label: label, tag: tag, typ: typ})
			if b := byName[cur]; b != nil {
				b.lastY = y
				b.has = true
			}
		}
	}
	if len(commits) == 0 {
		return nil, errEmpty("gitGraph")
	}
	const (
		margin = 24.0
		laneW  = 90.0
	)
	scene := &Scene{}
	for i, b := range branches {
		b.x = margin + float64(i)*laneW
		scene.addText(Text{X: b.x, Y: 20, Content: b.name, Size: 12, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
		scene.addLine(Line{X1: b.x, Y1: 30, X2: b.x, Y2: y + 30, Stroke: ColorBorder, Width: 1.2})
	}
	branchCommit := map[string]gitCommit{}
	for _, c := range commits {
		b := byName[c.branch]
		if b == nil {
			continue
		}
		if prev, ok := branchCommit[c.branch]; ok {
			scene.addLine(Line{X1: prev.x, Y1: prev.y, X2: b.x, Y2: c.y, Stroke: ColorMuted, Width: 1.4})
		} else if b.lastY > 0 && c.y > b.lastY {
			scene.addLine(Line{X1: b.x, Y1: b.lastY, X2: b.x, Y2: c.y, Stroke: ColorMuted, Width: 1.4})
		}
		c.x = b.x
		branchCommit[c.branch] = c
		if strings.EqualFold(c.typ, "HIGHLIGHT") {
			scene.addEllipse(Ellipse{CX: c.x, CY: c.y, RX: 8, RY: 8, Fill: ColorSurface, Stroke: ColorAccent, StrokeSize: 2})
		} else if strings.EqualFold(c.typ, "REVERSE") {
			scene.addRect(Rect{X: c.x - 6, Y: c.y - 6, W: 12, H: 12, RX: 2, Fill: ColorMuted, Stroke: ColorMuted, StrokeSize: 1})
		} else {
			scene.addEllipse(Ellipse{CX: c.x, CY: c.y, RX: 6, RY: 6, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
		}
		if c.merge != "" {
			if other := byName[c.merge]; other != nil {
				scene.addLine(Line{X1: other.x, Y1: c.y, X2: c.x, Y2: c.y, Stroke: ColorMuted, Width: 1.4})
			}
		}
		if c.label != "" {
			scene.addText(Text{X: c.x + 12, Y: c.y + 4, Content: c.label, Size: 10, Color: ColorMuted})
		}
		if c.tag != "" {
			scene.addText(Text{X: c.x + 12, Y: c.y + 17, Content: c.tag, Size: 9, Color: ColorAccent})
		}
	}
	scene.Width = margin + float64(len(branches))*laneW + 100
	scene.Height = y + 50
	scene.fit()
	return scene, nil
}

func gitRef(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if s[0] == '"' || s[0] == '\'' {
		q := s[0]
		if end := strings.IndexByte(s[1:], q); end >= 0 {
			return s[1 : 1+end]
		}
	}
	if idx := strings.Index(s, " order:"); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func parseCommitAttrs(line string) (label, tag, typ string) {
	label, tag, typ = commitAttr(line, "id"), commitAttr(line, "tag"), commitAttr(line, "type")
	if label == "" {
		rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "commit"))
		if rest != "" && (rest[0] == '"' || rest[0] == '\'') {
			q := rest[0]
			if end := strings.IndexByte(rest[1:], q); end >= 0 {
				label = rest[1 : 1+end]
			}
		}
	}
	return
}

func commitAttr(line, key string) string {
	idx := strings.Index(line, key+":")
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(line[idx+len(key)+1:])
	if rest == "" {
		return ""
	}
	if rest[0] == '"' || rest[0] == '\'' {
		q := rest[0]
		if end := strings.IndexByte(rest[1:], q); end >= 0 {
			return rest[1 : 1+end]
		}
	}
	if end := strings.IndexAny(rest, " \t"); end >= 0 {
		return rest[:end]
	}
	return rest
}

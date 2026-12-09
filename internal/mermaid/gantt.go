package mermaid

import (
	"strconv"
	"strings"
	"time"
)

type ganttTask struct {
	id        string
	line      int
	name      string
	section   string
	start     time.Time
	end       time.Time
	critical  bool
	done      bool
	active    bool
	milestone bool
	after     []string
	until     string
	startText string
	endText   string
	durText   string
}

func parseGantt(src string) (*Scene, error) {
	var tasks []ganttTask
	section := ""
	dateLayout := "2006-01-02"
	title := ""
	axisFormat := ""
	excludeWeekend := false
	for lineNo, raw := range strings.Split(src, "\n") {
		line := stripMermaidComment(strings.TrimSpace(raw))
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "gantt"):
			continue
		case strings.HasPrefix(lower, "title "):
			title = unquote(strings.TrimSpace(line[6:]))
			continue
		case strings.HasPrefix(lower, "axisformat "):
			axisFormat = strings.TrimSpace(line[len("axisFormat "):])
			continue
		case strings.HasPrefix(lower, "todaymarker"), strings.HasPrefix(lower, "weekend"), strings.HasPrefix(lower, "weekday"),
			strings.HasPrefix(lower, "tickinterval"), strings.HasPrefix(lower, "inclusiveenddates"),
			strings.HasPrefix(lower, "topaxis"), strings.HasPrefix(lower, "displaymode"):
			continue
		case strings.HasPrefix(lower, "excludes "):
			if strings.Contains(lower, "weekend") {
				excludeWeekend = true
			}
			continue
		case strings.HasPrefix(lower, "dateformat "):
			dateLayout = ganttLayout(strings.TrimSpace(line[len("dateFormat "):]))
		case strings.HasPrefix(lower, "section "):
			section = strings.TrimSpace(line[len("section "):])
		default:
			idx := strings.IndexByte(line, ':')
			if idx < 0 {
				return nil, diagnose("gantt", lineNo+1, "task %q is missing ':'", line)
			}
			name := strings.TrimSpace(line[:idx])
			parts := strings.Split(line[idx+1:], ",")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			t := ganttTask{name: name, section: section, line: lineNo}
			badDate := false
			for _, p := range parts {
				switch {
				case p == "done":
					t.done = true
				case p == "active":
					t.active = true
				case p == "crit":
					t.critical = true
				case p == "milestone":
					t.milestone = true
				case strings.HasPrefix(p, "after "):
					t.after = strings.Fields(strings.TrimSpace(p[6:]))
				case strings.HasPrefix(p, "until "):
					t.until = strings.TrimSpace(p[6:])
				case strings.HasSuffix(p, "d") || strings.HasSuffix(p, "w") || strings.HasSuffix(p, "h") || strings.HasSuffix(p, "m") || strings.HasSuffix(p, "s"):
					t.durText = p
				case isDateText(p):
					if t.startText == "" {
						t.startText = p
					} else {
						t.endText = p
					}
				default:
					if looksGanttDate(p) {
						badDate = true
					}
					if t.id == "" && p != "" {
						t.id = p
					}
				}
			}
			if badDate {
				return nil, diagnose("gantt", lineNo+1, "task %q has an invalid date", t.name)
			}
			tasks = append(tasks, t)
		}
	}
	byID := func(id string) *ganttTask {
		for i := range tasks {
			if tasks[i].id == id {
				return &tasks[i]
			}
		}
		return nil
	}
	// Resolve starts/ends; `after` and `until` can point forward.
	for pass := 0; pass < len(tasks)+1; pass++ {
		changed := false
		for i := range tasks {
			t := &tasks[i]
			if t.start.IsZero() {
				if len(t.after) > 0 {
					var maxEnd time.Time
					ok := true
					for _, ref := range t.after {
						r := byID(ref)
						if r == nil || r.end.IsZero() {
							ok = false
							break
						}
						if r.end.After(maxEnd) {
							maxEnd = r.end
						}
					}
					if ok {
						t.start = maxEnd
						changed = true
					}
				} else if t.startText != "" {
					if v, ok := parseGanttTime(t.startText, dateLayout); ok {
						t.start = v
						changed = true
					}
				}
			}
			if t.start.IsZero() && i > 0 && (t.durText != "" || t.until != "") {
				t.start = tasks[i-1].end
				changed = true
			}
			if t.end.IsZero() && !t.start.IsZero() {
				if t.until != "" {
					if r := byID(t.until); r != nil && !r.end.IsZero() {
						t.end = r.end
						changed = true
					}
				} else if t.endText != "" {
					if v, ok := parseGanttTime(t.endText, dateLayout); ok {
						t.end = v
						changed = true
					}
				} else if t.durText != "" {
					t.end = addGanttDuration(t.start, t.durText, excludeWeekend)
					changed = true
				}
			}
			if t.end.IsZero() && !t.start.IsZero() {
				t.end = t.start.Add(24 * time.Hour)
			}
			if t.milestone {
				t.end = t.start
			}
		}
		if !changed {
			break
		}
	}
	var valid []ganttTask
	for _, t := range tasks {
		if !t.start.IsZero() {
			if t.end.IsZero() || t.end.Before(t.start) {
				t.end = t.start.Add(24 * time.Hour)
			}
			valid = append(valid, t)
		}
	}
	for _, t := range tasks {
		if t.start.IsZero() {
			return nil, diagnose("gantt", t.line, "task %q has an invalid date or dependency", t.name)
		}
	}
	tasks = valid
	if len(tasks) == 0 {
		scene := &Scene{Width: 160, Height: 30}
		scene.addText(Text{X: 12, Y: 20, Content: "Gantt", Size: 12, Color: ColorMuted})
		return scene, nil
	}
	min, max := tasks[0].start, tasks[0].end
	for _, t := range tasks {
		if t.start.Before(min) {
			min = t.start
		}
		if t.end.After(max) {
			max = t.end
		}
	}
	span := max.Sub(min)
	if span <= 0 {
		span = 24 * time.Hour
	}
	const (
		margin = 24.0
		labelW = 150.0
		chartW = 520.0
		rowH   = 28.0
	)
	scene := &Scene{}
	y := margin
	if title != "" {
		scene.addText(Text{X: margin + labelW + chartW/2, Y: 20, Content: title, Size: 14, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
		y += 30
	}
	lastSection := ""
	for i, t := range tasks {
		if t.section != lastSection {
			lastSection = t.section
			if t.section != "" {
				scene.addText(Text{X: margin, Y: y + 14, Content: t.section, Size: 12, Bold: true, Color: ColorAccent})
				y += 24
			}
		}
		scene.addText(Text{X: margin, Y: y + 18, Content: t.name, Size: 11, Color: ColorText})
		x1 := margin + labelW + chartW*float64(t.start.Sub(min))/float64(span)
		x2 := margin + labelW + chartW*float64(t.end.Sub(min))/float64(span)
		fill := ColorAccent
		if t.done {
			fill = ColorMuted
		}
		if t.critical {
			fill = ColorText
		}
		if t.milestone {
			cx := margin + labelW + chartW*float64(t.start.Sub(min))/float64(span)
			scene.addPolygon(Polygon{Points: []Point{{X: cx, Y: y + 4}, {X: cx + 8, Y: y + 14}, {X: cx, Y: y + 24}, {X: cx - 8, Y: y + 14}}, Fill: fill, Stroke: fill, StrokeSize: 1})
		} else {
			scene.addRect(Rect{X: x1, Y: y + 5, W: maxFloat(3, x2-x1), H: 18, RX: 4, Fill: fill, Stroke: fill, StrokeSize: 1})
		}
		scene.Nodes = append(scene.Nodes, SceneNode{ID: "gantt-" + strconv.Itoa(i), Label: t.name, X: x1, Y: y + 14})
		y += rowH
	}
	baseY := y + 4
	scene.addLine(Line{X1: margin + labelW, Y1: baseY, X2: margin + labelW + chartW, Y2: baseY, Stroke: ColorBorder, Width: 1})
	for i := 0; i <= 6; i++ {
		x := margin + labelW + chartW*float64(i)/6
		scene.addLine(Line{X1: x, Y1: baseY, X2: x, Y2: baseY + 5, Stroke: ColorBorder, Width: 1})
		scene.addText(Text{X: x, Y: baseY + 18, Content: ganttTick(min.Add(time.Duration(float64(span)*float64(i)/6)), axisFormat), Size: 9, Anchor: AnchorMiddle, Color: ColorMuted})
	}
	scene.Width = margin + labelW + chartW + margin
	scene.Height = baseY + 34
	scene.fit()
	return scene, nil
}

func ganttTick(t time.Time, format string) string {
	format = strings.TrimSpace(format)
	if format == "" {
		return t.Format("01-02")
	}
	if strings.Contains(format, "%s") {
		return strconv.FormatInt(t.Unix(), 10)
	}
	repl := strings.NewReplacer("%Y", "2006", "%m", "01", "%d", "02", "%H", "15", "%M", "04", "%j", "002")
	return t.Format(repl.Replace(format))
}

func addGanttDuration(start time.Time, s string, excludeWeekend bool) time.Time {
	d := parseDuration(s)
	if !excludeWeekend {
		return start.Add(d)
	}
	days := int(d / (24 * time.Hour))
	if days <= 0 {
		return start.Add(d)
	}
	out := start
	for i := 0; i < days; {
		out = out.Add(24 * time.Hour)
		if out.Weekday() != time.Saturday && out.Weekday() != time.Sunday {
			i++
		}
	}
	return out
}

func looksGanttDate(s string) bool {
	if len(s) < 6 {
		return false
	}
	digits := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	return digits >= 4 && (strings.ContainsAny(s, "-/") || strings.Contains(s, ":"))
}

func ganttLayout(format string) string {
	format = strings.TrimSpace(format)
	format = strings.ReplaceAll(format, "YYYY", "2006")
	format = strings.ReplaceAll(format, "MM", "01")
	format = strings.ReplaceAll(format, "DD", "02")
	format = strings.ReplaceAll(format, "HH", "15")
	format = strings.ReplaceAll(format, "mm", "04")
	if format == "" {
		return "2006-01-02"
	}
	return format
}

func parseGanttTime(s, layout string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return time.Unix(int64(v), 0), true
	}
	for _, l := range []string{layout, "2006-01-02", "2006-01-02 15:04", "15:04", time.RFC3339} {
		if t, err := time.Parse(l, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func isDateText(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 4 {
		if _, err := strconv.Atoi(s); err == nil {
			return true
		}
	}
	for _, layout := range []string{"2006-01-02", "2006"} {
		if _, ok := parseGanttTime(s, layout); ok {
			return true
		}
	}
	return false
}

func parseDuration(s string) time.Duration {
	s = strings.TrimSpace(s)
	if s == "" {
		return 24 * time.Hour
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil {
		return 24 * time.Hour
	}
	switch s[len(s)-1] {
	case 'm':
		return time.Duration(n) * time.Minute
	case 'w':
		return time.Duration(n) * 7 * 24 * time.Hour
	case 'h':
		return time.Duration(n) * time.Hour
	case 's':
		return time.Duration(n) * time.Second
	default:
		return time.Duration(n) * 24 * time.Hour
	}
}

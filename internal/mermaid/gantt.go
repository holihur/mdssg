package mermaid

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ganttTask struct {
	id       string
	name     string
	section  string
	start    time.Time
	end      time.Time
	critical bool
	done     bool
}

func parseGantt(src string) (*Scene, error) {
	var tasks []ganttTask
	byID := make(map[string]int)
	section := ""
	dateLayout := "2006-01-02"
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "gantt"):
			continue
		case strings.HasPrefix(lower, "title ") || strings.HasPrefix(lower, "axisformat ") ||
			strings.HasPrefix(lower, "excludes ") || strings.HasPrefix(lower, "todaymarker"):
			continue
		case strings.HasPrefix(lower, "dateformat "):
			dateLayout = ganttLayout(strings.TrimSpace(line[len("dateFormat "):]))
		case strings.HasPrefix(lower, "section "):
			section = strings.TrimSpace(line[len("section "):])
		default:
			idx := strings.IndexByte(line, ':')
			if idx < 0 {
				continue
			}
			name := strings.TrimSpace(line[:idx])
			parts := strings.Split(line[idx+1:], ",")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			t := ganttTask{name: name, section: section}
			var startText, endText, durText string
			for _, p := range parts {
				switch {
				case strings.HasPrefix(p, "done"):
					t.done = true
				case strings.HasPrefix(p, "crit"):
					t.critical = true
				case strings.HasPrefix(p, "milestone"):
					continue
				case strings.HasPrefix(p, "after "):
					startText = p
				case strings.HasSuffix(p, "d") || strings.HasSuffix(p, "w") || strings.HasSuffix(p, "h"):
					durText = p
				case isDateText(p):
					if startText == "" {
						startText = p
					} else {
						endText = p
					}
				default:
					if t.id == "" && p != "" {
						t.id = p
					}
				}
			}
			var ok bool
			if strings.HasPrefix(strings.ToLower(startText), "after ") {
				if idx, found := byID[strings.TrimSpace(startText[6:])]; found {
					t.start = tasks[idx].end
					ok = true
				}
			} else if startText != "" {
				t.start, ok = parseGanttTime(startText, dateLayout)
			}
			if !ok {
				if durText != "" {
					t.start = time.Now().Truncate(time.Minute)
					if len(tasks) > 0 {
						t.start = tasks[len(tasks)-1].end
					}
					ok = true
				}
			}
			if !ok {
				continue
			}
			if endText != "" {
				t.end, _ = parseGanttTime(endText, dateLayout)
			}
			if t.end.IsZero() && durText != "" {
				t.end = t.start.Add(parseDuration(durText))
			}
			if t.end.IsZero() || !t.end.After(t.start) {
				t.end = t.start.Add(24 * time.Hour)
			}
			tasks = append(tasks, t)
			if t.id != "" {
				byID[t.id] = len(tasks) - 1
			}
		}
	}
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
	lastSection := ""
	for _, t := range tasks {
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
		scene.addRect(Rect{X: x1, Y: y + 5, W: maxFloat(3, x2-x1), H: 18, RX: 4, Fill: fill, Stroke: fill, StrokeSize: 1})
		y += rowH
	}
	baseY := y + 4
	scene.addLine(Line{X1: margin + labelW, Y1: baseY, X2: margin + labelW + chartW, Y2: baseY, Stroke: ColorBorder, Width: 1})
	for i := 0; i <= 6; i++ {
		x := margin + labelW + chartW*float64(i)/6
		scene.addLine(Line{X1: x, Y1: baseY, X2: x, Y2: baseY + 5, Stroke: ColorBorder, Width: 1})
		scene.addText(Text{X: x, Y: baseY + 18, Content: min.Add(time.Duration(float64(span) * float64(i) / 6)).Format("01-02"), Size: 9, Anchor: AnchorMiddle, Color: ColorMuted})
	}
	scene.Width = margin + labelW + chartW + margin
	scene.Height = baseY + 34
	scene.fit()
	return scene, nil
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
	_, ok := parseGanttTime(s, "2006-01-02")
	return ok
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
	default:
		return time.Duration(n) * 24 * time.Hour
	}
}

var _ = fmt.Sprintf

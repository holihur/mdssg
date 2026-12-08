package mermaid

import (
	"strings"
)

type railroadRule struct {
	name string
	expr string
}

type railroadToken struct {
	text        string
	nonterminal bool
}

func parseRailroad(src string) (*Scene, error) {
	var rules []railroadRule
	title := ""
	var buf strings.Builder
	flush := func() {
		line := strings.TrimSpace(buf.String())
		buf.Reset()
		if line == "" {
			return
		}
		line = strings.TrimSpace(strings.TrimSuffix(line, ";"))
		eq := strings.Index(line, "=")
		sepLen := 1
		if peg := strings.Index(line, "<-"); peg >= 0 && (eq < 0 || peg < eq) {
			eq, sepLen = peg, 2
		}
		if eq <= 0 {
			return
		}
		name := strings.TrimSpace(line[:eq])
		expr := strings.TrimSpace(line[eq+sepLen:])
		if name != "" && expr != "" {
			rules = append(rules, railroadRule{name: name, expr: expr})
		}
	}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "railroad") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "title ") {
			title = unquote(strings.TrimSpace(line[6:]))
			continue
		}
		if buf.Len() > 0 {
			buf.WriteByte(' ')
		}
		buf.WriteString(line)
		if strings.Contains(line, ";") {
			flush()
		}
	}
	flush()
	if len(rules) == 0 {
		return nil, diagnose("railroad", headerLine(src), "empty railroad diagram")
	}
	const (
		margin = 24.0
		rowH   = 44.0
		boxH   = 26.0
	)
	scene := &Scene{}
	y := margin
	if title != "" {
		scene.addText(Text{X: margin, Y: y + 4, Content: title, Size: 14, Bold: true, Color: ColorText})
		y += 30
	}
	for _, rule := range rules {
		alts := railroadAlternatives(rule.expr)
		if len(alts) == 0 {
			alts = [][]railroadToken{{}}
		}
		nameW := maxFloat(100, textWidth(rule.name, 12)+20)
		scene.addText(Text{X: margin, Y: y + 18, Content: rule.name, Size: 12, Bold: true, Color: ColorText})
		startX := margin + nameW
		midY := y + boxH + float64(len(alts)-1)*rowH/2
		ruleID := "rr-" + sanitizeID(rule.name)
		scene.Nodes = append(scene.Nodes, SceneNode{ID: ruleID, Label: rule.name, X: margin, Y: y + 14, W: nameW, H: 24})
		scene.addEllipse(Ellipse{CX: startX, CY: midY, RX: 5, RY: 5, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.3})
		maxEnd := startX + 60
		for ai, alt := range alts {
			cy := y + 20 + float64(ai)*rowH + 6
			x := startX + 24
			scene.addLine(Line{X1: startX + 5, Y1: midY, X2: x, Y2: cy, Stroke: ColorBorder, Width: 1.2})
			prevX := x
			for ti, tok := range alt {
				w := maxFloat(36, textWidth(tok.text, 11)+22)
				if tok.nonterminal {
					scene.addRect(Rect{X: x, Y: cy - boxH/2, W: w, H: boxH, RX: boxH / 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
				} else {
					scene.addRect(Rect{X: x, Y: cy - boxH/2, W: w, H: boxH, RX: 3, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1.2})
				}
				scene.addText(Text{X: x + w/2, Y: cy + 4, Content: tok.text, Size: 11, Anchor: AnchorMiddle, Color: ColorText})
				tokID := ruleID + "-" + strings.ReplaceAll(sanitizeID(tok.text), "/", "-")
				scene.Nodes = append(scene.Nodes, SceneNode{ID: tokID, Label: tok.text, X: x + w/2, Y: cy, W: w, H: boxH})
				if ti == 0 {
					scene.addLine(Line{X1: x, Y1: cy, X2: prevX, Y2: cy, Stroke: ColorBorder, Width: 1.2})
				}
				if ti > 0 {
					scene.addLine(Line{X1: prevX, Y1: cy, X2: x, Y2: cy, Stroke: ColorBorder, Width: 1.2})
				}
				prevX = x + w
				x += w + 18
			}
			endX := x - 18
			scene.addLine(Line{X1: prevX, Y1: cy, X2: endX + 24, Y2: cy, Stroke: ColorBorder, Width: 1.2})
			scene.addLine(Line{X1: endX + 24, Y1: cy, X2: endX + 48, Y2: midY, Stroke: ColorBorder, Width: 1.2})
			if endX+48 > maxEnd {
				maxEnd = endX + 48
			}
		}
		scene.addEllipse(Ellipse{CX: maxEnd, CY: midY, RX: 5, RY: 5, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.3})
		y += float64(len(alts))*rowH + 24
	}
	scene.Width = margin*2 + 360
	scene.Height = y + margin
	scene.fit()
	return scene, nil
}

func railroadAlternatives(expr string) [][]railroadToken {
	var alts [][]railroadToken
	var cur []railroadToken
	depth := 0
	quote := byte(0)
	var b strings.Builder
	push := func() {
		tokens := railroadTokens(strings.TrimSpace(b.String()))
		b.Reset()
		if len(tokens) > 0 {
			cur = append(cur, tokens...)
		}
		alts = append(alts, cur)
		cur = nil
	}
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if quote != 0 {
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
			b.WriteByte(c)
		case '(', '[', '{':
			depth++
			b.WriteByte(c)
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
			b.WriteByte(c)
		case '|':
			if depth == 0 {
				push()
			} else {
				b.WriteByte(c)
			}
		default:
			b.WriteByte(c)
		}
	}
	push()
	return alts
}

func railroadTokens(expr string) []railroadToken {
	var out []railroadToken
	isFunc := func(s string) bool {
		switch s {
		case "sequence", "choice", "optional", "zeroOrMore", "oneOrMore", "terminal", "nonterminal", "group":
			return true
		}
		return false
	}
	for i := 0; i < len(expr); {
		c := expr[i]
		if c == '"' || c == '\'' {
			q := c
			i++
			start := i
			for i < len(expr) && expr[i] != q {
				i++
			}
			text := expr[start:i]
			if i < len(expr) {
				i++
			}
			out = append(out, railroadToken{text: text})
			continue
		}
		if isSpace(c) {
			i++
			continue
		}
		if isIdentStart(c) {
			start := i
			for i < len(expr) && (isIdentPart(expr[i]) || expr[i] == '.') {
				i++
			}
			word := expr[start:i]
			if isFunc(word) {
				continue
			}
			out = append(out, railroadToken{text: word, nonterminal: true})
			continue
		}
		if strings.ContainsRune("()[]{},*+?", rune(c)) {
			i++
			continue
		}
		out = append(out, railroadToken{text: string(c)})
		i++
	}
	return out
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
func isIdentStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}
func isIdentPart(c byte) bool {
	return isIdentStart(c) || c >= '0' && c <= '9'
}

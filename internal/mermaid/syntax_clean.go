package mermaid

import "strings"

// stripAccessibility removes Mermaid accessibility directives while keeping
// line numbering stable. It also extracts their values for the scene title /
// description so all diagram parsers see the same cleaned body.
func stripAccessibility(src string) (string, string, string) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	title, descr := "", ""
	inDescr := false
	var descrText []string
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		lower := strings.ToLower(line)
		if inDescr {
			lines[i] = ""
			if line == "}" {
				inDescr = false
				if descr == "" {
					descr = strings.Join(descrText, " ")
				}
			} else {
				descrText = append(descrText, line)
			}
			continue
		}
		if strings.HasPrefix(lower, "acctitle") {
			lines[i] = ""
			if _, v, ok := strings.Cut(line, ":"); ok {
				title = unquote(strings.TrimSpace(v))
			}
			continue
		}
		if strings.HasPrefix(lower, "accdescr") {
			lines[i] = ""
			if _, v, ok := strings.Cut(line, ":"); ok && !strings.Contains(v, "{") {
				descr = unquote(strings.TrimSpace(v))
			}
			if strings.Contains(line, "{") {
				inDescr = true
			}
		}
	}
	return strings.Join(lines, "\n"), title, descr
}

// stripStyleClass removes Mermaid's trailing `:::className` node style token.
func stripStyleClass(s string) string {
	for {
		i := strings.Index(s, ":::")
		if i < 0 {
			break
		}
		j := i + 3
		for j < len(s) && s[j] != ' ' && s[j] != '\t' && s[j] != ',' {
			j++
		}
		s = strings.TrimSpace(s[:i] + " " + s[j:])
	}
	return strings.TrimSpace(s)
}

// splitStyleClass extracts a trailing :::class token from a node reference.
func splitStyleClass(s string) (string, string) {
	if i := strings.Index(s, ":::"); i >= 0 {
		class := strings.TrimSpace(s[i+3:])
		if j := strings.IndexAny(class, " \t"); j >= 0 {
			class = class[:j]
		}
		return strings.TrimSpace(s[:i]), class
	}
	return strings.TrimSpace(s), ""
}

// stripMermaidComment removes an inline %% comment outside quotes/backticks.
func stripMermaidComment(s string) string {
	quote := byte(0)
	backtick := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if backtick {
			if c == '`' {
				backtick = false
			}
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '`':
			backtick = true
		case '"', '\'':
			quote = c
		case '%':
			if i+1 < len(s) && s[i+1] == '%' {
				return strings.TrimSpace(s[:i])
			}
		}
	}
	return strings.TrimSpace(s)
}

func garbageLine(src string) (int, string) {
	for i, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		quote := byte(0)
		backtick := false
		depth := 0
		for j := 0; j < len(line); j++ {
			c := line[j]
			if backtick {
				if c == '`' {
					backtick = false
				}
				continue
			}
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				continue
			}
			switch c {
			case '`':
				backtick = true
			case '"', '\'':
				quote = c
			case '[', '(', '{':
				depth++
			case ']', ')', '}':
				if depth > 0 {
					depth--
				}
			}
			if depth > 0 {
				continue
			}
			if strings.HasPrefix(line[j:], "!!!") || strings.HasPrefix(line[j:], "@@@") ||
				(j == 0 && strings.HasPrefix(line, ")))")) {
				return i + 1, line
			}
		}
	}
	return 0, ""
}

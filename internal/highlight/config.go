package highlight

import "strings"

var configStringSpec = &spec{
	strings:            "\"'",
	doubleQuoteEscapes: true,
}

func lexYAML(code string) string { return lexConfig(code, true) }
func lexTOML(code string) string { return lexConfig(code, false) }

func lexConfig(code string, yaml bool) string {
	e := &emitter{}
	rest := code
	for len(rest) > 0 {
		idx := strings.IndexByte(rest, '\n')
		if idx < 0 {
			highlightConfigLine(e, rest, yaml)
			break
		}
		highlightConfigLine(e, rest[:idx], yaml)
		e.add(kPlain, "\n")
		rest = rest[idx+1:]
	}
	return e.html()
}

func highlightConfigLine(e *emitter, line string, yaml bool) {
	lead := leadingWS(line)
	e.add(kPlain, line[:lead])
	body := line[lead:]
	if body == "" {
		return
	}

	if yaml && (body == "---" || body == "..." || strings.HasPrefix(body, "--- ") || strings.HasPrefix(body, "... ")) {
		e.add(kMeta, body)
		return
	}

	comment := configCommentIndex(body)
	content := body
	if comment >= 0 {
		content = body[:comment]
	}
	content = strings.TrimRight(content, " \t")

	if content != "" {
		if yaml {
			highlightYAMLLine(e, content)
		} else {
			highlightTOMLLine(e, content)
		}
	}
	if comment >= 0 {
		e.add(kPlain, " ")
		e.add(kComment, body[comment:])
	}
}

func highlightYAMLLine(e *emitter, s string) {
	if strings.HasPrefix(s, "- ") || s == "-" {
		e.add(kPunctuation, "-")
		s = s[1:]
		ws := leadingWS(s)
		e.add(kPlain, s[:ws])
		s = s[ws:]
		if s == "" {
			return
		}
	}

	sep := yamlColon(s)
	if sep < 0 {
		lexConfigValue(e, s, true)
		return
	}
	e.add(kProperty, s[:sep])
	e.add(kPunctuation, ":")
	rest := s[sep+1:]
	ws := leadingWS(rest)
	e.add(kPlain, rest[:ws])
	lexConfigValue(e, rest[ws:], true)
}

func highlightTOMLLine(e *emitter, s string) {
	if strings.HasPrefix(s, "[") {
		if end := strings.IndexByte(s, ']'); end >= 0 {
			e.add(kTag, s[:end+1])
			e.add(kPlain, s[end+1:])
		} else {
			e.add(kTag, s)
		}
		return
	}

	sep := findOutsideQuotes(s, '=')
	if sep < 0 {
		lexConfigValue(e, s, false)
		return
	}
	e.add(kProperty, s[:sep])
	e.add(kOperator, "=")
	rest := s[sep+1:]
	ws := leadingWS(rest)
	e.add(kPlain, rest[:ws])
	lexConfigValue(e, rest[ws:], false)
}

func lexConfigValue(e *emitter, s string, yaml bool) {
	i := 0
	for i < len(s) {
		c := s[i]

		if isSpace(c) {
			e.add(kPlain, s[i:i+1])
			i++
			continue
		}

		if strings.HasPrefix(s[i:], `"""`) || strings.HasPrefix(s[i:], `'''`) {
			quote := s[i : i+3]
			if off := strings.Index(s[i+3:], quote); off >= 0 {
				end := i + 3 + off + 3
				e.add(kString, s[i:end])
				i = end
			} else {
				e.add(kString, s[i:])
				i = len(s)
			}
			continue
		}

		if c == '"' || c == '\'' {
			end := scanCLikeString(s, i, c, configStringSpec)
			e.add(kString, s[i:end])
			i = end
			continue
		}

		if yaml && (c == '&' || c == '*') {
			j := i + 1
			for j < len(s) && (isIdentPart(s[j]) || s[j] == '-' || s[j] == '.') {
				j++
			}
			e.add(kVariable, s[i:j])
			i = j
			continue
		}
		if yaml && c == '!' {
			j := i + 1
			for j < len(s) && (isIdentPart(s[j]) || s[j] == '!') {
				j++
			}
			e.add(kMeta, s[i:j])
			i = j
			continue
		}
		if yaml && (c == '|' || c == '>') {
			j := i + 1
			for j < len(s) && (s[j] == '+' || s[j] == '-' || isDigit(s[j])) {
				j++
			}
			e.add(kMeta, s[i:j])
			i = j
			continue
		}

		if isDigit(c) || (c == '-' && i+1 < len(s) && isDigit(s[i+1])) {
			start := i
			if c == '-' {
				i++
			}
			end := scanNumber(s, i)
			e.add(kNumber, s[start:end])
			i = end
			continue
		}

		if isIdentStart(c) {
			end := scanIdent(s, i)
			word := s[i:end]
			switch strings.ToLower(word) {
			case "true", "false", "null", "yes", "no", "on", "off", "nil":
				e.add(kLiteral, word)
			default:
				e.add(kPlain, word)
			}
			i = end
			continue
		}

		if strings.IndexByte("[]{}", c) >= 0 {
			e.add(kPunctuation, s[i:i+1])
			i++
			continue
		}
		if c == ',' || c == ':' {
			e.add(kPunctuation, s[i:i+1])
			i++
			continue
		}

		e.add(kPlain, s[i:i+1])
		i++
	}
}

func leadingWS(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

func configCommentIndex(s string) int {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return i
		}
	}
	return -1
}

func findOutsideQuotes(s string, target byte) int {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == target {
			return i
		}
	}
	return -1
}

func yamlColon(s string) int {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == ':' && (i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t') {
			return i
		}
	}
	return -1
}

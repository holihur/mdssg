package highlight

import "strings"

var dockerInstructions = set(
	"add", "arg", "cmd", "copy", "entrypoint", "env", "expose", "from",
	"healthcheck", "label", "maintainer", "onbuild", "run", "shell",
	"stopsignal", "user", "volume", "workdir",
)

var dockerWords = set(
	"as", "true", "false", "null", "none",
)

var dockerStringSpec = &spec{strings: "\"'", doubleQuoteEscapes: false}

// lexDockerfile highlights Dockerfile / Containerfile instructions, flags,
// variables, strings and comments. Dockerfile comments are line-leading only,
// so a '#' inside RUN is left as shell text.
func lexDockerfile(code string) string {
	e := &emitter{}
	rest := code
	for len(rest) > 0 {
		idx := strings.IndexByte(rest, '\n')
		if idx < 0 {
			lexDockerLine(e, rest)
			break
		}
		lexDockerLine(e, rest[:idx])
		e.add(kPlain, "\n")
		rest = rest[idx+1:]
	}
	return e.html()
}

func lexDockerLine(e *emitter, line string) {
	lead := leadingWS(line)
	e.add(kPlain, line[:lead])
	body := line[lead:]
	if body == "" {
		return
	}
	if body[0] == '#' {
		e.add(kComment, body)
		return
	}

	i := 0
	if isIdentStart(body[i]) {
		end := scanIdent(body, i)
		word := body[i:end]
		if dockerInstructions[strings.ToLower(word)] {
			e.add(kKeyword, word)
		} else {
			e.add(kPlain, word)
		}
		i = end
	}

	for i < len(body) {
		c := body[i]
		if isSpace(c) {
			j := i + 1
			for j < len(body) && isSpace(body[j]) {
				j++
			}
			e.add(kPlain, body[i:j])
			i = j
			continue
		}

		if c == '\\' {
			e.add(kOperator, body[i:i+1])
			i++
			continue
		}

		if c == '$' {
			end := scanDockerVariable(body, i)
			e.add(kVariable, body[i:end])
			i = end
			continue
		}

		if c == '"' || c == '\'' {
			end := scanCLikeString(body, i, c, dockerStringSpec)
			e.add(kString, body[i:end])
			i = end
			continue
		}

		if strings.HasPrefix(body[i:], "--") {
			j := i + 2
			for j < len(body) && !isSpace(body[j]) {
				j++
			}
			e.add(kAttr, body[i:j])
			i = j
			continue
		}

		if isDigit(c) || (c == '-' && i+1 < len(body) && isDigit(body[i+1])) {
			end := scanNumber(body, i)
			e.add(kNumber, body[i:end])
			i = end
			continue
		}

		if isIdentStart(c) || c >= 0x80 {
			end := scanIdent(body, i)
			word := body[i:end]
			lower := strings.ToLower(word)
			switch {
			case dockerWords[lower]:
				e.add(kKeyword, word)
			case nextNonSpaceIs(body, end, '='):
				e.add(kProperty, word)
			default:
				e.add(kPlain, word)
			}
			i = end
			continue
		}

		if strings.IndexByte("=<>|&", c) >= 0 {
			e.add(kOperator, body[i:i+1])
			i++
			continue
		}
		if strings.IndexByte("[](),:", c) >= 0 {
			e.add(kPunctuation, body[i:i+1])
			i++
			continue
		}
		e.add(kPlain, body[i:i+1])
		i++
	}
}

func scanDockerVariable(s string, start int) int {
	i := start + 1
	if i >= len(s) {
		return i
	}
	if s[i] == '{' {
		if off := strings.IndexByte(s[i:], '}'); off >= 0 {
			return i + off + 1
		}
		return len(s)
	}
	if isIdentStart(s[i]) || isDigit(s[i]) {
		i++
		for i < len(s) && isIdentPart(s[i]) {
			i++
		}
	}
	return i
}

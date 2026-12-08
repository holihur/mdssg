package highlight

import "strings"

var cssValueKeywords = set("inherit", "initial", "unset", "revert", "none", "auto",
	"normal", "bold", "italic", "underline", "block", "inline", "flex", "grid",
	"absolute", "relative", "fixed", "sticky", "static", "hidden", "visible",
	"solid", "dashed", "dotted", "transparent", "currentcolor", "center",
	"left", "right", "top", "bottom", "border-box", "content-box", "nowrap",
	"pointer", "both", "forwards", "linear", "ease", "ease-in", "ease-out",
	"ease-in-out", "infinite", "important", "column", "row", "wrap")

var cssSpec = &spec{
	strings: "\"'",
}

func lexCSS(code string) string {
	e := &emitter{}
	depth := 0
	i := 0
	for i < len(code) {
		c := code[i]

		if isSpace(c) {
			j := i + 1
			for j < len(code) && isSpace(code[j]) {
				j++
			}
			e.add(kPlain, code[i:j])
			i = j
			continue
		}

		if strings.HasPrefix(code[i:], "/*") {
			if off := strings.Index(code[i+2:], "*/"); off >= 0 {
				end := i + 2 + off + 2
				e.add(kComment, code[i:end])
				i = end
			} else {
				e.add(kComment, code[i:])
				i = len(code)
			}
			continue
		}

		if c == '"' || c == '\'' {
			end := scanCLikeString(code, i, c, cssSpec)
			e.add(kString, code[i:end])
			i = end
			continue
		}

		if c == '@' {
			j := i + 1
			for j < len(code) && (isIdentPart(code[j]) || code[j] == '-') {
				j++
			}
			e.add(kKeyword, code[i:j])
			i = j
			continue
		}

		if c == '!' {
			j := i + 1
			for j < len(code) && isSpace(code[j]) {
				j++
			}
			start := j
			for j < len(code) && isIdentPart(code[j]) {
				j++
			}
			if strings.EqualFold(code[start:j], "important") {
				e.add(kKeyword, code[i:j])
				i = j
				continue
			}
			e.add(kOperator, "!")
			i++
			continue
		}

		if c == '#' {
			j := i + 1
			for j < len(code) && (isHexDigit(code[j]) || code[j] == '-' || code[j] == '_') {
				j++
			}
			word := code[i:j]
			allHex := len(word) > 1
			for k := 1; k < len(word) && allHex; k++ {
				if !isHexDigit(word[k]) {
					allHex = false
				}
			}
			if allHex {
				e.add(kNumber, word)
			} else {
				e.add(kTag, word)
			}
			i = j
			continue
		}

		if c == '.' && i+1 < len(code) && (isIdentStart(code[i+1]) || code[i+1] == '-') {
			j := scanCSSIdent(code, i+1)
			e.add(kTag, code[i:j])
			i = j
			continue
		}

		if c == '-' && i+1 < len(code) && isDigit(code[i+1]) {
			end := scanCSSNumber(code, i)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}
		if isDigit(c) || (c == '.' && i+1 < len(code) && isDigit(code[i+1])) {
			end := scanCSSNumber(code, i)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}

		if isIdentStart(c) || c >= 0x80 || (c == '-' && i+1 < len(code) && (isIdentStart(code[i+1]) || code[i+1] == '-')) {
			end := scanCSSIdent(code, i)
			word := code[i:end]
			lower := strings.ToLower(word)

			kind := kPlain
			switch {
			case strings.HasPrefix(word, "--"):
				if nextNonSpaceIs(code, end, ':') {
					kind = kProperty
				} else {
					kind = kVariable
				}
			case cssValueKeywords[lower]:
				kind = kLiteral
			case nextNonSpaceIs(code, end, '('):
				kind = kFunction
			case depth > 0 && nextNonSpaceIs(code, end, ':'):
				kind = kProperty
			case depth == 0 && nextNonSpaceIs(code, end, '{'):
				kind = kTag
			}
			e.add(kind, word)
			i = end
			continue
		}

		switch c {
		case '{':
			depth++
			e.add(kPunctuation, "{")
		case '}':
			if depth > 0 {
				depth--
			}
			e.add(kPunctuation, "}")
		case '(', ')', '[', ']', ';', ',', ':':
			e.add(kPunctuation, code[i:i+1])
		case '>', '+', '~', '*', '=', '^', '$', '|':
			e.add(kOperator, code[i:i+1])
		default:
			e.add(kPlain, code[i:i+1])
		}
		i++
	}
	return e.html()
}

func scanCSSIdent(code string, start int) int {
	i := start
	for i < len(code) {
		c := code[i]
		if isIdentPart(c) || c == '-' || c >= 0x80 {
			i++
			continue
		}
		break
	}
	return i
}

func scanCSSNumber(code string, start int) int {
	i := start
	if code[i] == '-' {
		i++
	}
	for i < len(code) && isDigit(code[i]) {
		i++
	}
	if i < len(code) && code[i] == '.' {
		i++
		for i < len(code) && isDigit(code[i]) {
			i++
		}
	}
	if i < len(code) && (code[i] == 'e' || code[i] == 'E') {
		i++
		if i < len(code) && (code[i] == '+' || code[i] == '-') {
			i++
		}
		for i < len(code) && isDigit(code[i]) {
			i++
		}
	}
	for i < len(code) && (isIdentPart(code[i]) || code[i] == '%') {
		i++
	}
	return i
}

package highlight

import "strings"

var pythonSpec = &spec{
	lineComments: []string{"#"},
	strings:      "\"'",
	keywords:     pyKeywords,
	types:        pyTypes,
	builtins:     pyBuiltins,
	literals:     pyLiterals,
}

func lexPython(code string) string {
	e := &emitter{}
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

		if c == '#' {
			end := lineEnd(code, i)
			e.add(kComment, code[i:end])
			i = end
			continue
		}

		if strings.HasPrefix(code[i:], `"""`) || strings.HasPrefix(code[i:], `'''`) {
			quote := code[i : i+3]
			if off := strings.Index(code[i+3:], quote); off >= 0 {
				end := i + 3 + off + 3
				e.add(kString, code[i:end])
				i = end
			} else {
				e.add(kString, code[i:])
				i = len(code)
			}
			continue
		}

		if c == '"' || c == '\'' {
			end := scanCLikeString(code, i, c, pythonSpec)
			e.add(kString, code[i:end])
			i = end
			continue
		}

		if c == '@' {
			j := i + 1
			for j < len(code) && (isIdentPart(code[j]) || code[j] == '.') {
				j++
			}
			e.add(kMeta, code[i:j])
			i = j
			continue
		}

		if isDigit(c) || (c == '.' && i+1 < len(code) && isDigit(code[i+1])) {
			end := scanNumber(code, i)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}

		if isIdentStart(c) || c >= 0x80 {
			end := scanIdent(code, i)
			word := code[i:end]
			kind := classifyWord(word, pythonSpec)
			if kind == kPlain && nextNonSpaceIs(code, end, '(') {
				kind = kFunction
			}
			e.add(kind, word)
			i = end
			continue
		}

		if strings.IndexByte("+-*/%=<>!&|^~:@", c) >= 0 {
			e.add(kOperator, code[i:i+1])
			i++
			continue
		}
		if strings.IndexByte("(){}[];,", c) >= 0 {
			e.add(kPunctuation, code[i:i+1])
			i++
			continue
		}

		e.add(kPlain, code[i:i+1])
		i++
	}
	return e.html()
}

var jsonSpec = &spec{
	strings:            "\"'",
	doubleQuoteEscapes: true,
}

func lexJSON(code string) string {
	e := &emitter{}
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

		if strings.HasPrefix(code[i:], "//") {
			end := lineEnd(code, i)
			e.add(kComment, code[i:end])
			i = end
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
			end := scanCLikeString(code, i, c, jsonSpec)
			j := end
			for j < len(code) && (code[j] == ' ' || code[j] == '\t') {
				j++
			}
			if j < len(code) && code[j] == ':' {
				e.add(kProperty, code[i:end])
			} else {
				e.add(kString, code[i:end])
			}
			i = end
			continue
		}

		if c == '-' && i+1 < len(code) && isDigit(code[i+1]) {
			end := scanNumber(code, i+1)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}
		if isDigit(c) {
			end := scanNumber(code, i)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}

		if isIdentStart(c) {
			end := scanIdent(code, i)
			word := code[i:end]
			if word == "true" || word == "false" || word == "null" {
				e.add(kLiteral, word)
			} else {
				e.add(kPlain, word)
			}
			i = end
			continue
		}

		if strings.IndexByte("{}[],:", c) >= 0 {
			e.add(kPunctuation, code[i:i+1])
			i++
			continue
		}

		e.add(kPlain, code[i:i+1])
		i++
	}
	return e.html()
}

var shellSpec = &spec{
	lineComments: []string{"#"},
	strings:      "\"'`",
	rawQuotes:    "'",
	keywords:     shellKeywords,
	builtins:     shellBuiltins,
	literals:     shellLiterals,
}

func lexShell(code string) string {
	e := &emitter{}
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

		if i == 0 && strings.HasPrefix(code, "#!") {
			end := lineEnd(code, i)
			e.add(kMeta, code[i:end])
			i = end
			continue
		}

		if c == '#' && (i == 0 || isSpace(code[i-1])) {
			end := lineEnd(code, i)
			e.add(kComment, code[i:end])
			i = end
			continue
		}

		if strings.IndexByte("\"'`", c) >= 0 {
			end := scanCLikeString(code, i, c, shellSpec)
			e.add(kString, code[i:end])
			i = end
			continue
		}

		if c == '$' {
			j := i + 1
			if j < len(code) && code[j] == '{' {
				if off := strings.IndexByte(code[j:], '}'); off >= 0 {
					e.add(kVariable, code[i:j+off+1])
					i = j + off + 1
					continue
				}
			}
			if j < len(code) && (isIdentStart(code[j]) || isDigit(code[j]) || strings.IndexByte("?@*#!$-", code[j]) >= 0) {
				j++
				for j < len(code) && (isIdentPart(code[j]) || code[j] == '?') {
					j++
				}
				e.add(kVariable, code[i:j])
				i = j
				continue
			}
			e.add(kPlain, "$")
			i++
			continue
		}

		if isDigit(c) {
			end := scanNumber(code, i)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}

		if isIdentStart(c) {
			end := scanIdent(code, i)
			word := code[i:end]
			kind := classifyWord(word, shellSpec)
			if kind == kPlain && nextNonSpaceIs(code, end, '(') {
				kind = kFunction
			}
			e.add(kind, word)
			i = end
			continue
		}

		if strings.IndexByte("|&;<=>", c) >= 0 {
			e.add(kOperator, code[i:i+1])
			i++
			continue
		}
		if strings.IndexByte("(){}[]", c) >= 0 {
			e.add(kPunctuation, code[i:i+1])
			i++
			continue
		}

		e.add(kPlain, code[i:i+1])
		i++
	}
	return e.html()
}

package highlight

import "strings"

type spec struct {
	lineComments       []string
	blockOpen          string
	blockClose         string
	strings            string
	rawQuotes          string
	doubleQuoteEscapes bool
	keywords           map[string]bool
	types              map[string]bool
	builtins           map[string]bool
	literals           map[string]bool
	ignoreCase         bool
	preprocessor       bool
	decorators         bool
}

var (
	goSpec = &spec{
		lineComments: []string{"//"},
		blockOpen:    "/*",
		blockClose:   "*/",
		strings:      "\"`",
		rawQuotes:    "`",
		keywords:     goKeywords,
		types:        goTypes,
		builtins:     goBuiltins,
		literals:     goLiterals,
	}
	jsSpec = &spec{
		lineComments: []string{"//"},
		blockOpen:    "/*",
		blockClose:   "*/",
		strings:      "\"'`",
		keywords:     jsKeywords,
		types:        jsTypes,
		builtins:     jsBuiltins,
		literals:     jsLiterals,
	}
	tsSpec = &spec{
		lineComments: []string{"//"},
		blockOpen:    "/*",
		blockClose:   "*/",
		strings:      "\"'`",
		keywords:     merge(jsKeywords, "abstract", "as", "asserts", "declare", "enum", "implements", "infer", "interface", "is", "keyof", "namespace", "readonly", "satisfies", "type", "unique"),
		types:        merge(jsTypes, "Awaited", "Partial", "Pick", "Omit", "Record", "Exclude", "Extract", "ReturnType", "Parameters", "NonNullable", "Readonly", "bigint"),
		builtins:     jsBuiltins,
		literals:     jsLiterals,
	}
	sqlSpec = &spec{
		lineComments:       []string{"--"},
		blockOpen:          "/*",
		blockClose:         "*/",
		strings:            "'\"",
		doubleQuoteEscapes: true,
		keywords:           sqlKeywords,
		types:              sqlTypes,
		literals:           sqlLiterals,
		ignoreCase:         true,
	}
	cSpec = &spec{
		lineComments: []string{"//"},
		blockOpen:    "/*",
		blockClose:   "*/",
		strings:      "\"'",
		keywords:     cKeywords,
		types:        cTypes,
		builtins:     cBuiltins,
		literals:     cLiterals,
		preprocessor: true,
	}
	rustSpec = &spec{
		lineComments: []string{"//"},
		blockOpen:    "/*",
		blockClose:   "*/",
		strings:      "\"'",
		keywords:     rustKeywords,
		types:        rustTypes,
		builtins:     rustBuiltins,
		literals:     rustLiterals,
	}
	javaSpec = &spec{
		lineComments: []string{"//"},
		blockOpen:    "/*",
		blockClose:   "*/",
		strings:      "\"'",
		keywords:     javaKeywords,
		types:        javaTypes,
		builtins:     javaBuiltins,
		literals:     javaLiterals,
		decorators:   true,
	}
)

func lexGo(code string) string   { return lexCLike(code, goSpec) }
func lexJS(code string) string   { return lexCLike(code, jsSpec) }
func lexTS(code string) string   { return lexCLike(code, tsSpec) }
func lexC(code string) string    { return lexCLike(code, cSpec) }
func lexRust(code string) string { return lexCLike(code, rustSpec) }
func lexJava(code string) string { return lexCLike(code, javaSpec) }
func lexSQL(code string) string  { return lexCLike(code, sqlSpec) }

func lexCLike(code string, s *spec) string {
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

		if s.preprocessor && c == '#' && (i == 0 || code[i-1] == '\n') {
			end := lineEnd(code, i)
			e.add(kMeta, code[i:end])
			i = end
			continue
		}

		lineComment := false
		for _, prefix := range s.lineComments {
			if strings.HasPrefix(code[i:], prefix) {
				end := lineEnd(code, i)
				e.add(kComment, code[i:end])
				i = end
				lineComment = true
				break
			}
		}
		if lineComment {
			continue
		}

		if s.blockOpen != "" && strings.HasPrefix(code[i:], s.blockOpen) {
			if off := strings.Index(code[i+len(s.blockOpen):], s.blockClose); off >= 0 {
				end := i + len(s.blockOpen) + off + len(s.blockClose)
				e.add(kComment, code[i:end])
				i = end
			} else {
				e.add(kComment, code[i:])
				i = len(code)
			}
			continue
		}

		if s.decorators && c == '@' {
			j := i + 1
			for j < len(code) && (isIdentPart(code[j]) || code[j] == '.') {
				j++
			}
			e.add(kMeta, code[i:j])
			i = j
			continue
		}

		if strings.IndexByte(s.strings, c) >= 0 {
			end := scanCLikeString(code, i, c, s)
			e.add(kString, code[i:end])
			i = end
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
			kind := classifyWord(word, s)
			if kind == kPlain && nextNonSpaceIs(code, end, '(') {
				kind = kFunction
			}
			e.add(kind, word)
			i = end
			continue
		}

		if strings.IndexByte("+-*/%=<>!&|^~?:", c) >= 0 {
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

func classifyWord(word string, s *spec) Kind {
	key := word
	if s.ignoreCase {
		key = strings.ToLower(word)
	}
	switch {
	case s.keywords[key]:
		return kKeyword
	case s.types[key]:
		return kType
	case s.builtins[key]:
		return kBuiltin
	case s.literals[key]:
		return kLiteral
	}
	return kPlain
}

func scanCLikeString(code string, start int, quote byte, s *spec) int {
	raw := strings.IndexByte(s.rawQuotes, quote) >= 0
	multiline := quote == '`' || raw
	i := start + 1
	for i < len(code) {
		c := code[i]
		if !raw && c == '\\' {
			i += 2
			continue
		}
		if c == quote {
			if s.doubleQuoteEscapes && i+1 < len(code) && code[i+1] == quote {
				i += 2
				continue
			}
			return i + 1
		}
		if !multiline && c == '\n' {
			return i
		}
		i++
	}
	return len(code)
}

func nextNonSpaceIs(code string, i int, c byte) bool {
	for i < len(code) && (code[i] == ' ' || code[i] == '\t') {
		i++
	}
	return i < len(code) && code[i] == c
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isHexDigit(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || isDigit(c)
}

func scanIdent(code string, start int) int {
	i := start
	for i < len(code) {
		c := code[i]
		if isIdentPart(c) || c >= 0x80 {
			i++
			continue
		}
		break
	}
	return i
}

func scanNumber(code string, start int) int {
	i := start
	if code[i] == '0' && i+1 < len(code) {
		switch code[i+1] {
		case 'x', 'X', 'b', 'B', 'o', 'O':
			i += 2
			for i < len(code) && (isHexDigit(code[i]) || code[i] == '_') {
				i++
			}
			return i
		}
	}
	for i < len(code) && (isDigit(code[i]) || code[i] == '_') {
		i++
	}
	if i < len(code) && code[i] == '.' {
		i++
		for i < len(code) && (isDigit(code[i]) || code[i] == '_') {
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
	for i < len(code) && strings.IndexByte("fFlLuUdD", code[i]) >= 0 {
		i++
	}
	return i
}

func lineEnd(code string, start int) int {
	if idx := strings.IndexByte(code[start:], '\n'); idx >= 0 {
		return start + idx
	}
	return len(code)
}

package highlight

import "strings"

var witKeywords = set(
	"package", "interface", "world", "import", "export", "use", "type",
	"resource", "record", "enum", "variant", "flags", "func", "constructor",
	"static", "async", "include", "with", "as", "from", "throws", "where",
)

var witTypes = set(
	"bool", "u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64",
	"f32", "f64", "char", "string", "list", "option", "result", "tuple",
	"future", "stream", "own", "borrow", "error-context",
)

var witLiterals = set("true", "false")

// lexWIT highlights WebAssembly Interface Types (WIT) files: package paths,
// interfaces/worlds, resources, records, enums, variants, functions and
// primitive types.
func lexWIT(code string) string {
	e := &emitter{}
	i := 0
	pathNext := false
	declNext := false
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
			end := scanWITBlockComment(code, i)
			e.add(kComment, code[i:end])
			i = end
			continue
		}

		if pathNext && c != ';' {
			end := scanWITPath(code, i)
			if end > i {
				e.add(kType, code[i:end])
				pathNext = false
				i = end
				continue
			}
		}

		if c == '"' {
			end := scanWATString(code, i)
			e.add(kString, code[i:end])
			i = end
			continue
		}

		if c == '@' {
			end := scanWITAnnotation(code, i)
			e.add(kMeta, code[i:end])
			i = end
			continue
		}

		if c == '-' && i+1 < len(code) && code[i+1] == '>' {
			e.add(kOperator, "->")
			i += 2
			continue
		}

		if strings.IndexByte("{}()<>:;,.", c) >= 0 {
			if c == '{' || c == '}' || c == ';' {
				declNext = false
			}
			e.add(kPunctuation, code[i:i+1])
			i++
			continue
		}

		if c == '=' {
			e.add(kOperator, code[i:i+1])
			i++
			continue
		}

		if isDigit(c) {
			end := scanWITNumber(code, i)
			e.add(kNumber, code[i:end])
			i = end
			continue
		}

		end := scanWITAtom(code, i)
		if end == i {
			e.add(kPlain, code[i:i+1])
			i++
			continue
		}
		word := code[i:end]
		lower := strings.ToLower(word)
		switch {
		case witKeywords[lower]:
			e.add(kKeyword, word)
			if lower == "package" {
				pathNext = true
			}
			if lower == "interface" || lower == "world" || lower == "type" ||
				lower == "resource" || lower == "record" || lower == "enum" ||
				lower == "variant" || lower == "flags" || lower == "import" ||
				lower == "export" {
				declNext = true
			}
		case witTypes[lower]:
			e.add(kType, word)
		case witLiterals[lower]:
			e.add(kLiteral, word)
		case witFunctionName(code, end):
			e.add(kFunction, word)
		case declNext:
			e.add(kType, word)
			declNext = false
		case nextNonSpaceIs(code, end, ':'):
			e.add(kProperty, word)
		default:
			e.add(kPlain, word)
		}
		i = end
	}
	return e.html()
}

func scanWITBlockComment(code string, start int) int {
	depth := 0
	for i := start; i < len(code); {
		if strings.HasPrefix(code[i:], "/*") {
			depth++
			i += 2
			continue
		}
		if strings.HasPrefix(code[i:], "*/") {
			depth--
			i += 2
			if depth == 0 {
				return i
			}
			continue
		}
		i++
	}
	return len(code)
}

func scanWITAnnotation(code string, start int) int {
	i := start + 1
	for i < len(code) {
		c := code[i]
		if isSpace(c) || strings.IndexByte("(){}<>,;:", c) >= 0 {
			break
		}
		i++
	}
	return i
}

func scanWITPath(code string, start int) int {
	i := start
	for i < len(code) {
		c := code[i]
		if isSpace(c) || c == ';' || c == '{' || c == '}' || c == '(' || c == ')' {
			break
		}
		i++
	}
	return i
}

func scanWITNumber(code string, start int) int {
	i := start
	for i < len(code) {
		c := code[i]
		if isDigit(c) || c == '.' || c == '_' {
			i++
			continue
		}
		if (c == 'e' || c == 'E' || c == 'x' || c == 'X') ||
			(c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			i++
			continue
		}
		if (c == '+' || c == '-') && i > start && (code[i-1] == 'e' || code[i-1] == 'E') {
			i++
			continue
		}
		break
	}
	return i
}

func scanWITAtom(code string, start int) int {
	i := start
	for i < len(code) {
		c := code[i]
		if isSpace(c) || strings.IndexByte("{}()<>:;,.@\"", c) >= 0 {
			break
		}
		if c == '/' && i+1 < len(code) && (code[i+1] == '/' || code[i+1] == '*') {
			break
		}
		i++
	}
	return i
}

func witFunctionName(code string, end int) bool {
	j := end
	for j < len(code) && (code[j] == ' ' || code[j] == '\t') {
		j++
	}
	if j >= len(code) || code[j] != ':' {
		return false
	}
	j++
	for j < len(code) && (code[j] == ' ' || code[j] == '\t') {
		j++
	}
	rest := strings.ToLower(code[j:])
	for _, prefix := range []string{"func", "static func", "async func"} {
		if strings.HasPrefix(rest, prefix) {
			return true
		}
	}
	return false
}

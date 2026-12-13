package highlight

import "strings"

var watKeywords = set(
	"module", "func", "param", "result", "local", "global", "memory", "table",
	"type", "import", "export", "data", "elem", "start", "mut", "rec", "sub",
	"final", "shared", "item", "block", "loop", "if", "then", "else", "end",
	"br", "br_if", "br_table", "call", "call_indirect", "return", "select",
	"drop", "nop", "unreachable", "ref", "try", "catch", "catch_all", "throw",
	"rethrow", "delegate",
)

var watTypes = set(
	"i32", "i64", "f32", "f64", "v128", "funcref", "externref", "anyref",
	"eqref", "i31ref", "structref", "arrayref", "nullref", "nullfuncref",
	"nullexternref", "exnref", "dataref", "elemref",
)

var watLiterals = set(
	"true", "false", "null", "nan", "inf",
)

// lexWAT highlights WebAssembly text format: nested block comments, strings,
// $identifiers, types, declaration keywords, instructions and numbers.
func lexWAT(code string) string {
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

		if strings.HasPrefix(code[i:], ";;") {
			end := lineEnd(code, i)
			e.add(kComment, code[i:end])
			i = end
			continue
		}

		if strings.HasPrefix(code[i:], "(;") {
			end := scanWATBlockComment(code, i)
			e.add(kComment, code[i:end])
			i = end
			continue
		}

		if c == '"' {
			end := scanWATString(code, i)
			e.add(kString, code[i:end])
			i = end
			continue
		}

		if c == '(' || c == ')' {
			e.add(kPunctuation, code[i:i+1])
			i++
			continue
		}

		if c == '$' {
			end := scanWATAtom(code, i)
			e.add(kVariable, code[i:end])
			i = end
			continue
		}

		end := scanWATAtom(code, i)
		if end == i {
			e.add(kPlain, code[i:i+1])
			i++
			continue
		}
		word := code[i:end]
		lower := strings.ToLower(word)
		switch {
		case isWATNumber(word):
			e.add(kNumber, word)
		case strings.HasPrefix(word, "@"):
			e.add(kMeta, word)
		case strings.HasSuffix(word, "="):
			e.add(kProperty, word)
		case watTypes[lower]:
			e.add(kType, word)
		case watLiterals[lower]:
			e.add(kLiteral, word)
		case watKeywords[lower]:
			e.add(kKeyword, word)
		case strings.Contains(word, "."):
			e.add(kBuiltin, word)
		default:
			e.add(kPlain, word)
		}
		i = end
	}
	return e.html()
}

func scanWATBlockComment(code string, start int) int {
	depth := 0
	for i := start; i < len(code); {
		if strings.HasPrefix(code[i:], "(;") {
			depth++
			i += 2
			continue
		}
		if strings.HasPrefix(code[i:], ";)") {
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

func scanWATString(code string, start int) int {
	i := start + 1
	for i < len(code) {
		switch code[i] {
		case '\\':
			i += 2
			continue
		case '"':
			return i + 1
		case '\n':
			return i
		}
		i++
	}
	return len(code)
}

func scanWATAtom(code string, start int) int {
	i := start
	for i < len(code) {
		c := code[i]
		if isSpace(c) || c == '(' || c == ')' || c == '"' {
			break
		}
		if c == ';' && i+1 < len(code) && (code[i+1] == ';' || code[i+1] == ')') {
			break
		}
		i++
	}
	return i
}

func isWATNumber(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '+' || s[i] == '-' {
		i++
		if i == len(s) {
			return false
		}
	}
	rest := strings.ToLower(s[i:])
	if strings.HasPrefix(rest, "nan") || strings.HasPrefix(rest, "inf") {
		return true
	}
	return isDigit(rest[0])
}

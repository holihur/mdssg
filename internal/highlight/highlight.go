// Package highlight implements a small, dependency-free syntax highlighter.
//
// It tokenises source code with hand-written scanners (one family per
// language) and emits HTML spans with tok-* classes. Unknown languages are
// escaped and returned unchanged.
package highlight

import (
	"html"
	"strings"
)

type Kind uint8

const (
	kPlain Kind = iota
	kComment
	kKeyword
	kString
	kNumber
	kLiteral
	kFunction
	kType
	kOperator
	kPunctuation
	kTag
	kAttr
	kProperty
	kBuiltin
	kVariable
	kMeta
	kAdded
	kDeleted
)

func kindClass(k Kind) string {
	switch k {
	case kComment:
		return "comment"
	case kKeyword:
		return "keyword"
	case kString:
		return "string"
	case kNumber:
		return "number"
	case kLiteral:
		return "literal"
	case kFunction:
		return "function"
	case kType:
		return "type"
	case kOperator:
		return "operator"
	case kPunctuation:
		return "punct"
	case kTag:
		return "tag"
	case kAttr:
		return "attr"
	case kProperty:
		return "property"
	case kBuiltin:
		return "builtin"
	case kVariable:
		return "variable"
	case kMeta:
		return "meta"
	case kAdded:
		return "added"
	case kDeleted:
		return "deleted"
	}
	return ""
}

var escaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	"\"", "&quot;",
)

func escapeText(s string) string { return escaper.Replace(s) }

// emitter merges adjacent tokens of the same kind to keep output compact.
type emitter struct {
	b    strings.Builder
	kind Kind
	buf  strings.Builder
}

func (e *emitter) add(kind Kind, s string) {
	if s == "" {
		return
	}
	if kind != e.kind {
		e.flush()
		e.kind = kind
	}
	e.buf.WriteString(s)
}

// addRaw inserts already-rendered HTML (used for nested languages).
func (e *emitter) addRaw(s string) {
	e.flush()
	e.b.WriteString(s)
}

func (e *emitter) flush() {
	if e.buf.Len() == 0 {
		return
	}
	text := escapeText(e.buf.String())
	if e.kind == kPlain {
		e.b.WriteString(text)
	} else {
		e.b.WriteString(`<span class="tok-`)
		e.b.WriteString(kindClass(e.kind))
		e.b.WriteString(`">`)
		e.b.WriteString(text)
		e.b.WriteString(`</span>`)
	}
	e.buf.Reset()
}

func (e *emitter) html() string {
	e.flush()
	return e.b.String()
}

var lexers = map[string]func(string) string{
	"go":            lexGo,
	"golang":        lexGo,
	"js":            lexJS,
	"javascript":    lexJS,
	"jsx":           lexJS,
	"mjs":           lexJS,
	"cjs":           lexJS,
	"ts":            lexTS,
	"typescript":    lexTS,
	"tsx":           lexTS,
	"py":            lexPython,
	"python":        lexPython,
	"json":          lexJSON,
	"jsonc":         lexJSON,
	"sh":            lexShell,
	"bash":          lexShell,
	"shell":         lexShell,
	"zsh":           lexShell,
	"fish":          lexShell,
	"html":          lexMarkup,
	"xml":           lexMarkup,
	"svg":           lexMarkup,
	"vue":           lexMarkup,
	"css":           lexCSS,
	"scss":          lexCSS,
	"sass":          lexCSS,
	"less":          lexCSS,
	"sql":           lexSQL,
	"yaml":          lexYAML,
	"yml":           lexYAML,
	"toml":          lexTOML,
	"ini":           lexTOML,
	"diff":          lexDiff,
	"patch":         lexDiff,
	"c":             lexC,
	"h":             lexC,
	"cpp":           lexC,
	"c++":           lexC,
	"cc":            lexC,
	"hpp":           lexC,
	"rs":            lexRust,
	"rust":          lexRust,
	"java":          lexJava,
	"dockerfile":    lexDockerfile,
	"docker":        lexDockerfile,
	"containerfile": lexDockerfile,
	"wat":           lexWAT,
	"wast":          lexWAT,
	"webassembly":   lexWAT,
	"wit":           lexWIT,
}

// Supported reports whether lang has a built-in highlighter.
func Supported(lang string) bool {
	_, ok := lexers[normalizeLang(lang)]
	return ok
}

// Names returns the supported language names (unsorted).
func Names() []string {
	names := make([]string, 0, len(lexers))
	for name := range lexers {
		names = append(names, name)
	}
	return names
}

// Span is a run of source text with an optional highlight class (for example
// "keyword" or "string"). An empty Class means plain text.
type Span struct {
	Text  string
	Class string
}

// Spans tokenises code into flat, decoded runs. It is intended for non-HTML
// backends such as the PDF writer.
func Spans(code, lang string) []Span {
	return parseSpans(Render(code, lang))
}

func parseSpans(s string) []Span {
	var spans []Span
	appendPlain := func(text string) {
		if text == "" {
			return
		}
		spans = append(spans, Span{Text: html.UnescapeString(text)})
	}
	const open = `<span class="tok-`
	for len(s) > 0 {
		start := strings.Index(s, open)
		if start < 0 {
			appendPlain(s)
			break
		}
		appendPlain(s[:start])
		rest := s[start+len(open):]
		quote := strings.IndexByte(rest, '"')
		if quote < 0 {
			appendPlain(s[start:])
			break
		}
		class := rest[:quote]
		closeTag := strings.IndexByte(rest[quote:], '>')
		if closeTag < 0 {
			appendPlain(s[start:])
			break
		}
		textStart := quote + closeTag + 1
		end := strings.Index(rest[textStart:], "</span>")
		if end < 0 {
			appendPlain(s[start:])
			break
		}
		spans = append(spans, Span{Text: html.UnescapeString(rest[textStart : textStart+end]), Class: class})
		s = rest[textStart+end+len("</span>"):]
	}
	return spans
}

// Render escapes code and wraps recognised tokens in HTML spans. Unknown
// languages are escaped without highlighting.
func Render(code, lang string) string {
	fn, ok := lexers[normalizeLang(lang)]
	if !ok {
		return escapeText(code)
	}
	return fn(code)
}

func normalizeLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	lang = strings.TrimPrefix(lang, "{")
	lang = strings.TrimPrefix(lang, ".")
	lang = strings.TrimSuffix(lang, "}")
	if i := strings.IndexAny(lang, " \t"); i >= 0 {
		lang = lang[:i]
	}
	return lang
}

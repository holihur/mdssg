package highlight

import "strings"

var htmlSpec = &spec{
	strings:   "\"'",
	rawQuotes: "\"'",
}

func lexMarkup(code string) string {
	e := &emitter{}
	i := 0
	for i < len(code) {
		if strings.HasPrefix(code[i:], "<!--") {
			if off := strings.Index(code[i+4:], "-->"); off >= 0 {
				end := i + 4 + off + 3
				e.add(kComment, code[i:end])
				i = end
			} else {
				e.add(kComment, code[i:])
				i = len(code)
			}
			continue
		}
		if strings.HasPrefix(code[i:], "<![CDATA[") {
			if off := strings.Index(code[i+9:], "]]>"); off >= 0 {
				end := i + 9 + off + 3
				e.add(kMeta, code[i:end])
				i = end
			} else {
				e.add(kMeta, code[i:])
				i = len(code)
			}
			continue
		}

		if code[i] != '<' {
			j := strings.IndexByte(code[i:], '<')
			if j < 0 {
				j = len(code) - i
			}
			e.add(kPlain, code[i:i+j])
			i += j
			continue
		}

		if i+1 < len(code) && (code[i+1] == '!' || code[i+1] == '?') {
			if off := strings.IndexByte(code[i:], '>'); off >= 0 {
				end := i + off + 1
				e.add(kMeta, code[i:end])
				i = end
			} else {
				e.add(kMeta, code[i:])
				i = len(code)
			}
			continue
		}

		j := i + 1
		closing := false
		if j < len(code) && code[j] == '/' {
			closing = true
			j++
		}
		nameStart := j
		for j < len(code) && isTagNameByte(code[j]) {
			j++
		}
		if j == nameStart {
			e.add(kPlain, "<")
			i++
			continue
		}
		name := code[nameStart:j]

		e.add(kPunctuation, "<")
		if closing {
			e.add(kPunctuation, "/")
		}
		e.add(kTag, name)

		for j < len(code) {
			c := code[j]
			if c == '>' {
				e.add(kPunctuation, ">")
				j++
				break
			}
			if c == '/' && j+1 < len(code) && code[j+1] == '>' {
				e.add(kPunctuation, "/>")
				j += 2
				break
			}
			if isSpace(c) {
				e.add(kPlain, code[j:j+1])
				j++
				continue
			}
			if c == '=' {
				e.add(kOperator, "=")
				j++
				continue
			}
			if c == '"' || c == '\'' {
				end := scanCLikeString(code, j, c, htmlSpec)
				e.add(kString, code[j:end])
				j = end
				continue
			}
			if c == '/' {
				e.add(kOperator, "/")
				j++
				continue
			}
			start := j
			for j < len(code) && !isSpace(code[j]) && code[j] != '=' && code[j] != '>' && code[j] != '/' {
				j++
			}
			if j == start {
				j++
			}
			e.add(kAttr, code[start:j])
		}
		i = j

		lowerName := strings.ToLower(name)
		if !closing && (lowerName == "script" || lowerName == "style") {
			if idx := indexFold(code[i:], "</"+lowerName); idx >= 0 {
				inner := code[i : i+idx]
				if lowerName == "script" {
					e.addRaw(lexJS(inner))
				} else {
					e.addRaw(lexCSS(inner))
				}
				i += idx
			}
		}
	}
	return e.html()
}

func indexFold(s, sub string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sub))
}

func isTagNameByte(c byte) bool {
	return isIdentPart(c) || c == '-' || c == ':' || c == '.'
}

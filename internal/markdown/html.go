package markdown

import "strings"

// scanHTMLTag scans a complete HTML open or closing tag starting at '<'.
// It accepts attributes, quoted values (including newlines) and self-closing
// tags, but rejects malformed names or missing whitespace between attributes.
func scanHTMLTag(s string, start int) (int, bool) {
	if start >= len(s) || s[start] != '<' {
		return 0, false
	}
	i := start + 1
	if i < len(s) && s[i] == '/' {
		i++
		j := i
		if j >= len(s) || !isAlpha(s[j]) {
			return 0, false
		}
		j++
		for j < len(s) && (isAlpha(s[j]) || isDigit(s[j]) || s[j] == '-') {
			j++
		}
		for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n') {
			j++
		}
		if j < len(s) && s[j] == '>' {
			return j + 1, true
		}
		return 0, false
	}

	if i >= len(s) || !isAlpha(s[i]) {
		return 0, false
	}
	j := i + 1
	for j < len(s) && (isAlpha(s[j]) || isDigit(s[j]) || s[j] == '-') {
		j++
	}
	_ = i
	for {
		spaceStart := j
		for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
			j++
		}
		if j >= len(s) {
			return 0, false
		}
		if s[j] == '>' {
			return j + 1, true
		}
		if s[j] == '/' && j+1 < len(s) && s[j+1] == '>' {
			return j + 2, true
		}
		if j == spaceStart {
			return 0, false // attributes must be separated by whitespace
		}
		if !isAlpha(s[j]) && s[j] != '_' && s[j] != ':' {
			return 0, false
		}
		j++
		for j < len(s) && (isAlpha(s[j]) || isDigit(s[j]) || strings.IndexByte("_.:-", s[j]) >= 0) {
			j++
		}
		k := j
		for k < len(s) && (s[k] == ' ' || s[k] == '\t' || s[k] == '\n' || s[k] == '\r') {
			k++
		}
		if k < len(s) && s[k] == '=' {
			k++
			for k < len(s) && (s[k] == ' ' || s[k] == '\t' || s[k] == '\n' || s[k] == '\r') {
				k++
			}
			if k >= len(s) {
				return 0, false
			}
			if s[k] == '"' || s[k] == '\'' {
				q := s[k]
				k++
				for k < len(s) && s[k] != q {
					k++
				}
				if k >= len(s) {
					return 0, false
				}
				k++
			} else {
				v := k
				for k < len(s) && !isSpaceByte(s[k]) && s[k] != '>' {
					if s[k] == '"' || s[k] == '\'' || s[k] == '<' || s[k] == '=' || s[k] == '`' {
						return 0, false
					}
					k++
				}
				if k == v {
					return 0, false
				}
			}
			j = k
		}
	}
}

func isInlineHTML(s string, start int) (int, bool) {
	if strings.HasPrefix(s[start:], "<!-->") {
		return start + 5, true
	}
	if strings.HasPrefix(s[start:], "<!--->") {
		return start + 6, true
	}
	if strings.HasPrefix(s[start:], "<!--") {
		if off := strings.Index(s[start+4:], "-->"); off >= 0 {
			return start + 4 + off + 3, true
		}
		return 0, false
	}
	if strings.HasPrefix(s[start:], "<?") {
		if off := strings.Index(s[start+2:], "?>"); off >= 0 {
			return start + 2 + off + 2, true
		}
		return 0, false
	}
	if strings.HasPrefix(s[start:], "<![CDATA[") {
		if off := strings.Index(s[start+9:], "]]>"); off >= 0 {
			return start + 9 + off + 3, true
		}
		return 0, false
	}
	if strings.HasPrefix(s[start:], "<!") {
		if end := strings.IndexByte(s[start+2:], '>'); end >= 0 {
			return start + 2 + end + 1, true
		}
		return 0, false
	}
	return scanHTMLTag(s, start)
}

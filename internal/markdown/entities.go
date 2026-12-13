package markdown

import (
	"html"
	"strings"
)

// decodeEntities decodes only complete HTML character references. Go's
// html.UnescapeString also accepts several semicolon-less legacy names, which
// CommonMark does not.
func decodeEntities(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		j := strings.IndexByte(s[i:], ';')
		if j < 0 || j > 32 {
			b.WriteByte(s[i])
			i++
			continue
		}
		ref := s[i : i+j+1]
		body := ref[1 : len(ref)-1]
		valid := false
		if strings.HasPrefix(body, "#") {
			num := body[1:]
			hex := strings.HasPrefix(num, "x") || strings.HasPrefix(num, "X")
			if hex {
				num = num[1:]
			}
			if len(num) > 0 && len(num) <= 7 {
				valid = true
				for k := 0; k < len(num); k++ {
					c := num[k]
					if hex {
						if !isHex(c) {
							valid = false
							break
						}
					} else if !isDigit(c) {
						valid = false
						break
					}
				}
			}
		} else if len(body) >= 2 && len(body) <= 32 && isAlpha(body[0]) {
			valid = true
			for k := 1; k < len(body); k++ {
				if !isAlpha(body[k]) && !isDigit(body[k]) {
					valid = false
					break
				}
			}
		}
		if valid {
			decoded := html.UnescapeString(ref)
			if decoded != ref {
				b.WriteString(decoded)
				i += j + 1
				continue
			}
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

func isHex(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

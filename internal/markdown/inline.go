package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// --- inline linked list ---------------------------------------------------

type delim struct {
	char     byte
	count    int
	canOpen  bool
	canClose bool
}

type inlineItem struct {
	node  *Node
	delim *delim
	prev  *inlineItem
	next  *inlineItem
}

type inlineList struct {
	head *inlineItem
	tail *inlineItem
}

func (l *inlineList) append(item *inlineItem) {
	item.prev = l.tail
	item.next = nil
	if l.tail != nil {
		l.tail.next = item
	} else {
		l.head = item
	}
	l.tail = item
}

func (l *inlineList) appendNode(n *Node) {
	l.append(&inlineItem{node: n})
}

func (l *inlineList) appendDelim(d *delim) {
	l.append(&inlineItem{delim: d})
}

func (l *inlineList) trimTrailingSpaces() int {
	item := l.tail
	if item == nil || item.node == nil || item.node.Kind != Text {
		return 0
	}
	lit := item.node.Literal
	n := len(lit) - len(strings.TrimRight(lit, " "))
	item.node.Literal = lit[:len(lit)-n]
	return n
}

func itemNode(item *inlineItem) *Node {
	if item.node != nil {
		return item.node
	}
	return &Node{Kind: Text, Literal: strings.Repeat(string(item.delim.char), item.delim.count)}
}

func (l *inlineList) nodes() []*Node {
	var out []*Node
	for item := l.head; item != nil; item = item.next {
		out = append(out, itemNode(item))
	}
	return mergeText(out)
}

// --- inline parser --------------------------------------------------------

func parseInline(s string, refs map[string]linkRef) []*Node {
	l := &inlineList{}
	i := 0
	for i < len(s) {
		c := s[i]
		switch c {
		case '\\':
			if i+1 < len(s) {
				if s[i+1] == '\n' {
					l.trimTrailingSpaces()
					l.appendNode(&Node{Kind: HardBreak})
					i += 2
					continue
				}
				if isASCIIPunct(s[i+1]) {
					l.appendNode(&Node{Kind: Text, Literal: s[i+1 : i+2]})
					i += 2
					continue
				}
			}
			l.appendNode(&Node{Kind: Text, Literal: "\\"})
			i++

		case '`':
			n, content, next, ok := scanCodeSpan(s, i)
			if ok {
				l.appendNode(&Node{Kind: Code, Literal: content})
				i = next
			} else {
				l.appendNode(&Node{Kind: Text, Literal: s[i : i+n]})
				i += n
			}

		case '*', '_', '~':
			n := runLength(s, i, c)
			prev, _ := utf8.DecodeLastRuneInString(s[:i])
			next, _ := utf8.DecodeRuneInString(s[i+n:])
			canOpen, canClose := flanking(prev, next, c)
			if c == '~' && n < 2 {
				l.appendNode(&Node{Kind: Text, Literal: s[i : i+n]})
			} else {
				l.appendDelim(&delim{char: c, count: n, canOpen: canOpen, canClose: canClose})
			}
			i += n

		case '!':
			if i+1 < len(s) && s[i+1] == '[' {
				if n, next, ok := parseLinkOrImage(s, i+1, true, refs); ok {
					l.appendNode(n)
					i = next
					continue
				}
			}
			l.appendNode(&Node{Kind: Text, Literal: "!"})
			i++

		case '[':
			if n, next, ok := parseLinkOrImage(s, i, false, refs); ok {
				l.appendNode(n)
				i = next
				continue
			}
			l.appendNode(&Node{Kind: Text, Literal: "["})
			i++

		case '<':
			if n, next, ok := parseAngle(s, i); ok {
				l.appendNode(n)
				i = next
				continue
			}
			l.appendNode(&Node{Kind: Text, Literal: "<"})
			i++

		case '\n':
			if l.trimTrailingSpaces() >= 2 {
				l.appendNode(&Node{Kind: HardBreak})
			} else {
				l.appendNode(&Node{Kind: SoftBreak})
			}
			i++

		default:
			j := i + 1
			for j < len(s) && !isInlineSpecial(s[j]) {
				j++
			}
			l.appendNode(&Node{Kind: Text, Literal: decodeEntities(s[i:j])})
			i = j
		}
	}

	processEmphasis(l)
	return l.nodes()
}

func isInlineSpecial(c byte) bool {
	switch c {
	case '\\', '`', '*', '_', '~', '!', '[', '<', '\n':
		return true
	}
	return false
}

func runLength(s string, start int, c byte) int {
	n := 0
	for start+n < len(s) && s[start+n] == c {
		n++
	}
	return n
}

func scanCodeSpan(s string, start int) (n int, content string, next int, ok bool) {
	n = runLength(s, start, '`')
	j := start + n
	for j < len(s) {
		if s[j] == '`' {
			k := runLength(s, j, '`')
			if k == n {
				raw := s[start+n : j]
				content = strings.ReplaceAll(raw, "\n", " ")
				if len(content) >= 2 && content[0] == ' ' && content[len(content)-1] == ' ' &&
					strings.TrimSpace(content) != "" {
					content = content[1 : len(content)-1]
				}
				return n, content, j + n, true
			}
			j += k
			continue
		}
		j++
	}
	return n, "", start + n, false
}

func flanking(prev, next rune, c byte) (canOpen, canClose bool) {
	prevSpace := prev == 0 || unicode.IsSpace(prev)
	nextSpace := next == 0 || unicode.IsSpace(next)
	prevPunct := prev != 0 && isPunctRune(prev)
	nextPunct := next != 0 && isPunctRune(next)

	left := !nextSpace && (!nextPunct || prevSpace || prevPunct)
	right := !prevSpace && (!prevPunct || nextSpace || nextPunct)

	if c == '_' {
		return left && (!right || prevPunct), right && (!left || nextPunct)
	}
	return left, right
}

func isPunctRune(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}

func processEmphasis(l *inlineList) {
	var stack []*inlineItem

	for item := l.head; item != nil; {
		if item.delim == nil || item.delim.count == 0 {
			item = item.next
			continue
		}
		d := item.delim
		if d.canClose {
			matched := -1
			for k := len(stack) - 1; k >= 0; k-- {
				op := stack[k]
				od := op.delim
				if od.count == 0 {
					continue
				}
				if od.char != d.char {
					continue
				}
				if d.char == '~' && (od.count < 2 || d.count < 2) {
					continue
				}
				if (od.canClose || d.canOpen) &&
					(od.count+d.count)%3 == 0 &&
					(od.count%3 != 0 || d.count%3 != 0) {
					continue
				}
				matched = k
				break
			}

			if matched >= 0 {
				opener := stack[matched]
				stack = stack[:matched]
				od := opener.delim

				use := 1
				if od.count >= 2 && d.count >= 2 {
					use = 2
				}
				kind := Emphasis
				if use == 2 {
					kind = Strong
					if d.char == '~' {
						kind = Strikethrough
					}
				}
				od.count -= use
				d.count -= use

				wrapper := &Node{Kind: kind}
				for x := opener.next; x != nil && x != item; {
					next := x.next
					wrapper.Children = append(wrapper.Children, itemNode(x))
					x = next
				}
				wrapper.Children = mergeText(wrapper.Children)

				wrapItem := &inlineItem{node: wrapper, prev: opener, next: item}
				opener.next = wrapItem
				item.prev = wrapItem

				if od.count > 0 {
					stack = append(stack, opener)
				}
				if d.count == 0 {
					item = item.next
				}
				continue
			}
		}

		if d.canOpen {
			stack = append(stack, item)
		}
		item = item.next
	}
}

func mergeText(nodes []*Node) []*Node {
	out := nodes[:0]
	for _, n := range nodes {
		if n.Kind == Text && n.Literal == "" {
			continue
		}
		if n.Kind == Text && len(out) > 0 && out[len(out)-1].Kind == Text {
			out[len(out)-1].Literal += n.Literal
			continue
		}
		out = append(out, n)
	}
	return out
}

// --- links, images, autolinks --------------------------------------------

func parseLinkOrImage(s string, start int, image bool, refs map[string]linkRef) (*Node, int, bool) {
	closeIdx := findClosingBracket(s, start)
	if closeIdx < 0 {
		return nil, 0, false
	}
	label := s[start+1 : closeIdx]
	pos := closeIdx + 1

	if pos < len(s) && s[pos] == '(' {
		if dest, title, next, ok := scanInlineDest(s, pos); ok {
			children := parseInline(label, refs)
			if !image && containsLink(children) {
				return nil, 0, false
			}
			kind := Link
			if image {
				kind = Image
			}
			return &Node{Kind: kind, Dest: decodeEntities(dest), Title: decodeEntities(title), Children: children}, next, true
		}
	}

	rawStart := start
	if image {
		rawStart = start - 1
	}

	if pos < len(s) && s[pos] == '[' {
		refRest := s[pos+1:]
		if end := strings.IndexByte(refRest, ']'); end >= 0 {
			refLabel := refRest[:end]
			if refLabel == "" {
				refLabel = label
			}
			norm := normalizeRefLabel(refLabel)
			if _, ok := refs[norm]; ok {
				children := parseInline(label, refs)
				if !image && containsLink(children) {
					return nil, 0, false
				}
				next := pos + 2 + end
				return &Node{
					Kind:     refLink,
					refLabel: norm,
					refRaw:   s[rawStart:next],
					refImage: image,
					Children: children,
				}, next, true
			}
			// A full reference whose label is unknown is not a link. Leave it
			// for the bracket scanner so a following reference can still form.
			return nil, 0, false
		}
	}

	norm := normalizeRefLabel(label)
	if _, ok := refs[norm]; !ok {
		return nil, 0, false
	}
	children := parseInline(label, refs)
	if !image && containsLink(children) {
		return nil, 0, false
	}
	return &Node{
		Kind:     refLink,
		refLabel: norm,
		refRaw:   s[rawStart:pos],
		refImage: image,
		Children: children,
	}, pos, true
}

func findClosingBracket(s string, start int) int {
	depth := 0
	for i := start + 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '`':
			n := runLength(s, i, '`')
			j := i + n
			found := -1
			for j < len(s) {
				if s[j] == '`' {
					k := runLength(s, j, '`')
					if k == n {
						found = j
						break
					}
					j += k
					continue
				}
				j++
			}
			if found >= 0 {
				i = found + n - 1
			} else {
				i += n - 1
			}
		case '<':
			if end, ok := isInlineHTML(s, i); ok {
				i = end - 1
				continue
			}
			if end := strings.IndexByte(s[i+1:], '>'); end >= 0 {
				inner := s[i+1 : i+1+end]
				if isAutolinkURL(inner) || isEmailAutolink(inner) {
					i = i + end
					continue
				}
			}
		case '[':
			depth++
		case ']':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

func scanInlineDest(s string, pos int) (dest, title string, next int, ok bool) {
	i := pos + 1
	i = skipInlineSpace(s, i)
	if i < len(s) && s[i] == '<' {
		j := i + 1
		for j < len(s) {
			if s[j] == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			if s[j] == '\n' {
				return "", "", 0, false
			}
			if s[j] == '>' {
				break
			}
			j++
		}
		if j >= len(s) || s[j] != '>' {
			return "", "", 0, false
		}
		dest = s[i+1 : j]
		i = j + 1
	} else {
		start := i
		depth := 0
		for i < len(s) {
			c := s[i]
			if c == '\\' && i+1 < len(s) {
				i += 2
				continue
			}
			if c == '(' {
				depth++
				i++
				continue
			}
			if c == ')' {
				if depth == 0 {
					break
				}
				depth--
				i++
				continue
			}
			if c == ' ' || c == '\t' || c == '\n' {
				break
			}
			i++
		}
		dest = s[start:i]
	}

	titleStart := skipInlineSpace(s, i)
	if titleStart < len(s) {
		op := s[titleStart]
		var cl byte
		switch op {
		case '"', '\'':
			cl = op
		case '(':
			cl = ')'
		}
		if cl != 0 {
			j := titleStart + 1
			closed := false
			for j < len(s) {
				if s[j] == '\\' && j+1 < len(s) {
					j += 2
					continue
				}
				if s[j] == cl {
					title = s[titleStart+1 : j]
					closed = true
					j++
					break
				}
				j++
			}
			if closed {
				i = j
			}
		}
	}

	i = skipInlineSpace(s, i)
	if i >= len(s) || s[i] != ')' {
		return "", "", 0, false
	}
	return unescapeMarkdown(dest), unescapeMarkdown(title), i + 1, true
}

func skipInlineSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
		i++
	}
	return i
}

func parseAngle(s string, start int) (*Node, int, bool) {
	end := strings.IndexByte(s[start+1:], '>')
	if end < 0 {
		return nil, 0, false
	}
	end += start + 1
	inner := s[start+1 : end]
	if inner == "" {
		return nil, 0, false
	}

	if isAutolinkURL(inner) {
		return &Node{
			Kind:     Link,
			Dest:     inner,
			Children: []*Node{{Kind: Text, Literal: inner}},
		}, end + 1, true
	}
	if isEmailAutolink(inner) {
		return &Node{
			Kind:     Link,
			Dest:     "mailto:" + inner,
			Children: []*Node{{Kind: Text, Literal: inner}},
		}, end + 1, true
	}
	if n, ok := isInlineHTML(s, start); ok {
		return &Node{Kind: RawHTML, Literal: s[start:n]}, n, true
	}
	return nil, 0, false
}

func isAutolinkURL(s string) bool {
	colon := strings.IndexByte(s, ':')
	if colon < 2 || colon > 32 {
		return false
	}
	for i := 0; i < colon; i++ {
		c := s[i]
		if !isAlpha(c) && !isDigit(c) && c != '+' && c != '-' && c != '.' {
			return false
		}
		if i == 0 && !isAlpha(c) {
			return false
		}
	}
	for i := colon + 1; i < len(s); i++ {
		if isSpaceByte(s[i]) || s[i] == '<' || s[i] == '>' {
			return false
		}
	}
	return true
}

func isEmailAutolink(s string) bool {
	at := strings.IndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return false
	}
	local := s[:at]
	for i := 0; i < len(local); i++ {
		c := local[i]
		if isAlpha(c) || isDigit(c) || strings.IndexByte(".!#$%&'*+/=?^_`{|}~-", c) >= 0 {
			continue
		}
		return false
	}
	domain := s[at+1:]
	if !strings.Contains(domain, ".") {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if label == "" || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !isAlpha(c) && !isDigit(c) && c != '-' {
				return false
			}
		}
	}
	return true
}

// --- helpers --------------------------------------------------------------

func containsLink(nodes []*Node) bool {
	for _, n := range nodes {
		if n.Kind == Link || n.Kind == refLink {
			return true
		}
		if containsLink(n.Children) {
			return true
		}
	}
	return false
}

func normalizeRefLabel(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "ß", "ss")
	return strings.Join(strings.Fields(s), " ")
}

func isASCIIPunct(c byte) bool {
	switch {
	case c >= '!' && c <= '/':
		return true
	case c >= ':' && c <= '@':
		return true
	case c >= '[' && c <= '`':
		return true
	case c >= '{' && c <= '~':
		return true
	}
	return false
}

func unescapeMarkdown(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]) {
			b.WriteByte(s[i+1])
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

package markdown

import "strings"

type linkRef struct {
	dest  string
	title string
}

type parser struct {
	lines []string
	refs  map[string]linkRef
}

// Parse parses Markdown source into an AST.
func Parse(src string) *Node {
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")

	p := &parser{
		lines: strings.Split(src, "\n"),
		refs:  make(map[string]linkRef),
	}
	doc := &Node{Kind: Document}
	doc.Children = p.parseBlocks(p.lines)
	resolveRefs(doc, p.refs)
	assignHeadingIDs(doc)
	return doc
}

// Render parses Markdown source and renders it to HTML.
func Render(src string) string {
	return Parse(src).HTML()
}

func resolveRefs(n *Node, refs map[string]linkRef) {
	for i := 0; i < len(n.Children); i++ {
		c := n.Children[i]
		if c.Kind == refLink {
			ref, ok := refs[c.refLabel]
			if !ok {
				n.Children[i] = &Node{Kind: Text, Literal: c.refRaw}
				continue
			}
			kind := Link
			if c.refImage {
				kind = Image
			}
			nc := &Node{Kind: kind, Dest: ref.dest, Title: ref.title, Children: c.Children}
			n.Children[i] = nc
			c = nc
		}
		resolveRefs(c, refs)
	}
}

func (p *parser) parseBlocks(lines []string) []*Node {
	var nodes []*Node
	i := 0
	for i < len(lines) {
		line := lines[i]
		if isBlank(line) {
			i++
			continue
		}

		if label, ref, ok := scanRefDef(line); ok {
			if _, exists := p.refs[label]; !exists {
				p.refs[label] = ref
			}
			i++
			continue
		}
		if n, next, ok := p.parseFence(lines, i); ok {
			nodes = append(nodes, n)
			i = next
			continue
		}
		if n, ok := scanATX(line); ok {
			nodes = append(nodes, n)
			i++
			continue
		}
		if isThematicBreak(line) {
			nodes = append(nodes, &Node{Kind: ThematicBreak})
			i++
			continue
		}
		if _, ok := scanQuotePrefix(line); ok {
			n, next := p.parseBlockQuote(lines, i)
			nodes = append(nodes, n)
			i = next
			continue
		}
		if scanListMarker(line) != nil {
			n, next := p.parseList(lines, i)
			nodes = append(nodes, n)
			i = next
			continue
		}
		if n, next, ok := p.parseTable(lines, i); ok {
			nodes = append(nodes, n)
			i = next
			continue
		}
		if isHTMLBlockStart(line) {
			n, next := parseHTMLBlock(lines, i)
			nodes = append(nodes, n)
			i = next
			continue
		}
		if indentColumns(line) >= 4 {
			n, next := parseIndentedCode(lines, i)
			nodes = append(nodes, n)
			i = next
			continue
		}

		n, next := p.parseParagraph(lines, i)
		nodes = append(nodes, n)
		i = next
	}
	return nodes
}

func (p *parser) parseParagraph(lines []string, start int) (*Node, int) {
	var parts []string
	i := start
	for i < len(lines) {
		line := lines[i]
		if isBlank(line) {
			break
		}
		if i > start {
			if level, ok := setextLevel(line); ok && len(parts) > 0 {
				text := strings.Join(parts, "\n")
				return &Node{Kind: Heading, Level: level, Children: parseInline(text)}, i + 1
			}
			if blockStart(lines, i) {
				break
			}
		}
		parts = append(parts, line)
		i++
	}
	return &Node{Kind: Paragraph, Children: parseInline(strings.Join(parts, "\n"))}, i
}

func (p *parser) parseFence(lines []string, start int) (*Node, int, bool) {
	indent, ch, n, info, ok := scanFence(lines[start])
	if !ok {
		return nil, start, false
	}
	i := start + 1
	var code []string
	for i < len(lines) {
		if isClosingFence(lines[i], ch, n) {
			i++
			break
		}
		code = append(code, stripIndent(lines[i], indent))
		i++
	}
	return &Node{Kind: CodeBlock, Literal: strings.Join(code, "\n"), Info: info}, i, true
}

func (p *parser) parseBlockQuote(lines []string, start int) (*Node, int) {
	var inner []string
	i := start
	for i < len(lines) {
		if content, ok := scanQuotePrefix(lines[i]); ok {
			inner = append(inner, content)
			i++
			continue
		}
		if isBlank(lines[i]) {
			k := i
			for k < len(lines) && isBlank(lines[k]) {
				k++
			}
			if k < len(lines) {
				if _, ok := scanQuotePrefix(lines[k]); ok {
					for ; i < k; i++ {
						inner = append(inner, "")
					}
					continue
				}
			}
		}
		break
	}
	return &Node{Kind: BlockQuote, Children: p.parseBlocks(inner)}, i
}

func (p *parser) parseList(lines []string, start int) (*Node, int) {
	first := scanListMarker(lines[start])
	list := &Node{Kind: List, Ordered: first.ordered, Start: first.start}
	loose := false
	i := start

	for i < len(lines) {
		m := scanListMarker(lines[i])
		if m == nil || m.ordered != first.ordered {
			break
		}

		itemLines := []string{m.rest}
		j := i + 1
		trailingBlank := false
		for j < len(lines) {
			line := lines[j]
			if isBlank(line) {
				itemLines = append(itemLines, "")
				trailingBlank = true
				j++
				continue
			}
			if nm := scanListMarker(line); nm != nil {
				if nm.leading < m.indent {
					break
				}
				itemLines = append(itemLines, stripIndent(line, m.indent))
				trailingBlank = false
				j++
				continue
			}
			if indentColumns(line) >= m.indent {
				itemLines = append(itemLines, stripIndent(line, m.indent))
				trailingBlank = false
				j++
				continue
			}
			if !trailingBlank && !blockStart(lines, j) {
				itemLines = append(itemLines, line)
				j++
				continue
			}
			break
		}

		// Drop trailing blank lines but remember that the item was separated
		// from the next one by a blank line.
		for len(itemLines) > 0 && isBlank(itemLines[len(itemLines)-1]) {
			itemLines = itemLines[:len(itemLines)-1]
		}
		for _, il := range itemLines {
			if isBlank(il) {
				loose = true
				break
			}
		}

		item := &Node{Kind: ListItem}
		if len(itemLines) > 0 {
			if state, rest, ok := scanTask(itemLines[0]); ok {
				item.HasTask = true
				item.Checked = state
				itemLines[0] = rest
			}
		}
		item.Children = p.parseBlocks(itemLines)
		if item.HasTask {
			insertCheckbox(item)
		}
		list.Children = append(list.Children, item)

		i = j
		if i >= len(lines) {
			break
		}
		if trailingBlank {
			if nm := scanListMarker(lines[i]); nm != nil && nm.ordered == first.ordered {
				loose = true
			}
		}
	}
	list.Tight = !loose
	return list, i
}

func insertCheckbox(item *Node) {
	cb := &Node{Kind: TaskCheckbox, Checked: item.Checked}
	for _, c := range item.Children {
		if c.Kind == Paragraph {
			c.Children = append([]*Node{cb}, c.Children...)
			return
		}
	}
	item.Children = append([]*Node{{Kind: Paragraph, Children: []*Node{cb}}}, item.Children...)
}

func (p *parser) parseTable(lines []string, start int) (*Node, int, bool) {
	if !isTableStart(lines, start) {
		return nil, start, false
	}
	aligns, _ := parseTableDelimiter(lines[start+1])
	headerCells := splitTableRow(lines[start])
	if len(headerCells) != len(aligns) {
		return nil, start, false
	}

	table := &Node{Kind: Table, Aligns: aligns}
	header := &Node{Kind: TableRow, Header: true}
	for _, c := range headerCells {
		header.Children = append(header.Children, &Node{Kind: TableCell, Children: parseInline(c)})
	}
	table.Children = append(table.Children, header)

	i := start + 2
	for i < len(lines) {
		line := lines[i]
		if isBlank(line) || !strings.Contains(line, "|") {
			break
		}
		if nm := scanListMarker(line); nm != nil {
			break
		}
		if _, ok := scanATX(line); ok {
			break
		}
		if _, ok := scanQuotePrefix(line); ok {
			break
		}
		cells := splitTableRow(line)
		row := &Node{Kind: TableRow}
		for c := 0; c < len(aligns); c++ {
			content := ""
			if c < len(cells) {
				content = cells[c]
			}
			row.Children = append(row.Children, &Node{Kind: TableCell, Children: parseInline(content)})
		}
		table.Children = append(table.Children, row)
		i++
	}
	return table, i, true
}

func parseIndentedCode(lines []string, start int) (*Node, int) {
	var code []string
	i := start
	for i < len(lines) {
		line := lines[i]
		if isBlank(line) {
			code = append(code, "")
			i++
			continue
		}
		if indentColumns(line) < 4 {
			break
		}
		code = append(code, stripIndent(line, 4))
		i++
	}
	for len(code) > 0 && code[len(code)-1] == "" {
		code = code[:len(code)-1]
	}
	return &Node{Kind: CodeBlock, Literal: strings.Join(code, "\n")}, i
}

func parseHTMLBlock(lines []string, start int) (*Node, int) {
	first := strings.TrimSpace(lines[start])
	lower := strings.ToLower(first)
	i := start
	var raw []string

	switch {
	case strings.HasPrefix(lower, "<!--"):
		for i < len(lines) {
			raw = append(raw, lines[i])
			done := strings.Contains(lines[i], "-->")
			i++
			if done {
				break
			}
		}
	case strings.HasPrefix(lower, "<script"), strings.HasPrefix(lower, "<style"), strings.HasPrefix(lower, "<pre"):
		tag := "script"
		if strings.HasPrefix(lower, "<style") {
			tag = "style"
		} else if strings.HasPrefix(lower, "<pre") {
			tag = "pre"
		}
		closing := "</" + tag
		for i < len(lines) {
			raw = append(raw, lines[i])
			done := strings.Contains(strings.ToLower(lines[i]), closing)
			i++
			if done {
				break
			}
		}
	default:
		for i < len(lines) && !isBlank(lines[i]) {
			raw = append(raw, lines[i])
			i++
		}
	}
	return &Node{Kind: HTMLBlock, Literal: strings.Join(raw, "\n")}, i
}

func blockStart(lines []string, i int) bool {
	line := lines[i]
	if isBlank(line) {
		return true
	}
	if _, ok := scanATX(line); ok {
		return true
	}
	if _, _, _, _, ok := scanFence(line); ok {
		return true
	}
	if isThematicBreak(line) {
		return true
	}
	if _, ok := scanQuotePrefix(line); ok {
		return true
	}
	if scanListMarker(line) != nil {
		return true
	}
	if isHTMLBlockStart(line) {
		return true
	}
	if i+1 < len(lines) && isTableStart(lines, i) {
		return true
	}
	return false
}

// --- block scanners -------------------------------------------------------

type listMarker struct {
	leading   int
	indent    int
	markerLen int
	spaces    int
	ordered   bool
	start     int
	rest      string
}

func scanListMarker(line string) *listMarker {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) {
		return nil
	}
	leading := i
	ordered := false
	start := 1
	markerLen := 0

	c := line[i]
	switch {
	case c == '-' || c == '+' || c == '*':
		markerLen = 1
		i++
	case c >= '0' && c <= '9':
		j := i
		for j < len(line) && j-i < 9 && line[j] >= '0' && line[j] <= '9' {
			j++
		}
		if j >= len(line) || (line[j] != '.' && line[j] != ')') {
			return nil
		}
		ordered = true
		start = atoiSmall(line[i:j])
		markerLen = j - i + 1
		i = j + 1
	default:
		return nil
	}

	if i < len(line) && line[i] != ' ' && line[i] != '\t' {
		return nil
	}
	spaces := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') && spaces < 4 {
		i++
		spaces++
	}

	indent := leading + markerLen + spaces
	if spaces == 0 {
		indent = leading + markerLen + 1
	}
	return &listMarker{
		leading:   leading,
		indent:    indent,
		markerLen: markerLen,
		spaces:    spaces,
		ordered:   ordered,
		start:     start,
		rest:      line[i:],
	}
}

func scanATX(line string) (*Node, bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '#' {
		return nil, false
	}
	level := 0
	for i+level < len(line) && line[i+level] == '#' {
		level++
	}
	if level > 6 {
		return nil, false
	}
	pos := i + level
	if pos < len(line) && line[pos] != ' ' && line[pos] != '\t' {
		return nil, false
	}
	content := strings.TrimSpace(line[pos:])
	content = trimClosingHashes(content)
	return &Node{Kind: Heading, Level: level, Children: parseInline(content)}, true
}

func trimClosingHashes(s string) string {
	if !strings.HasSuffix(s, "#") {
		return s
	}
	i := len(s)
	for i > 0 && s[i-1] == '#' {
		i--
	}
	if i == 0 {
		return ""
	}
	if s[i-1] == ' ' || s[i-1] == '\t' {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func scanFence(line string) (indent int, ch byte, n int, info string, ok bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) {
		return 0, 0, 0, "", false
	}
	c := line[i]
	if c != '`' && c != '~' {
		return 0, 0, 0, "", false
	}
	j := i
	for j < len(line) && line[j] == c {
		j++
	}
	if j-i < 3 {
		return 0, 0, 0, "", false
	}
	info = strings.TrimSpace(line[j:])
	if c == '`' && strings.ContainsRune(info, '`') {
		return 0, 0, 0, "", false
	}
	return i, c, j - i, info, true
}

func isClosingFence(line string, ch byte, min int) bool {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != ch {
		return false
	}
	j := i
	for j < len(line) && line[j] == ch {
		j++
	}
	if j-i < min {
		return false
	}
	return strings.TrimSpace(line[j:]) == ""
}

func setextLevel(line string) (int, bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) {
		return 0, false
	}
	c := line[i]
	if c != '=' && c != '-' {
		return 0, false
	}
	j := i
	for j < len(line) && line[j] == c {
		j++
	}
	if j == i {
		return 0, false
	}
	if strings.TrimSpace(line[j:]) != "" {
		return 0, false
	}
	if c == '=' {
		return 1, true
	}
	return 2, true
}

func isThematicBreak(line string) bool {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) {
		return false
	}
	c := line[i]
	if c != '*' && c != '-' && c != '_' {
		return false
	}
	count := 0
	for ; i < len(line); i++ {
		switch line[i] {
		case c:
			count++
		case ' ', '\t':
		default:
			return false
		}
	}
	return count >= 3
}

func scanQuotePrefix(line string) (string, bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '>' {
		return "", false
	}
	i++
	if i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return line[i:], true
}

func scanTask(line string) (checked bool, rest string, ok bool) {
	if len(line) < 3 || line[0] != '[' || line[2] != ']' {
		return false, "", false
	}
	switch line[1] {
	case ' ':
		checked = false
	case 'x', 'X':
		checked = true
	default:
		return false, "", false
	}
	rest = line[3:]
	if rest == "" {
		return false, "", false
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return false, "", false
	}
	return checked, strings.TrimLeft(rest, " \t"), true
}

func isTableStart(lines []string, i int) bool {
	if i+1 >= len(lines) {
		return false
	}
	if !strings.Contains(lines[i], "|") || !strings.Contains(lines[i+1], "|") {
		return false
	}
	_, ok := parseTableDelimiter(lines[i+1])
	return ok
}

func parseTableDelimiter(line string) ([]string, bool) {
	if !strings.Contains(line, "|") {
		return nil, false
	}
	cells := splitTableRow(line)
	if len(cells) == 0 {
		return nil, false
	}
	aligns := make([]string, 0, len(cells))
	for _, cell := range cells {
		cell = strings.TrimSpace(cell)
		if cell == "" {
			return nil, false
		}
		left := strings.HasPrefix(cell, ":")
		right := strings.HasSuffix(cell, ":")
		body := cell
		if left {
			body = body[1:]
		}
		if right && len(body) > 0 {
			body = body[:len(body)-1]
		}
		if body == "" {
			return nil, false
		}
		for k := 0; k < len(body); k++ {
			if body[k] != '-' {
				return nil, false
			}
		}
		switch {
		case left && right:
			aligns = append(aligns, "center")
		case left:
			aligns = append(aligns, "left")
		case right:
			aligns = append(aligns, "right")
		default:
			aligns = append(aligns, "")
		}
	}
	return aligns, len(aligns) > 0
}

func splitTableRow(line string) []string {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "|") {
		line = line[1:]
	}
	if strings.HasSuffix(line, "|") && !strings.HasSuffix(line, "\\|") {
		line = line[:len(line)-1]
	}

	var cells []string
	var cur strings.Builder
	i := 0
	for i < len(line) {
		c := line[i]
		if c == '\\' && i+1 < len(line) {
			if line[i+1] == '|' {
				cur.WriteByte('|')
			} else {
				cur.WriteByte(c)
				cur.WriteByte(line[i+1])
			}
			i += 2
			continue
		}
		if c == '`' {
			n := runLength(line, i, '`')
			cur.WriteString(line[i : i+n])
			j := i + n
			for j < len(line) {
				if line[j] == '`' {
					k := runLength(line, j, '`')
					if k == n {
						cur.WriteString(line[j : j+n])
						j += n
						break
					}
					cur.WriteString(line[j : j+k])
					j += k
					continue
				}
				cur.WriteByte(line[j])
				j++
			}
			i = j
			continue
		}
		if c == '|' {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			i++
			continue
		}
		cur.WriteByte(c)
		i++
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

func scanRefDef(line string) (string, linkRef, bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '[' {
		return "", linkRef{}, false
	}
	rest := line[i+1:]
	end := strings.IndexByte(rest, ']')
	if end <= 0 {
		return "", linkRef{}, false
	}
	label := rest[:end]
	pos := i + 1 + end + 1
	if pos >= len(line) || line[pos] != ':' {
		return "", linkRef{}, false
	}
	pos++
	for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
	}
	if pos >= len(line) {
		return "", linkRef{}, false
	}

	var dest string
	if line[pos] == '<' {
		closing := strings.IndexByte(line[pos+1:], '>')
		if closing < 0 {
			return "", linkRef{}, false
		}
		dest = line[pos+1 : pos+1+closing]
		pos = pos + 2 + closing
	} else {
		start := pos
		for pos < len(line) && !isSpaceByte(line[pos]) {
			pos++
		}
		dest = line[start:pos]
	}

	title := ""
	for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
	}
	if pos < len(line) {
		op := line[pos]
		cl := byte('"')
		if op == '\'' {
			cl = '\''
		} else if op == '(' {
			cl = ')'
		} else if op != '"' {
			return "", linkRef{}, false
		}
		closing := strings.IndexByte(line[pos+1:], cl)
		if closing < 0 {
			return "", linkRef{}, false
		}
		title = line[pos+1 : pos+1+closing]
		pos = pos + 2 + closing
	}
	for pos < len(line) {
		if !isSpaceByte(line[pos]) {
			return "", linkRef{}, false
		}
		pos++
	}
	if dest == "" {
		return "", linkRef{}, false
	}
	return normalizeRefLabel(label), linkRef{
		dest:  unescapeMarkdown(dest),
		title: unescapeMarkdown(title),
	}, true
}

// --- HTML block detection -------------------------------------------------

var htmlBlockTags = map[string]bool{
	"address": true, "article": true, "aside": true, "base": true,
	"basefont": true, "blockquote": true, "body": true, "caption": true,
	"center": true, "col": true, "colgroup": true, "dd": true, "details": true,
	"dialog": true, "dir": true, "div": true, "dl": true, "dt": true,
	"fieldset": true, "figcaption": true, "figure": true, "footer": true,
	"form": true, "frame": true, "frameset": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "head": true,
	"header": true, "hr": true, "html": true, "iframe": true, "legend": true,
	"li": true, "link": true, "main": true, "menu": true, "menuitem": true,
	"nav": true, "noframes": true, "ol": true, "optgroup": true,
	"option": true, "p": true, "param": true, "search": true, "section": true,
	"summary": true, "table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "title": true, "tr": true, "track": true,
	"ul": true,
}

func isHTMLBlockStart(line string) bool {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '<' {
		return false
	}
	lower := strings.ToLower(line[i:])
	switch {
	case strings.HasPrefix(lower, "<!--"),
		strings.HasPrefix(lower, "<?"),
		strings.HasPrefix(lower, "<![cdata["),
		strings.HasPrefix(lower, "<!doctype"):
		return true
	}
	if strings.HasPrefix(lower, "<!") {
		return true
	}

	j := i + 1
	if j < len(line) && line[j] == '/' {
		j++
	}
	k := j
	for k < len(line) && isAlpha(line[k]) {
		k++
	}
	if k == j {
		return false
	}
	if !htmlBlockTags[strings.ToLower(line[j:k])] {
		return false
	}
	if k == len(line) {
		return true
	}
	switch line[k] {
	case ' ', '\t', '>':
		return true
	case '/':
		return k+1 < len(line) && line[k+1] == '>'
	}
	return false
}

// --- small helpers --------------------------------------------------------

func isBlank(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func indentColumns(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

func stripIndent(s string, n int) string {
	i := 0
	col := 0
	for i < len(s) && col < n {
		switch s[i] {
		case ' ':
			col++
			i++
		case '\t':
			col += 4
			i++
		default:
			return s[i:]
		}
	}
	return s[i:]
}

func atoiSmall(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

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

func expandLeadingTabs(src string) string {
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		var b strings.Builder
		col := 0
		j := 0
		for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
			if line[j] == '\t' {
				n := 4 - col%4
				b.WriteString(strings.Repeat(" ", n))
				col += n
			} else {
				b.WriteByte(' ')
				col++
			}
			j++
		}
		if j > 0 {
			b.WriteString(line[j:])
			lines[i] = b.String()
		}
	}
	return strings.Join(lines, "\n")
}

// Parse parses Markdown source into an AST.
func Parse(src string) *Node {
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = expandLeadingTabs(src)

	p := &parser{
		lines: strings.Split(src, "\n"),
		refs:  make(map[string]linkRef),
	}
	p.preScanRefs()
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

func (p *parser) preScanRefs() {
	inFence := false
	var fenceCh byte
	var fenceN int
	prevParagraph := false
	for i := 0; i < len(p.lines); {
		line := p.lines[i]
		if inFence {
			if isClosingFence(line, fenceCh, fenceN) {
				inFence = false
			}
			i++
			continue
		}
		if _, ch, n, _, ok := scanFence(line); ok {
			inFence, fenceCh, fenceN = true, ch, n
			prevParagraph = false
			i++
			continue
		}
		if indentColumns(line) >= 4 {
			i++
			continue
		}
		if label, ref, next, ok := p.parseRefDef(p.lines, i); ok {
			if prevParagraph {
				i++
				continue
			}
			if _, exists := p.refs[label]; !exists {
				p.refs[label] = ref
			}
			i = next
			prevParagraph = false
			continue
		}
		if content, ok := scanQuotePrefix(line); ok {
			if label, ref, _, ok := p.parseRefDef([]string{content}, 0); ok {
				if _, exists := p.refs[label]; !exists {
					p.refs[label] = ref
				}
			}
		}
		prevParagraph = startsParagraph(line)
		i++
	}
}

func startsParagraph(line string) bool {
	if isBlank(line) || indentColumns(line) >= 4 {
		return false
	}
	if _, ok := scanATX(line, nil); ok {
		return false
	}
	if _, _, _, _, ok := scanFence(line); ok {
		return false
	}
	if isThematicBreak(line) || scanListMarker(line) != nil {
		return false
	}
	if _, ok := scanQuotePrefix(line); ok {
		return false
	}
	if isHTMLBlockStart(line) {
		return false
	}
	return true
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

		if label, ref, next, ok := p.parseRefDef(lines, i); ok {
			if _, exists := p.refs[label]; !exists {
				p.refs[label] = ref
			}
			i = next
			continue
		}
		if n, next, ok := p.parseFence(lines, i); ok {
			nodes = append(nodes, n)
			i = next
			continue
		}
		if n, ok := scanATX(line, p.refs); ok {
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
				text := strings.Join(normalizeParagraphLines(parts, true), "\n")
				return &Node{Kind: Heading, Level: level, Children: parseInline(text, p.refs)}, i + 1
			}
			if blockStartParagraph(lines, i) {
				break
			}
		}
		parts = append(parts, line)
		i++
	}
	return &Node{Kind: Paragraph, Children: parseInline(strings.Join(normalizeParagraphLines(parts, false), "\n"), p.refs)}, i
}

func normalizeParagraphLines(lines []string, trimAllTrailing bool) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		line = strings.TrimLeft(line, " \t")
		if trimAllTrailing || i == len(lines)-1 {
			line = strings.TrimRight(line, " \t")
		}
		out[i] = line
	}
	return out
}

// blockStartParagraph reports whether a line can interrupt an open paragraph.
// Ordered lists only interrupt when they start at 1; type-7 HTML blocks never
// interrupt a paragraph.
func blockStartParagraph(lines []string, i int) bool {
	line := lines[i]
	if isBlank(line) {
		return true
	}
	if _, ok := scanATX(line, nil); ok {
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
	if m := scanListMarker(line); m != nil && m.rest != "" {
		if !m.ordered || m.start == 1 {
			return true
		}
	}
	if k := htmlBlockKind(line); k > 0 && k != 7 {
		return true
	}
	if i+1 < len(lines) && isTableStart(lines, i) {
		return true
	}
	return false
}

func (p *parser) parseFence(lines []string, start int) (*Node, int, bool) {
	indent, ch, n, info, ok := scanFence(lines[start])
	if !ok {
		return nil, start, false
	}
	i := start + 1
	var code []string
	closed := false
	for i < len(lines) {
		if isClosingFence(lines[i], ch, n) {
			closed = true
			i++
			break
		}
		// Split leaves a virtual empty line after a trailing newline. It is
		// not code content unless another line follows.
		if i == len(lines)-1 && lines[i] == "" {
			i++
			break
		}
		code = append(code, stripIndent(lines[i], indent))
		i++
	}
	literal := ""
	if len(code) > 0 {
		literal = strings.Join(code, "\n") + "\n"
	}
	_ = closed
	return &Node{Kind: CodeBlock, Literal: literal, Info: info}, i, true
}

func canLazyContinue(last string) bool {
	if isBlank(last) || indentColumns(last) >= 4 {
		return false
	}
	if _, _, _, _, ok := scanFence(last); ok {
		return false
	}
	return true
}

func (p *parser) parseBlockQuote(lines []string, start int) (*Node, int) {
	var inner []string
	lazySetext := ""
	i := start
	for i < len(lines) {
		if content, ok := scanQuotePrefix(lines[i]); ok {
			inner = append(inner, content)
			i++
			continue
		}
		if isBlank(lines[i]) {
			break
		}
		// Lazy continuation: a paragraph inside a block quote may continue
		// without a repeated '>' marker, provided the line does not start a
		// new block.
		if len(inner) > 0 && canLazyContinue(inner[len(inner)-1]) && !blockStartParagraph(lines, i) {
			if _, ok := setextLevel(lines[i]); ok {
				lazySetext = strings.TrimSpace(lines[i])
			}
			inner = append(inner, lines[i])
			i++
			continue
		}
		break
	}
	children := p.parseBlocks(inner)
	if lazySetext != "" && len(children) > 0 {
		if h := children[len(children)-1]; h.Kind == Heading {
			h.Kind = Paragraph
			h.Level = 0
			h.ID = ""
			h.Children = append(h.Children, &Node{Kind: SoftBreak}, &Node{Kind: Text, Literal: lazySetext})
		}
	}
	return &Node{Kind: BlockQuote, Children: children}, i
}

func (p *parser) parseList(lines []string, start int) (*Node, int) {
	first := scanListMarker(lines[start])
	list := &Node{Kind: List, Ordered: first.ordered, Start: first.start}
	loose := false
	i := start

	for i < len(lines) {
		if i > start && isThematicBreak(lines[i]) {
			break
		}
		m := scanListMarker(lines[i])
		if m == nil || m.ordered != first.ordered || m.bullet != first.bullet || m.delim != first.delim {
			break
		}

		itemLines := []string{m.rest}
		j := i + 1
		trailingBlank := false
		for j < len(lines) {
			line := lines[j]
			if isBlank(line) {
				if m.rest == "" && len(itemLines) == 1 && itemLines[0] == "" && !trailingBlank {
					// An empty marker followed immediately by a blank line is
					// an empty item; later indented text is not its content.
					break
				}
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

		// Leading/trailing blank lines are not item content and do not make
		// the list loose by themselves.
		for len(itemLines) > 0 && isBlank(itemLines[0]) {
			itemLines = itemLines[1:]
		}
		for len(itemLines) > 0 && isBlank(itemLines[len(itemLines)-1]) {
			itemLines = itemLines[:len(itemLines)-1]
		}
		if itemItemLoose(itemLines) {
			loose = true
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
		if isBlank(lines[i]) {
			k := i
			for k < len(lines) && isBlank(lines[k]) {
				k++
			}
			if k < len(lines) {
				if nm := scanListMarker(lines[k]); nm != nil && sameListMarker(nm, first) {
					loose = true
					i = k
					continue
				}
			}
		}
		if trailingBlank {
			if nm := scanListMarker(lines[i]); nm != nil && sameListMarker(nm, first) {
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
		header.Children = append(header.Children, &Node{Kind: TableCell, Children: parseInline(c, p.refs)})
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
		if _, ok := scanATX(line, nil); ok {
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
			row.Children = append(row.Children, &Node{Kind: TableCell, Children: parseInline(content, p.refs)})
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
			code = append(code, stripIndent(line, 4))
			i++
			continue
		}
		if indentColumns(line) < 4 {
			break
		}
		code = append(code, stripIndent(line, 4))
		i++
	}
	for len(code) > 0 && strings.TrimSpace(code[len(code)-1]) == "" {
		code = code[:len(code)-1]
	}
	return &Node{Kind: CodeBlock, Literal: strings.Join(code, "\n")}, i
}

func parseHTMLBlock(lines []string, start int) (*Node, int) {
	kind := htmlBlockKind(lines[start])
	i := start
	var raw []string
	appendLine := func(line string) bool {
		raw = append(raw, line)
		i++
		return true
	}
	switch kind {
	case 1:
		tag := htmlBlockTagName(lines[start])
		closing := "</" + tag
		for i < len(lines) {
			done := strings.Contains(strings.ToLower(lines[i]), closing)
			appendLine(lines[i])
			if done {
				break
			}
		}
	case 2:
		for i < len(lines) {
			done := strings.Contains(lines[i], "-->")
			appendLine(lines[i])
			if done {
				break
			}
		}
	case 3:
		for i < len(lines) {
			done := strings.Contains(lines[i], "?>")
			appendLine(lines[i])
			if done {
				break
			}
		}
	case 4:
		for i < len(lines) {
			done := strings.Contains(lines[i], ">")
			appendLine(lines[i])
			if done {
				break
			}
		}
	case 5:
		for i < len(lines) {
			done := strings.Contains(lines[i], "]]>")
			appendLine(lines[i])
			if done {
				break
			}
		}
	default:
		for i < len(lines) && !isBlank(lines[i]) {
			appendLine(lines[i])
		}
	}
	for len(raw) > 0 && raw[len(raw)-1] == "" {
		raw = raw[:len(raw)-1]
	}
	return &Node{Kind: HTMLBlock, Literal: strings.Join(raw, "\n")}, i
}

func htmlBlockTagName(line string) string {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '<' {
		return ""
	}
	i++
	if i < len(line) && line[i] == '/' {
		i++
	}
	j := i
	for j < len(line) && (isAlpha(line[j]) || isDigit(line[j]) || line[j] == '-') {
		j++
	}
	return strings.ToLower(line[i:j])
}

func htmlBlockKind(line string) int {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '<' {
		return 0
	}
	lower := strings.ToLower(line[i:])
	switch {
	case strings.HasPrefix(lower, "<!--"):
		return 2
	case strings.HasPrefix(lower, "<?"):
		return 3
	case strings.HasPrefix(lower, "<![cdata["):
		return 5
	case len(lower) > 2 && lower[1] == '!' && isAlpha(lower[2]):
		return 4
	}
	tag := htmlBlockTagName(line)
	closing := strings.HasPrefix(lower, "</")
	if !closing {
		switch tag {
		case "script", "pre", "style", "textarea":
			return 1
		}
	}
	if htmlBlockTags[tag] {
		return 6
	}
	if end, ok := scanHTMLTag(line, i); ok && strings.TrimSpace(line[end:]) == "" {
		return 7
	}
	return 0
}

func blockStart(lines []string, i int) bool {
	line := lines[i]
	if isBlank(line) {
		return true
	}
	if _, ok := scanATX(line, nil); ok {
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
	bullet    byte
	delim     byte
	rest      string
}

func sameListMarker(a, b *listMarker) bool {
	return a != nil && b != nil && a.ordered == b.ordered && a.bullet == b.bullet && a.delim == b.delim
}

func itemItemLoose(lines []string) bool {
	nested := -1
	nestedIndent := 0
	inFence := false
	var fenceCh byte
	var fenceN int
	for i, line := range lines {
		if inFence {
			if isClosingFence(line, fenceCh, fenceN) {
				inFence = false
			}
			continue
		}
		if _, ch, n, _, ok := scanFence(line); ok {
			inFence, fenceCh, fenceN = true, ch, n
			continue
		}
		if nested < 0 {
			if m := scanListMarker(line); m != nil {
				nested = i
				nestedIndent = m.indent
			}
		}
		if !isBlank(line) {
			continue
		}
		if nested >= 0 && i > nested {
			j := i + 1
			for j < len(lines) && isBlank(lines[j]) {
				j++
			}
			if j >= len(lines) || indentColumns(lines[j]) >= nestedIndent {
				continue
			}
		}
		return true
	}
	return false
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
	bullet := byte(0)
	delim := byte(0)
	switch {
	case c == '-' || c == '+' || c == '*':
		markerLen = 1
		bullet = c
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
		delim = line[j]
		markerLen = j - i + 1
		i = j + 1
	default:
		return nil
	}

	if i < len(line) && line[i] != ' ' && line[i] != '\t' {
		return nil
	}
	col := leading + markerLen
	spaces := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		if line[i] == '\t' {
			spaces += 4 - (col+spaces)%4
		} else {
			spaces++
		}
		i++
	}
	rest := line[i:]
	if spaces > 4 {
		// Five or more columns: one belongs to the marker, the rest is
		// content indentation (often an indented code block).
		rest = strings.Repeat(" ", spaces-1) + rest
		spaces = 1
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
		bullet:    bullet,
		delim:     delim,
		rest:      rest,
	}
}

func scanATX(line string, refs map[string]linkRef) (*Node, bool) {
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
	return &Node{Kind: Heading, Level: level, Children: parseInline(content, refs)}, true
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
	col := i
	ws := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		if line[i] == '\t' {
			n := 4 - (col+ws)%4
			ws += n
		} else {
			ws++
		}
		i++
	}
	if ws > 0 {
		// One space belongs to the quote marker; the rest is content indent.
		return strings.Repeat(" ", ws-1) + line[i:], true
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

// parseRefDef parses a CommonMark link reference definition, including labels,
// destinations and titles split across lines. The caller skips the consumed
// lines. Invalid definitions are left as ordinary paragraph text.
func (p *parser) parseRefDef(lines []string, start int) (string, linkRef, int, bool) {
	li := start
	line := lines[li]
	pos := 0
	for pos < len(line) && pos < 3 && line[pos] == ' ' {
		pos++
	}
	if pos >= len(line) || line[pos] != '[' {
		return "", linkRef{}, start, false
	}
	pos++

	var label strings.Builder
	for {
		line = lines[li]
		seg := line[pos:]
		k := 0
		found := false
		for k < len(seg) {
			if seg[k] == '\\' && k+1 < len(seg) {
				k += 2
				continue
			}
			if seg[k] == '[' {
				return "", linkRef{}, start, false
			}
			if seg[k] == ']' {
				if k+1 < len(seg) && seg[k+1] == ':' {
					label.WriteString(seg[:k])
					pos = pos + k + 2
					found = true
					break
				}
			}
			k++
		}
		if found {
			break
		}
		label.WriteString(seg)
		label.WriteByte('\n')
		li++
		if li >= len(lines) || isBlank(lines[li]) {
			return "", linkRef{}, start, false
		}
		pos = 0
	}
	rawLabel := label.String()
	if strings.TrimSpace(rawLabel) == "" {
		return "", linkRef{}, start, false
	}

	line = lines[li]
	// Destination may begin on the current line or the next one.
	for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
	}
	if pos >= len(line) {
		li++
		if li >= len(lines) || isBlank(lines[li]) {
			return "", linkRef{}, start, false
		}
		line = lines[li]
		pos = 0
		for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
			pos++
		}
	}
	if pos >= len(line) {
		return "", linkRef{}, start, false
	}

	dest := ""
	if line[pos] == '<' {
		j := pos + 1
		for j < len(line) && line[j] != '>' {
			if line[j] == '\\' && j+1 < len(line) {
				j += 2
				continue
			}
			j++
		}
		if j >= len(line) || line[j] != '>' {
			return "", linkRef{}, start, false
		}
		dest = line[pos+1 : j]
		pos = j + 1
	} else {
		j := pos
		for j < len(line) && line[j] != ' ' && line[j] != '\t' {
			j++
		}
		if j == pos {
			return "", linkRef{}, start, false
		}
		dest = line[pos:j]
		pos = j
	}

	afterDestLine := li
	afterDestSpace := false
	for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
		pos++
		afterDestSpace = true
	}
	title := ""
	consumedTitle := false
	if pos < len(line) && afterDestSpace {
		startLine, startPos := li, pos
		t, endLine, endPos, ok := parseRefTitle(lines, startLine, startPos)
		if !ok {
			return "", linkRef{}, start, false
		}
		for endPos < len(lines[endLine]) && (lines[endLine][endPos] == ' ' || lines[endLine][endPos] == '\t') {
			endPos++
		}
		if strings.TrimSpace(lines[endLine][endPos:]) != "" {
			return "", linkRef{}, start, false
		}
		title = t
		li, pos = endLine, endPos
		consumedTitle = true
	} else if pos >= len(line) {
		// A title may start on the following line. Try it, but if it is not a
		// complete title with only trailing whitespace, keep the definition
		// without consuming that line.
		next := li + 1
		if next < len(lines) && !isBlank(lines[next]) {
			np := 0
			for np < len(lines[next]) && (lines[next][np] == ' ' || lines[next][np] == '\t') {
				np++
			}
			if np < len(lines[next]) && (lines[next][np] == '"' || lines[next][np] == '\'' || lines[next][np] == '(') {
				if t, endLine, endPos, ok := parseRefTitle(lines, next, np); ok {
					for endPos < len(lines[endLine]) && (lines[endLine][endPos] == ' ' || lines[endLine][endPos] == '\t') {
						endPos++
					}
					if strings.TrimSpace(lines[endLine][endPos:]) == "" {
						title = t
						li, pos = endLine, endPos
						consumedTitle = true
					}
				}
			}
		}
	}
	if !consumedTitle && strings.TrimSpace(lines[afterDestLine][pos:]) != "" {
		return "", linkRef{}, start, false
	}
	if !consumedTitle {
		li = afterDestLine
	}
	next := li + 1
	return normalizeRefLabel(rawLabel), linkRef{
		dest:  decodeEntities(unescapeMarkdown(dest)),
		title: decodeEntities(unescapeMarkdown(title)),
	}, next, true
}

func parseRefTitle(lines []string, li, pos int) (string, int, int, bool) {
	line := lines[li]
	op := line[pos]
	cl := byte('"')
	switch op {
	case '\'':
		cl = '\''
	case '(':
		cl = ')'
	case '"':
	default:
		return "", 0, 0, false
	}
	var b strings.Builder
	i := pos + 1
	for {
		for i < len(line) {
			if line[i] == '\\' && i+1 < len(line) {
				b.WriteByte(line[i])
				b.WriteByte(line[i+1])
				i += 2
				continue
			}
			if line[i] == cl {
				return b.String(), li, i + 1, true
			}
			b.WriteByte(line[i])
			i++
		}
		b.WriteByte('\n')
		li++
		if li >= len(lines) || isBlank(lines[li]) {
			return "", 0, 0, false
		}
		line = lines[li]
		i = 0
	}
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
	return htmlBlockKind(line) != 0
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
			n += 4 - n%4
		default:
			return n
		}
	}
	return n
}

func stripIndent(s string, n int) string {
	i := 0
	col := 0
	var out strings.Builder
	for i < len(s) && col < n {
		switch s[i] {
		case ' ':
			col++
			i++
		case '\t':
			next := col + 4 - col%4
			if next <= n {
				col = next
				i++
			} else {
				out.WriteString(strings.Repeat(" ", next-n))
				col = next
				i++
			}
		default:
			return out.String() + s[i:]
		}
	}
	return out.String() + s[i:]
}

func atoiSmall(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

package pdf

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"mdssg/internal/highlight"
	"mdssg/internal/markdown"
)

const (
	pageWidth  = 595.28 // A4
	pageHeight = 841.89
	marginX    = 56.0
	marginTop  = 64.0
	marginBot  = 56.0
)

var (
	colorText   = [3]float64{0.09, 0.10, 0.12}
	colorMuted  = [3]float64{0.42, 0.45, 0.50}
	colorCode   = [3]float64{0.12, 0.13, 0.16}
	colorCodeBg = [3]float64{0.955, 0.965, 0.975}
	colorRule   = [3]float64{0.82, 0.84, 0.87}
)

// Options holds site-wide PDF metadata.
type Options struct {
	Site    string
	Author  string
	Mermaid bool
}

// Exporter renders Markdown ASTs to PDF using an embedded subset of the
// configured TrueType font. The font is parsed once and reused for every
// document.
type Exporter struct {
	fonts *fontSet
	opts  Options
	path  string
}

// NewExporter loads fontPath (TTF or TTC) and prepares a PDF exporter. When
// available, complementary Latin and monospace fonts are loaded for body text
// and code blocks; the configured font remains the CJK fallback.
func NewExporter(fontPath string, opts Options) (*Exporter, error) {
	font, err := LoadFont(fontPath)
	if err != nil {
		return nil, err
	}
	return &Exporter{
		fonts: newFontSet(font, fontPath),
		opts:  opts,
		path:  fontPath,
	}, nil
}

// FontPath returns the source font file of the exporter.
func (e *Exporter) FontPath() string { return e.path }

// FontPaths returns every font file used by the exporter, for cache keys.
func (e *Exporter) FontPaths() []string { return e.fonts.filesUsed() }

// Render produces a PDF for one Markdown document.
func (e *Exporter) Render(doc *markdown.Node, title, subtitle string) ([]byte, error) {
	if strings.TrimSpace(title) == "" {
		title = "Document"
	}
	l := &layout{
		fonts:  e.fonts,
		opts:   e.opts,
		used:   make(map[*Font]map[uint16]rune),
		images: make(map[string]*pdfImage),
	}
	l.newPage()
	l.renderTitle(title, subtitle)

	children := doc.Children
	if len(children) > 0 && children[0].Kind == markdown.Heading && children[0].Level == 1 {
		if strings.EqualFold(strings.TrimSpace(children[0].PlainText()), strings.TrimSpace(title)) {
			children = children[1:]
		}
	}
	l.renderBlocks(children, marginX, pageWidth-2*marginX)
	l.addFooters()
	if l.err != nil {
		return nil, l.err
	}
	return l.build(title, subtitle)
}

// --- PDF writer -----------------------------------------------------------

type pdfObject struct {
	dict   string
	stream []byte
}

type pdfWriter struct {
	objects []*pdfObject
}

func (w *pdfWriter) reserve() int {
	w.objects = append(w.objects, nil)
	return len(w.objects)
}

func (w *pdfWriter) set(id int, dict string) {
	w.objects[id-1] = &pdfObject{dict: dict}
}

func (w *pdfWriter) addObject(dict string) int {
	id := w.reserve()
	w.set(id, dict)
	return id
}

func (w *pdfWriter) addStream(extra string, data []byte, compress bool) int {
	if compress {
		data = deflate(data)
		if extra != "" {
			extra += " "
		}
		extra += "/Filter /FlateDecode"
	}
	dict := fmt.Sprintf("<< %s /Length %d >>", extra, len(data))
	id := w.reserve()
	w.objects[id-1] = &pdfObject{dict: dict, stream: data}
	return id
}

func (w *pdfWriter) build(root, info int) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	offsets := make([]int, len(w.objects)+1)
	for i, obj := range w.objects {
		if obj == nil {
			obj = &pdfObject{dict: "<< >>"}
		}
		offsets[i+1] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n", i+1)
		if obj.stream != nil {
			b.WriteString(obj.dict)
			b.WriteString("\nstream\n")
			b.Write(obj.stream)
			b.WriteString("\nendstream\n")
		} else {
			b.WriteString(obj.dict)
			b.WriteString("\n")
		}
		b.WriteString("endobj\n")
	}

	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(w.objects)+1)
	for i := 1; i <= len(w.objects); i++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(w.objects)+1, root, info, xref)
	return b.Bytes(), nil
}

func deflate(data []byte) []byte {
	var b bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&b, zlib.BestCompression)
	_, _ = zw.Write(data)
	_ = zw.Close()
	return b.Bytes()
}

// --- layout ---------------------------------------------------------------

type page struct {
	ops strings.Builder
}

type outlineEntry struct {
	title string
	page  int
	y     float64
	level int
	kids  []*outlineEntry
}

type pdfImage struct {
	name          string
	width, height int
	data          []byte // zlib-compressed DeviceRGB pixels
}

type layout struct {
	fonts  *fontSet
	opts   Options
	used   map[*Font]map[uint16]rune
	images map[string]*pdfImage
	order  []*pdfImage
	err    error

	pages   []*page
	top     float64
	outline []outlineEntry
}

func (l *layout) newPage() {
	l.pages = append(l.pages, &page{})
	l.top = pageHeight - marginTop
}

func (l *layout) ops() *strings.Builder {
	return &l.pages[len(l.pages)-1].ops
}

func (l *layout) ensure(height float64) {
	if l.top-height < marginBot {
		l.newPage()
	}
}

func colorOp(c [3]float64) string {
	return fmt.Sprintf("%.3f %.3f %.3f", c[0], c[1], c[2])
}

func (l *layout) emitText(ops *strings.Builder, x, baseline float64, text string, size float64, bold bool, color [3]float64) {
	l.emitTextMode(ops, 1, 0, 0, 1, x, baseline, text, size, bold, color, false)
}

func (l *layout) emitCode(ops *strings.Builder, x, baseline float64, text string, size float64, color [3]float64) {
	l.emitTextMode(ops, 1, 0, 0, 1, x, baseline, text, size, false, color, true)
}

func (l *layout) emitTextRotated(ops *strings.Builder, x, baseline float64, text string, size float64, bold bool, color [3]float64, deg float64) {
	rad := deg * math.Pi / 180
	c, s := math.Cos(rad), math.Sin(rad)
	// Scene coordinates grow down; PDF coordinates grow up, so the rotation
	// sign is flipped for the baseline direction.
	l.emitTextMode(ops, c, -s, s, c, x, baseline, text, size, bold, color, false)
}

func (l *layout) emitTextMatrix(ops *strings.Builder, a, b, c, d, e, f float64,
	text string, size float64, bold bool, color [3]float64) {
	l.emitTextMode(ops, a, b, c, d, e, f, text, size, bold, color, false)
}

// emitTextMode splits text into runs that share a font, so Latin, CJK and code
// glyphs can use different typefaces within the same line.
func (l *layout) emitTextMode(ops *strings.Builder, a, b, c, d, e, f float64,
	text string, size float64, bold bool, color [3]float64, mono bool) {
	if text == "" {
		return
	}
	scale := math.Hypot(a, b)
	cursor := 0.0
	var run strings.Builder
	var current *Font
	flush := func() {
		if run.Len() == 0 {
			return
		}
		line := run.String()
		l.emitFontRun(ops, a, b, c, d, e+a*cursor, f+b*cursor, line, size, bold, color, current)
		cursor += current.TextWidth(line, size) * scale
		run.Reset()
	}
	for _, r := range text {
		fnt := l.fonts.pick(r, mono)
		if current != nil && fnt != current {
			flush()
		}
		current = fnt
		run.WriteRune(r)
	}
	flush()
}

func (l *layout) emitFontRun(ops *strings.Builder, a, b, c, d, e, f float64,
	text string, size float64, bold bool, color [3]float64, fnt *Font) {
	used := l.used[fnt]
	if used == nil {
		used = make(map[uint16]rune)
		l.used[fnt] = used
	}
	var hex strings.Builder
	hex.Grow(len(text) * 4)
	for _, r := range text {
		gid := fnt.Glyph(r)
		if gid != 0 {
			if _, ok := used[gid]; !ok {
				used[gid] = r
			}
		}
		fmt.Fprintf(&hex, "%04X", gid)
	}
	name := l.fonts.nameFor(fnt)
	fmt.Fprintf(ops, "BT /%s %.2f Tf %s rg ", name, size, colorOp(color))
	if bold {
		fmt.Fprintf(ops, "%s RG %.2f w 2 Tr ", colorOp(color), math.Max(0.22, size*0.022))
	} else {
		ops.WriteString("0 Tr ")
	}
	fmt.Fprintf(ops, "%.5f %.5f %.5f %.5f %.2f %.2f Tm <%s> Tj ET\n", a, b, c, d, e, f, hex.String())
}

func (l *layout) width(s string, size float64) float64 {
	return l.widthMode(s, size, false)
}

func (l *layout) widthMode(s string, size float64, mono bool) float64 {
	w := 0.0
	for _, r := range s {
		w += l.fonts.pick(r, mono).RuneWidth(r, size)
	}
	return w
}

func (l *layout) runeWidth(r rune, size float64) float64 {
	return l.fonts.pick(r, false).RuneWidth(r, size)
}

func (l *layout) runeWidthMode(r rune, size float64, mono bool) float64 {
	return l.fonts.pick(r, mono).RuneWidth(r, size)
}

func (l *layout) wrap(text string, size, maxWidth float64) []string {
	text = strings.ReplaceAll(text, "\t", "    ")
	text = strings.ReplaceAll(text, "\r", "")
	var lines []string
	var line []rune
	w := 0.0
	flush := func() {
		lines = append(lines, strings.TrimRight(string(line), " "))
		line = nil
		w = 0
	}
	for _, r := range text {
		if r == '\n' {
			flush()
			continue
		}
		if r == ' ' && len(line) == 0 {
			continue
		}
		rw := l.runeWidth(r, size)
		if w+rw > maxWidth && len(line) > 0 {
			idx := -1
			for i := len(line) - 1; i >= 0; i-- {
				if line[i] == ' ' {
					idx = i
					break
				}
			}
			if idx > 0 {
				lines = append(lines, strings.TrimRight(string(line[:idx]), " "))
				line = append([]rune(nil), line[idx+1:]...)
				w = l.width(string(line), size)
			} else {
				flush()
			}
		}
		line = append(line, r)
		w += rw
	}
	flush()
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func (l *layout) renderTitle(title, subtitle string) {
	lines := l.wrap(title, 24, pageWidth-2*marginX)
	for _, line := range lines {
		l.ensure(30)
		l.emitText(l.ops(), marginX, l.top-24*0.82, line, 24, true, colorText)
		l.top -= 30
	}
	if strings.TrimSpace(subtitle) != "" {
		l.top -= 2
		l.paragraph(subtitle, marginX, pageWidth-2*marginX, 10.5, 15, false, colorMuted)
	}
	l.top -= 8
	l.rule()
	l.top -= 4
}

func (l *layout) paragraph(text string, x, width, size, lineHeight float64, bold bool, color [3]float64) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	for _, line := range l.wrap(text, size, width) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		l.ensure(lineHeight)
		l.emitText(l.ops(), x, l.top-size*0.8, line, size, bold, color)
		l.top -= lineHeight
	}
	l.top -= 4
}

func (l *layout) heading(n *markdown.Node, x, width float64) {
	text := strings.TrimSpace(n.PlainText())
	if text == "" {
		return
	}
	size := 12.0
	switch n.Level {
	case 1:
		size = 21
	case 2:
		size = 16.5
	case 3:
		size = 13.5
	}
	l.top -= size * 0.55
	first := true
	for _, line := range l.wrap(text, size, width) {
		l.ensure(size * 1.5)
		baseline := l.top - size*0.82
		l.emitText(l.ops(), x, baseline, line, size, true, colorText)
		if first {
			l.outline = append(l.outline, outlineEntry{title: text, page: len(l.pages) - 1, y: baseline, level: n.Level})
			first = false
		}
		l.top -= size * 1.5
	}
	l.top -= 5
}

func (l *layout) rule() {
	l.ensure(12)
	l.top -= 6
	fmt.Fprintf(l.ops(), "q %s RG 0.6 w %.2f %.2f m %.2f %.2f l S Q\n",
		colorOp(colorRule), marginX, l.top, pageWidth-marginX, l.top)
	l.top -= 8
}

func (l *layout) thinRule() {
	fmt.Fprintf(l.ops(), "q %s RG 0.5 w %.2f %.2f m %.2f %.2f l S Q\n",
		colorOp(colorRule), marginX, l.top, pageWidth-marginX, l.top)
	l.top -= 3
}

func (l *layout) renderBlocks(nodes []*markdown.Node, x, width float64) {
	for _, n := range nodes {
		switch n.Kind {
		case markdown.Paragraph:
			l.paragraph(inlineText(n.Children), x, width, 11, 16.5, false, colorText)
		case markdown.Heading:
			l.heading(n, x, width)
		case markdown.CodeBlock:
			l.codeBlockNode(n, x, width)
		case markdown.Media:
			l.media(n, x, width)
		case markdown.BlockQuote:
			l.blockQuote(n, x, width)
		case markdown.List:
			l.list(n, x, width)
		case markdown.Table:
			l.table(n, x, width)
		case markdown.ThematicBreak:
			l.rule()
		case markdown.HTMLBlock:
			// Raw HTML has no print representation.
		case markdown.ListItem:
			l.renderBlocks(n.Children, x, width)
		default:
			if len(n.Children) > 0 {
				l.renderBlocks(n.Children, x, width)
			}
		}
	}
}

func (l *layout) list(n *markdown.Node, x, width float64) {
	for i, item := range n.Children {
		marker := "•"
		bulletFont := l.fonts.pick('•', false)
		if !bulletFont.HasRune('•') {
			if bulletFont.HasRune('·') {
				marker = "·"
			} else {
				marker = "-"
			}
		}
		if n.Ordered {
			marker = strconv.Itoa(n.Start+i) + "."
		}
		markerW := l.width(marker+" ", 11)
		l.ensure(17)
		l.emitText(l.ops(), x, l.top-11*0.8, marker, 11, false, colorMuted)

		if len(item.Children) > 0 && item.Children[0].Kind == markdown.Paragraph {
			l.paragraph(inlineText(item.Children[0].Children), x+markerW, width-markerW, 11, 16.5, false, colorText)
			for _, c := range item.Children[1:] {
				l.renderBlocks([]*markdown.Node{c}, x+markerW, width-markerW)
			}
		} else {
			l.top -= 16.5
			l.renderBlocks(item.Children, x+markerW, width-markerW)
		}
		l.top -= 2
	}
}

func (l *layout) blockQuote(n *markdown.Node, x, width float64) {
	startPage := len(l.pages) - 1
	startTop := l.top
	l.renderBlocks(n.Children, x+14, width-14)
	if len(l.pages)-1 == startPage && startTop-l.top > 2 {
		fmt.Fprintf(l.ops(), "q %s RG 2 w %.2f %.2f m %.2f %.2f l S Q\n",
			colorOp(colorRule), x+5, l.top+4, x+5, startTop-4)
	}
}

func (l *layout) codeBlock(literal, lang string, x, width float64) {
	literal = strings.ReplaceAll(literal, "\r\n", "\n")
	lines := l.wrapCodeSpans(literal, lang, 9, width-16)
	if len(lines) == 0 {
		return
	}
	lineH, pad := 12.5, 8.0
	for len(lines) > 0 {
		avail := int((l.top - marginBot - 2*pad) / lineH)
		if avail < 1 {
			l.newPage()
			continue
		}
		n := avail
		if n > len(lines) {
			n = len(lines)
		}
		blockH := float64(n)*lineH + 2*pad
		if l.top-blockH < marginBot {
			l.newPage()
			continue
		}
		top := l.top
		ops := l.ops()
		fmt.Fprintf(ops, "q %s rg %.2f %.2f %.2f %.2f re f Q\n",
			colorOp(colorCodeBg), x, top-blockH, width, blockH)
		textTop := top - pad
		for _, line := range lines[:n] {
			cursor := x + pad
			for _, run := range line {
				if run.Text == "" {
					continue
				}
				l.emitCode(ops, cursor, textTop-9*0.8, run.Text, 9, codeColor(run.Class))
				cursor += l.widthMode(run.Text, 9, true)
			}
			textTop -= lineH
		}
		l.top = top - blockH - 8
		lines = lines[n:]
	}
}

// wrapCodeSpans highlights the code and wraps it into lines of styled runs.
func (l *layout) wrapCodeSpans(literal, lang string, size, maxWidth float64) [][]highlight.Span {
	spans := highlight.Spans(literal, lang)
	logical := make([][]highlight.Span, 1)
	for _, sp := range spans {
		parts := strings.Split(sp.Text, "\n")
		for i, part := range parts {
			if i > 0 {
				logical = append(logical, nil)
			}
			if part != "" {
				last := len(logical) - 1
				logical[last] = append(logical[last], highlight.Span{Text: part, Class: sp.Class})
			}
		}
	}

	var out [][]highlight.Span
	for _, line := range logical {
		if len(line) == 0 {
			out = append(out, nil)
			continue
		}
		var cur []highlight.Span
		width := 0.0
		for _, sp := range line {
			text := strings.ReplaceAll(sp.Text, "\t", "    ")
			runes := []rune(text)
			for _, r := range runes {
				rw := l.runeWidthMode(r, size, true)
				if width+rw > maxWidth && len(cur) > 0 {
					out = append(out, cur)
					cur = nil
					width = 0
				}
				if n := len(cur); n > 0 && cur[n-1].Class == sp.Class {
					cur[n-1].Text += string(r)
				} else {
					cur = append(cur, highlight.Span{Text: string(r), Class: sp.Class})
				}
				width += rw
			}
		}
		out = append(out, cur)
	}
	for len(out) > 0 && len(out[len(out)-1]) == 0 {
		out = out[:len(out)-1]
	}
	return out
}

var codeColors = map[string][3]float64{
	"comment":  {0.416, 0.451, 0.494},
	"keyword":  {0.812, 0.133, 0.180},
	"string":   {0.039, 0.188, 0.412},
	"number":   {0.020, 0.314, 0.682},
	"literal":  {0.020, 0.314, 0.682},
	"function": {0.510, 0.314, 0.875},
	"type":     {0.584, 0.220, 0.000},
	"builtin":  {0.020, 0.314, 0.682},
	"operator": {0.812, 0.133, 0.180},
	"punct":    {0.341, 0.376, 0.416},
	"tag":      {0.067, 0.388, 0.161},
	"attr":     {0.020, 0.314, 0.682},
	"property": {0.020, 0.314, 0.682},
	"variable": {0.584, 0.220, 0.000},
	"meta":     {0.416, 0.451, 0.494},
	"added":    {0.067, 0.388, 0.161},
	"deleted":  {0.812, 0.133, 0.180},
}

func codeColor(class string) [3]float64 {
	if c, ok := codeColors[class]; ok {
		return c
	}
	return colorCode
}

func (l *layout) table(n *markdown.Node, x, width float64) {
	for i, row := range n.Children {
		cells := make([]string, 0, len(row.Children))
		for _, cell := range row.Children {
			cells = append(cells, inlineText(cell.Children))
		}
		l.paragraph(strings.Join(cells, "  |  "), x, width, 9.5, 13.5, row.Header, colorText)
		if i == 0 {
			l.thinRule()
		}
	}
	l.top -= 4
}

func (l *layout) addFooters() {
	total := len(l.pages)
	left := l.opts.Site
	if left == "" {
		left = "Mdssg"
	}
	for i, p := range l.pages {
		right := fmt.Sprintf("%d / %d", i+1, total)
		l.emitText(&p.ops, marginX, 30, left, 8, false, colorMuted)
		rw := l.width(right, 8)
		l.emitText(&p.ops, pageWidth-marginX-rw, 30, right, 8, false, colorMuted)
		fmt.Fprintf(&p.ops, "q %s RG 0.5 w %.2f 42 m %.2f 42 l S Q\n",
			colorOp(colorRule), marginX, pageWidth-marginX)
	}
}

func (l *layout) media(n *markdown.Node, x, width float64) {
	if l.err != nil {
		return
	}
	switch n.Format {
	case "text":
		l.codeBlock(n.Literal, "", x, width)
	case "png", "jpeg":
		img, err := l.addImage(n.Data, n.Format)
		if err != nil {
			l.err = err
			return
		}
		l.placeImage(img, n.Width, x, width)
	default:
		l.err = fmt.Errorf("plugin output format %q cannot be embedded in PDF; configure png or jpeg, or disable pdf", n.Format)
	}
}

func (l *layout) addImage(data []byte, format string) (*pdfImage, error) {
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:])
	if img, ok := l.images[key]; ok {
		return img, nil
	}

	var config image.Config
	var err error
	switch format {
	case "png":
		config, err = png.DecodeConfig(bytes.NewReader(data))
	case "jpeg":
		config, err = jpeg.DecodeConfig(bytes.NewReader(data))
	default:
		return nil, fmt.Errorf("unsupported image format %q", format)
	}
	if err != nil {
		return nil, fmt.Errorf("decode %s image: %w", format, err)
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, fmt.Errorf("image has invalid dimensions %dx%d", config.Width, config.Height)
	}
	if int64(config.Width)*int64(config.Height) > 25_000_000 {
		return nil, fmt.Errorf("image is too large: %dx%d", config.Width, config.Height)
	}

	var src image.Image
	switch format {
	case "png":
		src, err = png.Decode(bytes.NewReader(data))
	case "jpeg":
		src, err = jpeg.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return nil, fmt.Errorf("decode %s image: %w", format, err)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("image has invalid dimensions %dx%d", w, h)
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	raw := make([]byte, 0, w*h*3)
	for i := 0; i < len(dst.Pix); i += 4 {
		raw = append(raw, dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2])
	}

	img := &pdfImage{
		name:   fmt.Sprintf("Im%d", len(l.order)+1),
		width:  w,
		height: h,
		data:   deflate(raw),
	}
	l.images[key] = img
	l.order = append(l.order, img)
	return img, nil
}

func (l *layout) placeImage(img *pdfImage, hint int, x, width float64) {
	displayW := width
	if hint > 0 {
		displayW = float64(hint)
	} else {
		displayW = 180
	}
	if displayW > width {
		displayW = width
	}
	displayH := displayW * float64(img.height) / float64(img.width)
	maxH := pageHeight - marginTop - marginBot - 16
	if displayH > maxH {
		scale := maxH / displayH
		displayW *= scale
		displayH = maxH
	}
	if l.top-displayH < marginBot+8 {
		l.newPage()
	}
	y := l.top - displayH
	fmt.Fprintf(l.ops(), "q %.2f 0 0 %.2f %.2f %.2f cm /%s Do Q\n",
		displayW, displayH, x+(width-displayW)/2, y, img.name)
	l.top = y - 10
}

func inlineText(nodes []*markdown.Node) string {
	var b strings.Builder
	var walk func(*markdown.Node)
	walk = func(n *markdown.Node) {
		switch n.Kind {
		case markdown.Text, markdown.Code:
			b.WriteString(n.Literal)
		case markdown.SoftBreak, markdown.HardBreak:
			b.WriteByte(' ')
		case markdown.TaskCheckbox:
			if n.Checked {
				b.WriteString("[x] ")
			} else {
				b.WriteString("[ ] ")
			}
		case markdown.Image:
			alt := strings.TrimSpace(n.PlainText())
			if alt == "" {
				alt = "image"
			}
			fmt.Fprintf(&b, "[image: %s] ", alt)
		case markdown.RawHTML:
			// Inline HTML is not printable.
		case markdown.CodeBlock:
			b.WriteString(n.Literal)
			b.WriteByte(' ')
		case markdown.Media:
			b.WriteString(n.Alt)
			b.WriteByte(' ')
		default:
			for _, c := range n.Children {
				walk(c)
			}
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// --- PDF object assembly --------------------------------------------------

func (l *layout) build(title, subtitle string) ([]byte, error) {
	w := &pdfWriter{}
	fontRefs, err := l.addFontObjects(w)
	if err != nil {
		return nil, err
	}
	imageRefs := make(map[string]int, len(l.order))
	for _, img := range l.order {
		imageRefs[img.name] = w.addStream(fmt.Sprintf(
			"/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode",
			img.width, img.height), img.data, false)
	}

	var resources strings.Builder
	resources.WriteString("<< /Font << ")
	for i, ref := range fontRefs {
		fmt.Fprintf(&resources, "/F%d %d 0 R ", i+1, ref)
	}
	resources.WriteString(">>")
	if len(l.order) > 0 {
		resources.WriteString(" /XObject << ")
		for _, img := range l.order {
			fmt.Fprintf(&resources, "/%s %d 0 R ", img.name, imageRefs[img.name])
		}
		resources.WriteString(">>")
	}
	resources.WriteString(" >>")

	pagesRef := w.reserve()
	pageRefs := make([]int, 0, len(l.pages))
	for _, p := range l.pages {
		content := w.addStream("", []byte(p.ops.String()), true)
		pageRef := w.addObject(fmt.Sprintf(
			"<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %.2f %.2f] /Resources %s /Contents %d 0 R >>",
			pagesRef, pageWidth, pageHeight, resources.String(), content))
		pageRefs = append(pageRefs, pageRef)
	}
	kids := make([]string, len(pageRefs))
	for i, ref := range pageRefs {
		kids[i] = fmt.Sprintf("%d 0 R", ref)
	}
	w.set(pagesRef, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pageRefs)))

	outlineRef := l.addOutline(w, pageRefs)
	catalog := fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R", pagesRef)
	if outlineRef != 0 {
		catalog += fmt.Sprintf(" /Outlines %d 0 R /PageMode /UseOutlines", outlineRef)
	}
	catalog += " >>"
	root := w.addObject(catalog)
	info := w.addObject(fmt.Sprintf(
		"<< /Title %s /Author %s /Subject %s /Producer (Mdssg) /Creator (Mdssg) /CreationDate (D:%sZ) >>",
		pdfString(title), pdfString(l.opts.Author), pdfString(subtitle),
		time.Now().UTC().Format("20060102150405")))
	return w.build(root, info)
}

func (l *layout) addFontObjects(w *pdfWriter) ([]int, error) {
	refs := make([]int, 0, len(l.fonts.all))
	for _, font := range l.fonts.all {
		ref, err := addFontObject(w, font, l.used[font])
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func addFontObject(w *pdfWriter, font *Font, used map[uint16]rune) (int, error) {
	subset, err := font.Subset(used)
	if err != nil {
		return 0, fmt.Errorf("subset font: %w", err)
	}
	fontFile := w.addStream(fmt.Sprintf("/Length1 %d", len(subset)), subset, true)
	toUnicode := buildToUnicode(used)
	toUnicodeRef := 0
	if len(toUnicode) > 0 {
		toUnicodeRef = w.addStream("", toUnicode, true)
	}

	gids := make([]int, 0, len(used))
	for gid := range used {
		gids = append(gids, int(gid))
	}
	sort.Ints(gids)
	var widths strings.Builder
	widths.WriteByte('[')
	for _, gid := range gids {
		adv := font.Advance(uint16(gid))
		wv := int(math.Round(float64(adv) * 1000 / float64(font.unitsPerEm)))
		fmt.Fprintf(&widths, "%d [%d] ", gid, wv)
	}
	widths.WriteByte(']')

	scale := 1000.0 / float64(font.unitsPerEm)
	bx0 := int(math.Round(float64(font.bbox[0]) * scale))
	by0 := int(math.Round(float64(font.bbox[1]) * scale))
	bx1 := int(math.Round(float64(font.bbox[2]) * scale))
	by1 := int(math.Round(float64(font.bbox[3]) * scale))
	ascent := int(math.Round(float64(font.ascent) * scale))
	descent := int(math.Round(float64(font.descent) * scale))
	capHeight := int(math.Round(float64(font.capHeight) * scale))
	baseName := "MDSSG+" + font.Name()

	descriptor := w.addObject(fmt.Sprintf(
		"<< /Type /FontDescriptor /FontName /%s /Flags 4 /FontBBox [%d %d %d %d] /ItalicAngle %.2f /Ascent %d /Descent %d /CapHeight %d /StemV 80 /FontFile2 %d 0 R >>",
		baseName, bx0, by0, bx1, by1, font.italicAngle, ascent, descent, capHeight, fontFile))
	cidFont := w.addObject(fmt.Sprintf(
		"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /DW 1000 /W %s /CIDToGIDMap /Identity >>",
		baseName, descriptor, widths.String()))

	type0 := fmt.Sprintf(
		"<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R]",
		baseName, cidFont)
	if toUnicodeRef != 0 {
		type0 += fmt.Sprintf(" /ToUnicode %d 0 R", toUnicodeRef)
	}
	type0 += " >>"
	return w.addObject(type0), nil
}

func (l *layout) addOutline(w *pdfWriter, pages []int) int {
	if len(l.outline) == 0 {
		return 0
	}
	root := w.reserve()
	ids := make([]int, len(l.outline))
	for i := range ids {
		ids[i] = w.reserve()
	}
	byEntry := make(map[*outlineEntry]int, len(l.outline))
	for i := range l.outline {
		byEntry[&l.outline[i]] = ids[i]
	}
	var roots []*outlineEntry
	var stack []*outlineEntry
	for i := range l.outline {
		e := &l.outline[i]
		for len(stack) > 0 && stack[len(stack)-1].level >= e.level {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			roots = append(roots, e)
		} else {
			p := stack[len(stack)-1]
			p.kids = append(p.kids, e)
		}
		stack = append(stack, e)
	}
	var writeLevel func(nodes []*outlineEntry, parent int) (first, last, count int)
	writeLevel = func(nodes []*outlineEntry, parent int) (first, last, count int) {
		if len(nodes) == 0 {
			return 0, 0, 0
		}
		for i, e := range nodes {
			id := byEntry[e]
			pageRef := 0
			if e.page >= 0 && e.page < len(pages) {
				pageRef = pages[e.page]
			}
			dict := fmt.Sprintf("<< /Title %s /Parent %d 0 R /Dest [%d 0 R /XYZ 0 %.2f null]",
				pdfString(e.title), parent, pageRef, e.y)
			if i > 0 {
				dict += fmt.Sprintf(" /Prev %d 0 R", byEntry[nodes[i-1]])
			}
			if i+1 < len(nodes) {
				dict += fmt.Sprintf(" /Next %d 0 R", byEntry[nodes[i+1]])
			}
			childCount := 0
			if len(e.kids) > 0 {
				cf, cl, cc := writeLevel(e.kids, id)
				dict += fmt.Sprintf(" /First %d 0 R /Last %d 0 R /Count %d", cf, cl, cc)
				childCount = cc
			}
			w.set(id, dict+" >>")
			if i == 0 {
				first = id
			}
			last = id
			count += 1 + childCount
		}
		return first, last, count
	}
	first, last, count := writeLevel(roots, root)
	w.set(root, fmt.Sprintf("<< /Type /Outlines /First %d 0 R /Last %d 0 R /Count %d >>",
		first, last, count))
	return root
}

func buildToUnicode(used map[uint16]rune) []byte {
	type entry struct {
		gid  uint16
		text string
	}
	var entries []entry
	for gid, r := range used {
		if gid == 0 || r == 0 {
			continue
		}
		entries = append(entries, entry{gid: gid, text: utf16Hex(r)})
	}
	if len(entries) == 0 {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].gid < entries[j].gid })

	var b strings.Builder
	b.WriteString("/CIDInit /ProcSet findresource begin\n")
	b.WriteString("12 dict begin\nbegincmap\n")
	b.WriteString("/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n")
	b.WriteString("/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n")
	b.WriteString("1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	for start := 0; start < len(entries); start += 100 {
		end := start + 100
		if end > len(entries) {
			end = len(entries)
		}
		fmt.Fprintf(&b, "%d beginbfchar\n", end-start)
		for _, e := range entries[start:end] {
			fmt.Fprintf(&b, "<%04X> <%s>\n", e.gid, e.text)
		}
		b.WriteString("endbfchar\n")
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return []byte(b.String())
}

func utf16Hex(r rune) string {
	units := utf16.Encode([]rune{r})
	var b strings.Builder
	for _, u := range units {
		fmt.Fprintf(&b, "%04X", u)
	}
	return b.String()
}

func pdfString(s string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	b.WriteString(">")
	return b.String()
}

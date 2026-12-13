package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"mdssg/internal/markdown"
)

func findTestFont(t *testing.T, preferCJK bool) string {
	t.Helper()
	candidates := []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
	}
	if preferCJK {
		candidates = append([]string{
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
		}, candidates...)
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Skip("no test font available")
	return ""
}

func TestRenderPDF(t *testing.T) {
	font := findTestFont(t, false)
	exporter, err := NewExporter(font, Options{Site: "Mdssg Docs", Author: "Tester"})
	if err != nil {
		t.Fatal(err)
	}
	doc := markdown.Parse("# Heading\n\nHello **world**.\n\n## Section\n\n- one\n- two\n\n```go\nfmt.Println(\"hi\")\n```\n")
	data, err := exporter.Render(doc, "Heading", "A test document")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatalf("missing PDF header: %q", data[:min(16, len(data))])
	}
	for _, want := range []string{
		"/Type /Catalog",
		"/Type /Pages",
		"/Type /Page ",
		"/Subtype /CIDFontType2",
		"/FontFile2",
		"/ToUnicode",
		"/Length1",
		"xref",
		"trailer",
	} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("PDF missing %q", want)
		}
	}
	if !regexp.MustCompile(`/W \[(?:\d+ \[\d+\] )+\]`).Match(data) {
		t.Error("Type0 font has an invalid /W widths array")
	}
	validateXref(t, data)
	if len(data) > 2_000_000 {
		t.Errorf("subset PDF unexpectedly large: %d bytes", len(data))
	}
}

func TestRenderCJK(t *testing.T) {
	font := findTestFont(t, true)
	exporter, err := NewExporter(font, Options{Site: "Mdssg 文档", Author: "测试"})
	if err != nil {
		t.Fatal(err)
	}
	doc := markdown.Parse("# 中文标题\n\n这是一个纯 Go 的 PDF 导出示例，包含 **粗体** 与 `code`。\n")
	data, err := exporter.Render(doc, "中文标题", "PDF 测试")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatal("missing PDF header")
	}
	validateXref(t, data)
	if len(data) < 1000 {
		t.Errorf("PDF too small: %d bytes", len(data))
	}
}

func validateXref(t *testing.T, data []byte) {
	t.Helper()
	idx := bytes.LastIndex(data, []byte("startxref\n"))
	if idx < 0 {
		t.Fatal("missing startxref")
	}
	line := data[idx+len("startxref\n"):]
	end := bytes.IndexByte(line, '\n')
	if end < 0 {
		t.Fatal("invalid startxref")
	}
	off, err := strconv.Atoi(string(line[:end]))
	if err != nil || off < 0 || off >= len(data) {
		t.Fatalf("invalid xref offset %q", line[:end])
	}
	if !bytes.HasPrefix(data[off:], []byte("xref\n")) {
		t.Fatalf("xref offset does not point at xref: %q", data[off:off+min(20, len(data)-off)])
	}
	// Every offset in the xref table must point at an object header.
	rest := data[off+len("xref\n"):]
	nl := bytes.IndexByte(rest, '\n')
	if nl < 0 {
		t.Fatal("bad xref count")
	}
	parts := strings.Fields(string(rest[:nl]))
	if len(parts) != 2 {
		t.Fatalf("bad xref count line %q", rest[:nl])
	}
	count, _ := strconv.Atoi(parts[1])
	entries := rest[nl+1:]
	if len(entries) < 20 {
		t.Fatal("missing xref free entry")
	}
	entries = entries[20:] // object 0 (free)
	for i := 1; i < count; i++ {
		if len(entries) < 20 {
			t.Fatalf("truncated xref at %d", i)
		}
		entry := entries[:20]
		entries = entries[20:]
		objOff, err := strconv.Atoi(strings.TrimSpace(string(entry[:10])))
		if err != nil || objOff < 0 || objOff >= len(data) {
			t.Fatalf("bad xref offset for object %d: %q", i, entry)
		}
		want := strconv.Itoa(i) + " 0 obj"
		if !bytes.HasPrefix(data[objOff:], []byte(want)) {
			t.Fatalf("object %d offset points to %q", i, data[objOff:objOff+min(20, len(data)-objOff)])
		}
	}
}

func TestRenderPDFMermaid(t *testing.T) {
	font := findTestFont(t, false)
	exporter, err := NewExporter(font, Options{Site: "Docs", Mermaid: true})
	if err != nil {
		t.Fatal(err)
	}
	src := "```mermaid\ngraph TD\n  A[Start] --> B{Choice}\n  B -->|yes| C[Done]\n```\n\n```mermaid\nsequenceDiagram\n  participant A\n  participant B\n  A->>B: hello\n```\n\n```mermaid\nclassDiagram\n  class A {\n    +Run() error\n  }\n  class B\n  A --> B: uses\n```\n"
	data, err := exporter.Render(markdown.Parse(src), "Diagrams", "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatal("invalid PDF header")
	}
	if len(data) < 2000 {
		t.Errorf("PDF too small: %d bytes", len(data))
	}
}

func TestRenderPDFMermaidDisabled(t *testing.T) {
	font := findTestFont(t, false)
	exporter, err := NewExporter(font, Options{Site: "Docs", Mermaid: false})
	if err != nil {
		t.Fatal(err)
	}
	data, err := exporter.Render(markdown.Parse("```mermaid\ngraph TD\n A-->B\n```\n"), "Diagrams", "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatal("invalid PDF header")
	}
}

func TestRenderAllDiagramTypesVector(t *testing.T) {
	font := findTestFont(t, true)
	exporter, err := NewExporter(font, Options{Site: "Docs", Mermaid: true})
	if err != nil {
		t.Fatal(err)
	}
	blocks := []string{
		"graph TD\n A[Start] --> B{Choice}\n B -->|yes| C[Done]\n",
		"sequenceDiagram\n participant A\n participant B\n A->>+B: hello\n B-->>-A: ok\n",
		"classDiagram\n class A {\n +Run() error\n }\n class B\n A --> B: uses\n",
		"stateDiagram-v2\n [*] --> A\n A --> B : go\n B --> [*]\n",
		"erDiagram\n A ||--o{ B : has\n A { string name }\n",
		"pie title P\n \"A\": 1\n \"B\": 2\n",
		"gantt\n dateFormat YYYY-MM-DD\n section S\n Task :a, 2024-01-01, 2d\n",
		"gitGraph\n commit\n branch dev\n checkout dev\n commit\n",
		"mindmap\n root\n  a\n  b\n",
		"timeline\n section 2020\n Event : desc\n",
		"quadrantChart\n A: [0.2,0.8]\n",
		"xychart-beta\n x-axis [a,b]\n y-axis 0 --> 10\n bar [1,2]\n",
		"sankey-beta\n A,B,10\n",
		"block\n a b\n",
		"requirementDiagram\n requirement r {\n id: 1\n }\n",
	}
	var b strings.Builder
	for _, src := range blocks {
		b.WriteString("```mermaid\n")
		b.WriteString(src)
		b.WriteString("```\n\n")
	}
	data, err := exporter.Render(markdown.Parse(b.String()), "All diagrams", "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatal("invalid PDF header")
	}
	if bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Error("diagram PDF must not contain raster image XObjects")
	}
	if len(data) < 5000 {
		t.Errorf("PDF too small: %d bytes", len(data))
	}
}

func TestPDFNestedBookmarks(t *testing.T) {
	font := findTestFont(t, false)
	exporter, err := NewExporter(font, Options{Site: "Bookmarks"})
	if err != nil {
		t.Fatal(err)
	}
	doc := markdown.Parse("# Chapter\n\n## Section\n\n### Detail\n\n## Another\n\n# Appendix\n")
	data, err := exporter.Render(doc, "Bookmarks", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/Outlines", "/PageMode /UseOutlines", "/Title " + pdfString("Chapter"), "/Title " + pdfString("Section"), "/Title " + pdfString("Detail"), "/Title " + pdfString("Another"), "/Title " + pdfString("Appendix")} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("PDF bookmarks missing %q", want)
		}
	}
	if !regexp.MustCompile(`/First \d+ 0 R /Last \d+ 0 R /Count [3-9]`).Match(data) {
		t.Error("PDF outline is not nested/counted")
	}
	validateXref(t, data)
}

func TestRenderMediaImage(t *testing.T) {
	font := findTestFont(t, false)
	exporter, err := NewExporter(font, Options{Site: "Mdssg"})
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 20, G: 120, B: 220, A: 255})
		}
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	doc := &markdown.Node{
		Kind: markdown.Document,
		Children: []*markdown.Node{
			{Kind: markdown.Heading, Level: 1, Children: []*markdown.Node{{Kind: markdown.Text, Literal: "Media"}}},
			{Kind: markdown.Media, Format: "png", Data: pngData.Bytes(), Alt: "test image", Width: 120},
		},
	}
	data, err := exporter.Render(doc, "Media", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"/Subtype /Image",
		"/XObject <<",
		"/Im1",
		"/ColorSpace /DeviceRGB",
	} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("PDF missing %q", want)
		}
	}
	validateXref(t, data)
}

func TestRenderMediaSVGRejected(t *testing.T) {
	font := findTestFont(t, false)
	exporter, err := NewExporter(font, Options{Site: "Mdssg"})
	if err != nil {
		t.Fatal(err)
	}
	doc := &markdown.Node{
		Kind: markdown.Document,
		Children: []*markdown.Node{
			{Kind: markdown.Media, Format: "svg", Data: []byte("<svg></svg>")},
		},
	}
	if _, err := exporter.Render(doc, "SVG", ""); err == nil || !strings.Contains(err.Error(), "cannot be embedded") {
		t.Fatalf("expected SVG rejection, got %v", err)
	}
}

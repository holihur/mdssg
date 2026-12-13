package markdown

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty",
			in:   "",
			want: "",
		},
		{
			name: "atx heading",
			in:   "# Hello\n",
			want: "<h1 id=\"hello\">Hello<a class=\"heading-anchor\" href=\"#hello\" aria-hidden=\"true\">#</a></h1>\n",
		},
		{
			name: "atx heading closing marks",
			in:   "## Hello ##\n",
			want: "<h2 id=\"hello\">Hello<a class=\"heading-anchor\" href=\"#hello\" aria-hidden=\"true\">#</a></h2>\n",
		},
		{
			name: "setext heading",
			in:   "Title\n=====\n",
			want: "<h1 id=\"title\">Title<a class=\"heading-anchor\" href=\"#title\" aria-hidden=\"true\">#</a></h1>\n",
		},
		{
			name: "paragraph and emphasis",
			in:   "Hello *world*",
			want: "<p>Hello <em>world</em></p>\n",
		},
		{
			name: "strong em and strike",
			in:   "**bold** and _em_ and ~~gone~~",
			want: "<p><strong>bold</strong> and <em>em</em> and <del>gone</del></p>\n",
		},
		{
			name: "triple emphasis",
			in:   "***both***",
			want: "<p><em><strong>both</strong></em></p>\n",
		},
		{
			name: "nested emphasis",
			in:   "*a **b** c*",
			want: "<p><em>a <strong>b</strong> c</em></p>\n",
		},
		{
			name: "underscore inside word",
			in:   "snake_case_name",
			want: "<p>snake_case_name</p>\n",
		},
		{
			name: "code span",
			in:   "Use `go test` now.",
			want: "<p>Use <code>go test</code> now.</p>\n",
		},
		{
			name: "fenced code",
			in:   "```go\nfmt.Println(\"hi\")\n```\n",
			want: "<pre><code class=\"language-go\">fmt.<span class=\"tok-function\">Println</span><span class=\"tok-punct\">(</span><span class=\"tok-string\">&quot;hi&quot;</span><span class=\"tok-punct\">)</span>\n</code></pre>\n",
		},
		{
			name: "indented code",
			in:   "    x < y\n",
			want: "<pre><code>x &lt; y\n</code></pre>\n",
		},
		{
			name: "tight list",
			in:   "- a\n- b\n",
			want: "<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n",
		},
		{
			name: "ordered list start",
			in:   "3. c\n",
			want: "<ol start=\"3\">\n<li>c</li>\n</ol>\n",
		},
		{
			name: "nested list",
			in:   "- a\n  - b\n",
			want: "<ul>\n<li>a\n<ul>\n<li>b</li>\n</ul>\n</li>\n</ul>\n",
		},
		{
			name: "loose list",
			in:   "- a\n\n- b\n",
			want: "<ul>\n<li>\n<p>a</p>\n</li>\n<li>\n<p>b</p>\n</li>\n</ul>\n",
		},
		{
			name: "task list",
			in:   "- [x] done\n- [ ] todo\n",
			want: "<ul>\n<li><input type=\"checkbox\" disabled checked> done</li>\n<li><input type=\"checkbox\" disabled> todo</li>\n</ul>\n",
		},
		{
			name: "blockquote",
			in:   "> hi\n",
			want: "<blockquote>\n<p>hi</p>\n</blockquote>\n",
		},
		{
			name: "inline link",
			in:   `[Go](https://go.dev "site")`,
			want: "<p><a href=\"https://go.dev\" title=\"site\">Go</a></p>\n",
		},
		{
			name: "reference link",
			in:   "[foo][bar]\n\n[bar]: /url \"t\"\n",
			want: "<p><a href=\"/url\" title=\"t\">foo</a></p>\n",
		},
		{
			name: "shortcut reference link",
			in:   "[bar]\n\n[bar]: /url\n",
			want: "<p><a href=\"/url\">bar</a></p>\n",
		},
		{
			name: "unresolved reference",
			in:   "[nope]",
			want: "<p>[nope]</p>\n",
		},
		{
			name: "image",
			in:   "![alt *x*](/img.png)",
			want: "<p><img src=\"/img.png\" alt=\"alt x\"></p>\n",
		},
		{
			name: "autolink",
			in:   "<https://example.com>",
			want: "<p><a href=\"https://example.com\">https://example.com</a></p>\n",
		},
		{
			name: "table",
			in:   "| a | b |\n| :- | -: |\n| 1 | 2 |\n",
			want: "<table>\n<thead>\n<tr><th align=\"left\">a</th><th align=\"right\">b</th></tr>\n</thead>\n<tbody>\n<tr><td align=\"left\">1</td><td align=\"right\">2</td></tr>\n</tbody>\n</table>\n",
		},
		{
			name: "thematic break",
			in:   "---\n",
			want: "<hr>\n",
		},
		{
			name: "hard break",
			in:   "a  \nb\n",
			want: "<p>a<br>\nb</p>\n",
		},
		{
			name: "backslash escape",
			in:   `\*not em\*`,
			want: "<p>*not em*</p>\n",
		},
		{
			name: "inline html",
			in:   "a <span>b</span> c",
			want: "<p>a <span>b</span> c</p>\n",
		},
		{
			name: "html block",
			in:   "<div>\nhi\n</div>\n",
			want: "<div>\nhi\n</div>\n",
		},
		{
			name: "unsafe url",
			in:   "[x](javascript:alert(1))",
			want: "<p><a href=\"#\">x</a></p>\n",
		},
		{
			name: "escaped pipe in table",
			in:   "| a \\| b |\n| --- |\n",
			want: "<table>\n<thead>\n<tr><th>a | b</th></tr>\n</thead>\n</table>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Render(tt.in); got != tt.want {
				t.Errorf("Render(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestPlainText(t *testing.T) {
	doc := Parse("Hello **world** — [link](/x) and `code`.\n\nSecond *paragraph*.")
	got := doc.PlainText()
	want := "Hello world — link and code. Second paragraph."
	if got != want {
		t.Errorf("PlainText() = %q, want %q", got, want)
	}
}

func TestAST(t *testing.T) {
	doc := Parse("# Title\n\nParagraph with **strong** text.")
	if len(doc.Children) != 2 {
		t.Fatalf("expected 2 block children, got %d", len(doc.Children))
	}
	h := doc.Children[0]
	if h.Kind != Heading || h.Level != 1 {
		t.Fatalf("first child = kind %v level %d, want heading level 1", h.Kind, h.Level)
	}
	p := doc.Children[1]
	if p.Kind != Paragraph {
		t.Fatalf("second child kind = %v, want paragraph", p.Kind)
	}
	var hasStrong bool
	for _, c := range p.Children {
		if c.Kind == Strong {
			hasStrong = true
		}
	}
	if !hasStrong {
		t.Fatal("expected a Strong inline node")
	}
}

func TestHeadingIDsAndDuplicateAnchors(t *testing.T) {
	doc := Parse("# Title\n\n## One\n\n### Sub\n\n## Two\n\n## One\n")
	var ids []string
	for _, n := range doc.Children {
		if n.Kind == Heading {
			ids = append(ids, n.ID)
		}
	}
	want := []string{"title", "one", "sub", "two", "one-1"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("id[%d] = %q, want %q", i, ids[i], want[i])
		}
	}

	all := TOC(doc)
	if len(all) != 1 || all[0].ID != "title" {
		t.Fatalf("TOC roots = %+v", all)
	}
	sections := all[0].Children
	if len(sections) != 3 || sections[0].ID != "one" || sections[1].ID != "two" || sections[2].ID != "one-1" {
		t.Fatalf("TOC sections = %+v", sections)
	}
	if len(sections[0].Children) != 1 || sections[0].Children[0].ID != "sub" {
		t.Errorf("nested TOC = %+v", sections[0].Children)
	}

	leveled := TOCLevels(doc, 2, 3)
	if len(leveled) != 3 || leveled[0].ID != "one" {
		t.Fatalf("TOCLevels roots = %+v", leveled)
	}
	if got := Parse("## 中文 标题").Children[0].ID; got != "中文-标题" {
		t.Errorf("CJK heading id = %q", got)
	}
}

func TestMermaidBlock(t *testing.T) {
	got := Render("```mermaid\ngraph TD\n  A --> B\n```\n")
	want := "<pre class=\"mermaid\">graph TD\n  A --&gt; B\n</pre>\n"
	if got != want {
		t.Errorf("Render(mermaid)\n got: %q\nwant: %q", got, want)
	}
	if strings.Contains(got, "<code") || strings.Contains(got, "tok-") {
		t.Errorf("mermaid block should not be code-highlighted: %q", got)
	}
}

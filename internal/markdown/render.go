package markdown

import (
	"fmt"
	"html"
	"strings"

	"mdssg/internal/highlight"
)

// HTML renders the node tree to HTML.
func (n *Node) HTML() string {
	var b strings.Builder
	renderBlock(&b, n, false)
	return b.String()
}

func renderBlock(b *strings.Builder, n *Node, tight bool) {
	switch n.Kind {
	case Document:
		for _, c := range n.Children {
			renderBlock(b, c, false)
		}

	case Paragraph:
		if tight {
			renderInlines(b, n.Children)
		} else {
			b.WriteString("<p>")
			renderInlines(b, n.Children)
			b.WriteString("</p>\n")
		}

	case Heading:
		fmt.Fprintf(b, "<h%d", n.Level)
		if n.ID != "" {
			b.WriteString(` id="`)
			b.WriteString(html.EscapeString(n.ID))
			b.WriteString(`"`)
		}
		b.WriteString(">")
		renderInlines(b, n.Children)
		if n.ID != "" {
			b.WriteString(`<a class="heading-anchor" href="#`)
			b.WriteString(html.EscapeString(n.ID))
			b.WriteString(`" aria-hidden="true">#</a>`)
		}
		fmt.Fprintf(b, "</h%d>\n", n.Level)

	case ThematicBreak:
		b.WriteString("<hr>\n")

	case CodeBlock:
		lang := ""
		if fields := strings.Fields(n.Info); len(fields) > 0 {
			lang = fields[0]
		}
		// Mermaid diagrams are marked for server-side rendering at site build
		// time. Without a renderer they degrade to a plain code block.
		if strings.EqualFold(lang, "mermaid") {
			b.WriteString(`<pre class="mermaid">`)
			b.WriteString(escapeText(n.Literal))
			if n.Literal != "" && !strings.HasSuffix(n.Literal, "\n") {
				b.WriteString("\n")
			}
			b.WriteString("</pre>\n")
			break
		}
		b.WriteString("<pre><code")
		if lang != "" {
			b.WriteString(` class="language-`)
			b.WriteString(html.EscapeString(lang))
			b.WriteString(`"`)
		}
		b.WriteString(">")
		b.WriteString(highlight.Render(n.Literal, lang))
		if n.Literal != "" && !strings.HasSuffix(n.Literal, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("</code></pre>\n")

	case HTMLBlock:
		b.WriteString(n.Literal)
		b.WriteString("\n")

	case BlockQuote:
		b.WriteString("<blockquote>\n")
		for _, c := range n.Children {
			renderBlock(b, c, false)
		}
		b.WriteString("</blockquote>\n")

	case List:
		tag := "ul"
		if n.Ordered {
			tag = "ol"
		}
		b.WriteString("<" + tag)
		if n.Ordered && n.Start > 1 {
			fmt.Fprintf(b, ` start="%d"`, n.Start)
		}
		b.WriteString(">\n")
		for _, item := range n.Children {
			b.WriteString("<li>")
			for _, c := range item.Children {
				renderBlock(b, c, n.Tight)
			}
			b.WriteString("</li>\n")
		}
		b.WriteString("</" + tag + ">\n")

	case Table:
		b.WriteString("<table>\n")
		if len(n.Children) > 0 {
			b.WriteString("<thead>\n")
			renderTableRow(b, n.Children[0], n.Aligns, true)
			b.WriteString("</thead>\n")
		}
		if len(n.Children) > 1 {
			b.WriteString("<tbody>\n")
			for _, row := range n.Children[1:] {
				renderTableRow(b, row, n.Aligns, false)
			}
			b.WriteString("</tbody>\n")
		}
		b.WriteString("</table>\n")
	}
}

func renderTableRow(b *strings.Builder, row *Node, aligns []string, header bool) {
	b.WriteString("<tr>")
	tag := "td"
	if header {
		tag = "th"
	}
	for i, cell := range row.Children {
		b.WriteString("<" + tag)
		if i < len(aligns) && aligns[i] != "" {
			b.WriteString(` align="` + aligns[i] + `"`)
		}
		b.WriteString(">")
		renderInlines(b, cell.Children)
		b.WriteString("</" + tag + ">")
	}
	b.WriteString("</tr>\n")
}

func renderInlines(b *strings.Builder, nodes []*Node) {
	for _, n := range nodes {
		switch n.Kind {
		case Text:
			b.WriteString(escapeText(html.UnescapeString(n.Literal)))
		case Code:
			b.WriteString("<code>")
			b.WriteString(escapeText(n.Literal))
			b.WriteString("</code>")
		case Emphasis:
			b.WriteString("<em>")
			renderInlines(b, n.Children)
			b.WriteString("</em>")
		case Strong:
			b.WriteString("<strong>")
			renderInlines(b, n.Children)
			b.WriteString("</strong>")
		case Strikethrough:
			b.WriteString("<del>")
			renderInlines(b, n.Children)
			b.WriteString("</del>")
		case Link:
			b.WriteString(`<a href="`)
			b.WriteString(escapeURL(n.Dest))
			b.WriteString(`"`)
			if n.Title != "" {
				b.WriteString(` title="`)
				b.WriteString(html.EscapeString(n.Title))
				b.WriteString(`"`)
			}
			b.WriteString(">")
			renderInlines(b, n.Children)
			b.WriteString("</a>")
		case Image:
			b.WriteString(`<img src="`)
			b.WriteString(escapeURL(n.Dest))
			b.WriteString(`" alt="`)
			b.WriteString(html.EscapeString(plainInline(n.Children)))
			b.WriteString(`"`)
			if n.Title != "" {
				b.WriteString(` title="`)
				b.WriteString(html.EscapeString(n.Title))
				b.WriteString(`"`)
			}
			b.WriteString(">")
		case SoftBreak:
			b.WriteString("\n")
		case HardBreak:
			b.WriteString("<br>\n")
		case RawHTML:
			b.WriteString(n.Literal)
		case TaskCheckbox:
			if n.Checked {
				b.WriteString(`<input type="checkbox" disabled checked> `)
			} else {
				b.WriteString(`<input type="checkbox" disabled> `)
			}
		case refLink:
			// Unresolved reference links are rendered literally.
			b.WriteString(html.EscapeString(n.refRaw))
		}
	}
}

// escapeText escapes text content. Unlike html.EscapeString it leaves quotes
// and apostrophes untouched, which keeps generated markup readable.
func escapeText(s string) string {
	if !strings.ContainsAny(s, "&<>") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func plainInline(nodes []*Node) string {
	var b strings.Builder
	for _, n := range nodes {
		writePlainText(&b, n)
	}
	return strings.TrimSpace(b.String())
}

func escapeURL(s string) string {
	s = safeURL(s)
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case ' ':
			b.WriteString("%20")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// safeURL drops control characters and rejects URL schemes that could execute
// script when a document is rendered in a browser.
func safeURL(s string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(s))

	colon := strings.IndexByte(clean, ':')
	if colon < 0 {
		return clean
	}
	scheme := strings.ToLower(clean[:colon])
	for i := 0; i < len(scheme); i++ {
		c := scheme[i]
		if !(c >= 'a' && c <= 'z') && !isDigit(c) && c != '+' && c != '-' && c != '.' {
			return clean
		}
	}
	switch scheme {
	case "http", "https", "mailto", "ftp", "ftps", "tel", "irc", "ircs", "news", "xmpp", "magnet":
		return clean
	default:
		return "#"
	}
}

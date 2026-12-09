package site

import (
	"html"
	"strings"

	"mdssg/internal/mermaid"
)

const mermaidOpen = `<pre class="mermaid">`
const mermaidClose = `</pre>`

// renderMermaidHTML replaces server-side Mermaid placeholders emitted by the
// Markdown renderer with inline SVG. Unsupported diagrams fall back to a plain
// code block instead of loading a client-side renderer.
func renderMermaidHTML(src string, enabled bool) (string, error) {
	if !strings.Contains(src, mermaidOpen) {
		return src, nil
	}
	var b strings.Builder
	for {
		start := strings.Index(src, mermaidOpen)
		if start < 0 {
			b.WriteString(src)
			break
		}
		b.WriteString(src[:start])
		rest := src[start+len(mermaidOpen):]
		end := strings.Index(rest, mermaidClose)
		if end < 0 {
			b.WriteString(src[start:])
			break
		}
		source := html.UnescapeString(rest[:end])
		source = strings.TrimRight(source, "\n")
		rendered := false
		if enabled {
			svg, err := mermaid.SVG(source)
			if err != nil {
				return "", err
			}
			b.WriteString(`<figure class="mermaid-diagram">`)
			b.WriteString(svg)
			b.WriteString(`</figure>`)
			rendered = true
		}
		if !rendered {
			b.WriteString(`<pre class="mermaid-source"><code class="language-mermaid">`)
			b.WriteString(html.EscapeString(source))
			b.WriteString(`</code></pre>`)
		}
		src = rest[end+len(mermaidClose):]
	}
	return b.String(), nil
}

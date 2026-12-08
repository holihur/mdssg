package site

import (
	"fmt"
	"html/template"
	"os"

	"mdssg/internal/markdown"
)

// loadSnippet renders an optional site-wide Markdown snippet. A missing file
// is not an error so header.md / footer.md remain opt-in.
func loadSnippet(cfg *Config, path string) (template.HTML, error) {
	if path == "" {
		return "", nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	doc := markdown.Parse(string(data))
	return template.HTML(renderMermaidHTML(doc.HTML(), cfg.MermaidEnabled())), nil
}

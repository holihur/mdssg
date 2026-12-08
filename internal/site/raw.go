package site

import (
	"fmt"
	"strings"
)

// exportMarkdown publishes the original Markdown source of every article next
// to its rendered page. Agents can fetch these files instead of parsing HTML.
func (b *builder) exportMarkdown(posts []*Post, changelog *Post, hasChangelog bool) error {
	export := func(post *Post) error {
		rel := strings.TrimSuffix(strings.TrimPrefix(post.URL, "/"), "/") + ".md"
		key := hashStrings("markdown", cacheVersionString(), post.raw)
		generated, err := b.assetWith(rel, key, func() ([]byte, error) {
			return []byte(post.raw), nil
		})
		if err != nil {
			return err
		}
		if generated {
			b.markdowns++
		}
		post.MarkdownURL = "/" + rel
		return nil
	}

	for _, p := range posts {
		if err := export(p); err != nil {
			return fmt.Errorf("write Markdown for %s: %w", p.SourcePath, err)
		}
	}
	if hasChangelog && changelog != nil {
		if err := export(changelog); err != nil {
			return fmt.Errorf("write changelog Markdown: %w", err)
		}
	}
	return nil
}

// buildLLMS writes an llms.txt style index pointing at the raw Markdown files.
func buildLLMS(cfg *Config, site SiteInfo, posts []*Post, changelog *Post, hasChangelog bool) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", site.Title)
	if site.Description != "" {
		fmt.Fprintf(&b, "> %s\n\n", site.Description)
	}
	if len(posts) > 0 {
		b.WriteString("## Posts\n\n")
		for _, p := range posts {
			fmt.Fprintf(&b, "- [%s](%s)", p.Title, cfg.BaseURLPath(p.MarkdownURL))
			if p.Summary != "" {
				fmt.Fprintf(&b, ": %s", p.Summary)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if hasChangelog && changelog != nil {
		b.WriteString("## Changelog\n\n")
		fmt.Fprintf(&b, "- [%s](%s)\n", changelog.Title, cfg.BaseURLPath(changelog.MarkdownURL))
	}
	return []byte(b.String())
}

func llmsFingerprint(cfg *Config, site SiteInfo, posts []*Post, changelog *Post, hasChangelog bool) string {
	parts := []string{
		"llms", cacheVersionString(), cfg.BaseURL, site.Title, site.Description,
		fmt.Sprintf("%t", hasChangelog),
	}
	for _, p := range posts {
		parts = append(parts, p.Title, p.MarkdownURL, p.Summary)
	}
	if hasChangelog && changelog != nil {
		parts = append(parts, changelog.Title, changelog.MarkdownURL, changelog.Summary)
	}
	return hashStrings(parts...)
}

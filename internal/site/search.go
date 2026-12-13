package site

import (
	"encoding/json"
	"sort"
	"strings"
)

type searchHeading struct {
	Text string `json:"text"`
	ID   string `json:"id"`
}

type searchDoc struct {
	Title       string          `json:"title"`
	URL         string          `json:"url"`
	Section     string          `json:"section,omitempty"`
	Description string          `json:"description,omitempty"`
	Headings    []searchHeading `json:"headings,omitempty"`
	Text        string          `json:"text,omitempty"`
}

type searchIndex struct {
	Pages []searchDoc `json:"pages"`
}

// buildSearchIndex serialises the site's posts for the client-side search
// page. It stays deterministic by following the already sorted post order.
func buildSearchIndex(posts []*Post, nav []*NavItem) []byte {
	sections := make(map[string]string)
	for _, entry := range flattenNav(nav) {
		if entry.Section != "" {
			sections[normalizeNavURL(entry.URL)] = entry.Section
		}
	}
	index := searchIndex{Pages: make([]searchDoc, 0, len(posts))}
	for _, p := range posts {
		doc := searchDoc{
			Title:       p.Title,
			URL:         p.URL,
			Section:     sections[normalizeNavURL(p.URL)],
			Description: p.Description,
			Text:        p.Plain,
		}
		for _, item := range p.TOC {
			doc.Headings = append(doc.Headings, searchHeading{Text: item.Text, ID: item.ID})
			for _, child := range item.Children {
				doc.Headings = append(doc.Headings, searchHeading{Text: child.Text, ID: child.ID})
			}
		}
		index.Pages = append(index.Pages, doc)
	}
	sort.SliceStable(index.Pages, func(i, j int) bool {
		return strings.ToLower(index.Pages[i].Title) < strings.ToLower(index.Pages[j].Title)
	})
	data, _ := json.Marshal(index)
	return data
}

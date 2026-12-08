package site

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"mdssg/internal/markdown"
)

// NavItem is a node in the site navigation tree shown beside posts.
type NavItem struct {
	Title    string     `json:"title"`
	URL      string     `json:"url,omitempty"`
	Active   bool       `json:"active,omitempty"`
	Trail    bool       `json:"trail,omitempty"`
	Children []*NavItem `json:"children,omitempty"`
}

// loadNavigation builds the sidebar tree. A side.md file, when present, takes
// precedence over the tree derived from the content directory; an empty or
// unreadable side.md falls back to the generated tree.
func loadNavigation(cfg *Config, posts []*Post) ([]*NavItem, error) {
	if path := cfg.SidePath(); path != "" {
		items, err := loadSideNav(path)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			return items, nil
		}
	}
	return buildContentNav(cfg.ContentPath(), posts), nil
}

// loadSideNav parses side.md as a nested Markdown list, e.g.
//
//   - [Guides](/posts/guides/)
//   - [Getting started](/posts/guides/start/)
//   - Reference
//   - [API](/posts/api/)
//
// Items without a link act as group labels. A missing file yields no items.
func loadSideNav(path string) ([]*NavItem, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	doc := markdown.Parse(string(data))
	for _, node := range doc.Children {
		if node.Kind == markdown.List {
			return navItemsFromList(node), nil
		}
	}
	return nil, nil
}

func navItemsFromList(list *markdown.Node) []*NavItem {
	items := make([]*NavItem, 0, len(list.Children))
	for _, li := range list.Children {
		if li.Kind != markdown.ListItem {
			continue
		}
		item := &NavItem{}
		for _, child := range li.Children {
			switch child.Kind {
			case markdown.Paragraph, markdown.Heading:
				if link := firstLink(child); link != nil {
					item.Title = collapse(link.PlainText())
					item.URL = link.Dest
				} else if item.Title == "" {
					item.Title = collapse(child.PlainText())
				}
			case markdown.List:
				item.Children = navItemsFromList(child)
			}
		}
		if item.Title == "" {
			continue
		}
		items = append(items, item)
	}
	return items
}

func firstLink(n *markdown.Node) *markdown.Node {
	if n.Kind == markdown.Link {
		return n
	}
	for _, child := range n.Children {
		if link := firstLink(child); link != nil {
			return link
		}
	}
	return nil
}

// buildContentNav derives the tree from the content directory layout. Posts in
// subdirectories become nested groups; an index.md names its directory.
func buildContentNav(root string, posts []*Post) []*NavItem {
	if len(posts) == 0 {
		return nil
	}
	top := &navDir{dirs: make(map[string]*navDir)}
	for _, p := range posts {
		rel, err := filepath.Rel(root, p.SourcePath)
		if err != nil || rel == "." {
			rel = filepath.Base(p.SourcePath)
		}
		node := top
		if dir := filepath.ToSlash(filepath.Dir(rel)); dir != "." && dir != "" {
			for _, part := range strings.Split(dir, "/") {
				if part == "" || part == "." {
					continue
				}
				child := node.dirs[part]
				if child == nil {
					child = &navDir{name: part, dirs: make(map[string]*navDir)}
					node.dirs[part] = child
				}
				node = child
			}
		}
		base := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		if strings.EqualFold(base, "index") {
			node.index = p
		} else {
			node.posts = append(node.posts, p)
		}
	}
	return top.items()
}

type navDir struct {
	name  string
	dirs  map[string]*navDir
	posts []*Post
	index *Post
}

func (d *navDir) items() []*NavItem {
	items := make([]*NavItem, 0, len(d.dirs)+len(d.posts))
	names := make([]string, 0, len(d.dirs))
	for name := range d.dirs {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := humanizeNavName(names[i]), humanizeNavName(names[j])
		if !strings.EqualFold(a, b) {
			return strings.ToLower(a) < strings.ToLower(b)
		}
		return a < b
	})
	for _, name := range names {
		child := d.dirs[name]
		children := child.items()
		item := &NavItem{Title: humanizeNavName(name), Children: children}
		if child.index != nil {
			item.Title = child.index.Title
			item.URL = child.index.URL
		}
		if item.URL == "" && len(children) == 0 {
			continue
		}
		items = append(items, item)
	}
	for _, p := range d.posts {
		items = append(items, &NavItem{Title: p.Title, URL: p.URL})
	}
	return items
}

// humanizeNavName turns a directory name such as "getting-started" into
// "Getting Started". Non-ASCII names are left as-is apart from separators.
func humanizeNavName(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' })
	if len(words) == 0 {
		return s
	}
	for i, word := range words {
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

// markNavActive returns a copy of items with the current page marked active
// and its ancestors marked as trail so the sidebar can highlight the path.
func markNavActive(items []*NavItem, current string) []*NavItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]*NavItem, 0, len(items))
	for _, item := range items {
		cp := &NavItem{Title: item.Title, URL: item.URL}
		cp.Children = markNavActive(item.Children, current)
		if cp.URL != "" && navURLMatches(cp.URL, current) {
			cp.Active = true
		}
		if cp.Active || hasActiveNav(cp.Children) {
			cp.Trail = true
		}
		out = append(out, cp)
	}
	return out
}

func hasActiveNav(items []*NavItem) bool {
	for _, item := range items {
		if item.Active || item.Trail {
			return true
		}
	}
	return false
}

func navURLMatches(a, b string) bool {
	return normalizeNavURL(a) == normalizeNavURL(b)
}

func normalizeNavURL(u string) string {
	u = strings.TrimSpace(u)
	if i := strings.IndexAny(u, "#?"); i >= 0 {
		u = u[:i]
	}
	u = strings.TrimSuffix(u, "index.html")
	if u == "" {
		return "/"
	}
	if !strings.HasPrefix(u, "/") && !strings.Contains(u, "://") {
		u = "/" + u
	}
	u = strings.TrimSuffix(u, "/")
	if u == "" {
		return "/"
	}
	return u
}

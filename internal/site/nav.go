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

// scopeNav limits the sidebar to the top-level column that contains current.
// Columns are groups with children; a standalone top-level link keeps the full
// tree so that sites without columns behave as before. The returned title is
// empty when no narrower scope applies.
func scopeNav(items []*NavItem, current string) ([]*NavItem, string) {
	for _, item := range items {
		if len(item.Children) == 0 {
			continue
		}
		if navContainsURL(item, current) {
			return []*NavItem{item}, item.Title
		}
	}
	return items, ""
}

func navContainsURL(item *NavItem, current string) bool {
	if item.URL != "" && navURLMatches(item.URL, current) {
		return true
	}
	for _, child := range item.Children {
		if navContainsURL(child, current) {
			return true
		}
	}
	return false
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

// navEntry is a flattened navigation item with its top-level section label.
type navEntry struct {
	Title   string
	URL     string
	Section string
}

func flattenNav(items []*NavItem) []navEntry {
	var out []navEntry
	var walk func([]*NavItem, string)
	walk = func(children []*NavItem, section string) {
		for _, item := range children {
			entry := navEntry{Title: item.Title, URL: item.URL, Section: section}
			if entry.URL != "" {
				out = append(out, entry)
			}
			childSection := section
			if len(item.Children) > 0 {
				childSection = item.Title
			}
			walk(item.Children, childSection)
		}
	}
	walk(items, "")
	return out
}

// navNeighbors returns the previous and next linked pages in the flattened
// navigation order. Callers pass a scoped tree to keep reading order inside a
// column.
func navNeighbors(items []*NavItem, current string) (prev, next navEntry, ok bool) {
	entries := flattenNav(items)
	for i, entry := range entries {
		if !navURLMatches(entry.URL, current) {
			continue
		}
		ok = true
		if i > 0 {
			prev = entries[i-1]
		}
		if i+1 < len(entries) {
			next = entries[i+1]
		}
		return prev, next, ok
	}
	return prev, next, false
}

func navPath(items []*NavItem, url string) []*NavItem {
	for _, item := range items {
		if item.URL != "" && navURLMatches(item.URL, url) {
			return []*NavItem{item}
		}
		if path := navPath(item.Children, url); path != nil {
			return append([]*NavItem{item}, path...)
		}
	}
	return nil
}

func navPost(entry navEntry) *Post {
	return &Post{Title: entry.Title, URL: entry.URL}
}

func breadcrumbsFor(items []*NavItem, url, home, fallback string) []Breadcrumb {
	crumbs := []Breadcrumb{{Title: home, URL: "/"}}
	path := navPath(items, url)
	if len(path) == 0 {
		if fallback != "" {
			crumbs = append(crumbs, Breadcrumb{Title: fallback, Current: true})
		}
		return crumbs
	}
	for i, item := range path {
		last := i == len(path)-1
		if last {
			crumbs = append(crumbs, Breadcrumb{Title: item.Title, Current: true})
			continue
		}
		link := item.URL
		if link == "" {
			link = firstNavURL(item.Children)
		}
		// Group labels often have no page of their own. Link them to their
		// first page; if that page is the current one, omit the duplicate
		// label instead of leaving an inert breadcrumb.
		if link == "" || navURLMatches(link, url) {
			continue
		}
		crumbs = append(crumbs, Breadcrumb{Title: item.Title, URL: link})
	}
	return crumbs
}

func firstNavURL(items []*NavItem) string {
	for _, item := range items {
		if item.URL != "" {
			return item.URL
		}
		if url := firstNavURL(item.Children); url != "" {
			return url
		}
	}
	return ""
}

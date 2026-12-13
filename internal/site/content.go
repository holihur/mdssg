package site

import (
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"mdssg/internal/markdown"
)

// Tag is a tag with its precomputed slug and post count.
type Tag struct {
	Name  string
	Slug  string
	URL   string
	Count int
}

// Post is a parsed content file.
type Post struct {
	Title          string
	Slug           string
	URL            string
	Date           time.Time
	DateDisplay    string
	DateISO        string
	Updated        time.Time
	UpdatedDisplay string
	Tags           []*Tag
	Draft          bool
	Description    string
	Author         string
	Template       string
	Extra          map[string]string
	SourcePath     string
	Markdown       string

	Content     template.HTML
	PDFURL      string
	MarkdownURL string
	TOC         []*markdown.TOCItem
	ShowTOC     bool
	Plain       string
	Summary     string
	WordCount   int
	ReadingTime int

	tagNames []string
	// doc is the parsed AST after Mermaid/plugin resolution. It is shared by
	// the HTML renderer and the PDF exporter.
	doc *markdown.Node
	// raw is the original source file, including front matter, published as
	// Markdown for agents and other machine readers.
	raw string
}

func loadPosts(cfg *Config, includeDrafts bool, cache map[string]*Post) ([]*Post, error) {
	root := cfg.ContentPath()
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("content directory not found: %s", root)
	}

	var posts []*Post
	used := make(map[string]bool)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && strings.HasPrefix(name, ".") {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".md" && ext != ".markdown" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(data)
		if !includeDrafts {
			fm, _, err := parseFrontMatter(src, cfg.Location())
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if fm.Draft {
				return nil
			}
		}

		var post *Post
		key := ""
		if cache != nil {
			key = hashStrings(path, cfg.Location().String(), cacheVersionString(),
				fmt.Sprintf("%t", cfg.MermaidEnabled()), pluginFingerprint(cfg), src)
			used[key] = true
			if cached, ok := cache[key]; ok {
				post = clonePost(cached)
			}
		}
		if post == nil {
			post, err = parsePost(cfg, root, path, src)
			if err != nil {
				return err
			}
			if cache != nil {
				cache[key] = clonePost(post)
			}
		}
		if post.Draft && !includeDrafts {
			return nil
		}
		posts = append(posts, post)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if cache != nil {
		for key := range cache {
			if !used[key] {
				delete(cache, key)
			}
		}
	}

	seen := make(map[string]string, len(posts))
	for _, p := range posts {
		if prev, ok := seen[p.Slug]; ok {
			return nil, fmt.Errorf("duplicate slug %q in %s and %s", p.Slug, prev, p.SourcePath)
		}
		seen[p.Slug] = p.SourcePath
	}
	return posts, nil
}

func clonePost(p *Post) *Post {
	cp := *p
	cp.Tags = nil
	cp.PDFURL = ""
	return &cp
}

func parsePost(cfg *Config, contentRoot, path, src string) (*Post, error) {
	fm, body, err := parseFrontMatter(src, cfg.Location())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	doc := markdown.Parse(body)
	if err := resolvePlugins(cfg, doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	plain := collapse(doc.PlainText())

	title := fm.Title
	if title == "" {
		title = firstHeading(doc)
	}
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}

	slug := strings.Trim(fm.Slug, "/")
	if slug == "" {
		slug = slugFromContentPath(contentRoot, path)
	}
	if slug == "" {
		slug = Slugify(title)
	}
	if slug == "" {
		return nil, fmt.Errorf("%s: cannot derive a slug", path)
	}

	date := fm.Date
	if date.IsZero() {
		if d, ok := dateFromFilename(filepath.Base(path), cfg.Location()); ok {
			date = d
		}
	}

	description := fm.Description
	if description == "" {
		description = summarize(plain, 200)
	}

	// Prefer an explicit front matter description/summary/excerpt for the
	// list summary; otherwise fall back to an excerpt of the body.
	summary := fm.Description
	if summary == "" {
		summary = summarize(plain, 220)
	}

	words := countWords(plain)
	reading := 0
	if words > 0 {
		reading = (words + 199) / 200
		if reading < 1 {
			reading = 1
		}
	}

	toc := markdown.TOCLevels(doc, 2, 3)
	showTOC := len(toc) > 0
	if fm.TOC != nil {
		showTOC = *fm.TOC && len(toc) > 0
	}

	content, err := renderMermaidHTML(doc.HTML(), cfg.MermaidEnabled())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	post := &Post{
		Title:       title,
		Slug:        slug,
		URL:         "/posts/" + slug + "/",
		Date:        date,
		Updated:     fm.Updated,
		Tags:        nil,
		Draft:       fm.Draft,
		Description: description,
		Author:      fm.Author,
		Template:    fm.Template,
		Extra:       fm.Extra,
		SourcePath:  path,
		Markdown:    body,
		Content:     template.HTML(content),
		TOC:         toc,
		ShowTOC:     showTOC,
		Plain:       plain,
		Summary:     summary,
		WordCount:   words,
		ReadingTime: reading,
		tagNames:    fm.Tags,
		doc:         doc,
		raw:         src,
	}
	if !date.IsZero() {
		post.DateDisplay = date.Format("2006-01-02")
		post.DateISO = date.Format("2006-01-02")
	}
	if !fm.Updated.IsZero() {
		post.UpdatedDisplay = fm.Updated.Format("2006-01-02")
	}
	return post, nil
}

func sortPosts(posts []*Post) {
	sort.SliceStable(posts, func(i, j int) bool {
		a, b := posts[i], posts[j]
		if !a.Date.Equal(b.Date) {
			if a.Date.IsZero() {
				return false
			}
			if b.Date.IsZero() {
				return true
			}
			return a.Date.After(b.Date)
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
}

// Slugify converts a title or filename into a URL-friendly slug. Unicode
// letters (including CJK) are preserved; other characters become dashes.
func Slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// slugFromContentPath preserves nested content directories in the public URL.
// A file named index.md represents its directory, so content/guides/index.md
// becomes /posts/guides/ and content/guides/start.md becomes
// /posts/guides/start/.
func slugFromContentPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return slugFromFilename(path)
	}
	rel = filepath.ToSlash(rel)
	dir := filepath.ToSlash(filepath.Dir(rel))
	base := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
	name := slugFromFilename(path)
	if strings.EqualFold(base, "index") {
		name = ""
	}
	parts := make([]string, 0, 4)
	for _, part := range strings.Split(dir, "/") {
		if part == "" || part == "." {
			continue
		}
		if slug := Slugify(part); slug != "" {
			parts = append(parts, slug)
		}
	}
	if name != "" {
		parts = append(parts, name)
	}
	return strings.Join(parts, "/")
}

func slugFromFilename(path string) string {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if len(name) > 11 && name[10] == '-' {
		if _, err := time.Parse("2006-01-02", name[:10]); err == nil {
			name = name[11:]
		}
	}
	return Slugify(name)
}

func dateFromFilename(name string, loc *time.Location) (time.Time, bool) {
	name = strings.TrimSuffix(name, filepath.Ext(name))
	if len(name) < 10 {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02", name[:10], loc)
	if err != nil {
		return time.Time{}, false
	}
	if len(name) > 10 && name[10] != '-' {
		return time.Time{}, false
	}
	return t, true
}

func firstHeading(doc *markdown.Node) string {
	for _, n := range doc.Children {
		if n.Kind == markdown.Heading {
			return n.PlainText()
		}
	}
	return ""
}

func summarize(s string, max int) string {
	s = collapse(s)
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	cut := string(r[:max])
	if i := strings.LastIndexAny(cut, " \t\n"); i > max/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:，。；：、") + "…"
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func countWords(s string) int {
	words := 0
	inWord := false
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r), unicode.Is(unicode.Hiragana, r),
			unicode.Is(unicode.Katakana, r), unicode.Is(unicode.Hangul, r):
			words++
			inWord = false
		case unicode.IsSpace(r) || unicode.IsPunct(r):
			inWord = false
		default:
			if !inWord {
				words++
				inWord = true
			}
		}
	}
	return words
}

// loadChangelog renders the configured changelog file into an article-like
// page. A missing file simply disables the changelog section.
func loadChangelog(cfg *Config) (*Post, bool, error) {
	path := cfg.ChangelogPath()
	if path == "" {
		return nil, false, nil
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, false, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, fmt.Errorf("read changelog: %w", err)
	}
	fm, body, err := parseFrontMatter(string(data), cfg.Location())
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}
	raw := string(data)

	doc := markdown.Parse(body)
	if err := resolvePlugins(cfg, doc); err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}
	// Drop the leading H1 so it does not duplicate the page title.
	if len(doc.Children) > 0 && doc.Children[0].Kind == markdown.Heading && doc.Children[0].Level == 1 {
		doc.Children = doc.Children[1:]
	}
	plain := collapse(doc.PlainText())

	title := fm.Title
	if title == "" {
		title = "Changelog"
	}
	description := fm.Description
	if description == "" {
		description = summarize(plain, 200)
	}
	toc := markdown.TOCLevels(doc, 2, 3)
	content, err := renderMermaidHTML(doc.HTML(), cfg.MermaidEnabled())
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}

	post := &Post{
		Title:       title,
		Slug:        "changelog",
		URL:         "/changelog/",
		Description: description,
		SourcePath:  path,
		Markdown:    body,
		Content:     template.HTML(content),
		TOC:         toc,
		ShowTOC:     len(toc) > 0,
		Plain:       plain,
		Summary:     description,
		doc:         doc,
		raw:         raw,
	}
	return post, true, nil
}

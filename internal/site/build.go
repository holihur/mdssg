package site

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed theme
var embeddedTheme embed.FS

// BuildOptions controls a site build.
type BuildOptions struct {
	// Drafts includes posts marked as drafts.
	Drafts bool
	// Keep leaves the existing output directory in place instead of removing
	// it before writing.
	Keep bool
	// Incremental keeps unchanged outputs from the previous build, skips
	// re-rendering them and removes outputs that are no longer generated.
	Incremental bool
	// Jobs bounds concurrent page rendering. Zero uses GOMAXPROCS (capped at 8).
	Jobs int

	// parseCache reuses parsed posts across builds in the same process. It is
	// managed by the development server.
	parseCache map[string]*Post
}

// Result summarises a completed build.
type Result struct {
	Posts     int
	Pages     int
	PDFs      int
	Markdowns int
	Cached    int
	Removed   int
	Written   int
	OutputDir string
	Duration  time.Duration
}

// Build loads a configuration file and builds the site.
func Build(configPath string, opts BuildOptions) (*Result, error) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return nil, err
	}
	return BuildSite(cfg, opts)
}

// BuildSite builds a site from an already loaded configuration.
func BuildSite(cfg *Config, opts BuildOptions) (*Result, error) {
	start := time.Now()
	if opts.Incremental {
		opts.Keep = true
	}

	posts, err := loadPosts(cfg, opts.Drafts, opts.parseCache)
	if err != nil {
		return nil, err
	}
	sortPosts(posts)
	tags := assignTags(posts)
	nav, err := loadNavigation(cfg, posts)
	if err != nil {
		return nil, err
	}

	changelog, hasChangelog, err := loadChangelog(cfg)
	if err != nil {
		return nil, err
	}

	headerHTML, err := loadSnippet(cfg, cfg.HeaderPath())
	if err != nil {
		return nil, err
	}
	footerHTML, err := loadSnippet(cfg, cfg.FooterPath())
	if err != nil {
		return nil, err
	}

	tmpl, err := loadTemplates(cfg)
	if err != nil {
		return nil, err
	}
	tmplHash, err := templateFingerprint(cfg)
	if err != nil {
		return nil, err
	}

	b := newBuilder(cfg, opts.Incremental)
	if opts.Jobs > 0 {
		b.jobsLimit = opts.Jobs
	}
	b.tmplHash = tmplHash

	out := b.out
	if !opts.Keep {
		if err := os.RemoveAll(out); err != nil {
			return nil, fmt.Errorf("clean output directory: %w", err)
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}

	// PDF exports must exist before post pages are rendered so the download
	// links can be included.
	if cfg.PDFEnabled() {
		exporter, explicit, exportErr := newPDFExporter(cfg)
		if exportErr != nil && explicit {
			return nil, exportErr
		}
		if exporter != nil {
			if err := b.exportPDFs(exporter, posts, changelog, hasChangelog); err != nil {
				return nil, err
			}
		}
	}

	siteInfo := SiteInfo{
		Title:        cfg.Title,
		Description:  cfg.Description,
		BaseURL:      cfg.BaseURL,
		Author:       cfg.Author,
		Language:     cfg.Language,
		HasChangelog: hasChangelog,
		AssetVersion: styleVersion(cfg),
		Header:       headerHTML,
		Footer:       footerHTML,
		Extra:        cfg.Extra,
	}
	generated := time.Now()
	year := generated.Year()

	// Raw Markdown is published before pages are rendered so templates can
	// link to it.
	if cfg.MarkdownEnabled() {
		if err := b.exportMarkdown(posts, changelog, hasChangelog); err != nil {
			return nil, err
		}
		llms := buildLLMS(cfg, siteInfo, posts, changelog, hasChangelog)
		if _, err := b.page("llms.txt", llmsFingerprint(cfg, siteInfo, posts, changelog, hasChangelog), func() ([]byte, error) {
			return llms, nil
		}); err != nil {
			return nil, err
		}
	}

	// Posts.
	for i, p := range posts {
		data := &PageData{
			Site:          siteInfo,
			Title:         p.Title,
			Description:   p.Description,
			CanonicalPath: p.URL,
			BodyClass:     "container-wide",
			Post:          p,
			Nav:           markNavActive(nav, p.URL),
			Year:          year,
			Generated:     generated,
		}
		if i > 0 {
			data.NextPost = posts[i-1]
		}
		if i+1 < len(posts) {
			data.PrevPost = posts[i+1]
		}
		name := p.Template
		if name == "" {
			name = "post.html"
		} else if !strings.Contains(name, ".") {
			name += ".html"
		}
		rel := strings.TrimPrefix(p.URL, "/") + "index.html"
		key := b.pageFingerprint(data)
		if _, err := b.page(rel, key, func() ([]byte, error) {
			return renderTemplate(tmpl, name, data)
		}); err != nil {
			return nil, fmt.Errorf("%s: %w", p.SourcePath, err)
		}
	}

	// Changelog page.
	if hasChangelog {
		data := &PageData{
			Site:          siteInfo,
			Title:         changelog.Title,
			Description:   changelog.Description,
			CanonicalPath: changelog.URL,
			BodyClass:     "container-wide",
			Post:          changelog,
			Nav:           markNavActive(nav, changelog.URL),
			Year:          year,
			Generated:     generated,
		}
		key := b.pageFingerprint(data)
		if _, err := b.page("changelog/index.html", key, func() ([]byte, error) {
			return renderTemplate(tmpl, "post.html", data)
		}); err != nil {
			return nil, fmt.Errorf("changelog page: %w", err)
		}
	}

	// Home pages with pagination.
	groups := paginate(posts, cfg.PerPage)
	for i, group := range groups {
		pageNum := i + 1
		pagination := Pagination{Page: pageNum, TotalPages: len(groups)}
		canonical := "/"
		rel := "index.html"
		title := ""
		if pageNum > 1 {
			canonical = fmt.Sprintf("/page/%d/", pageNum)
			rel = fmt.Sprintf("page/%d/index.html", pageNum)
			title = fmt.Sprintf("Page %d", pageNum)
		}
		if pageNum > 1 {
			pagination.HasPrev = true
			pagination.PrevURL = "/"
			if pageNum > 2 {
				pagination.PrevURL = fmt.Sprintf("/page/%d/", pageNum-1)
			}
		}
		if pageNum < len(groups) {
			pagination.HasNext = true
			pagination.NextURL = fmt.Sprintf("/page/%d/", pageNum+1)
		}
		data := &PageData{
			Site:          siteInfo,
			Title:         title,
			Description:   cfg.Description,
			CanonicalPath: canonical,
			Posts:         group,
			Tags:          tags,
			Pagination:    pagination,
			Year:          year,
			Generated:     generated,
		}
		key := b.pageFingerprint(data)
		if _, err := b.page(rel, key, func() ([]byte, error) {
			return renderTemplate(tmpl, "index.html", data)
		}); err != nil {
			return nil, fmt.Errorf("index page %d: %w", pageNum, err)
		}
	}

	// All-posts directory page at /posts/.
	listTemplate := "posts.html"
	if tmpl.Lookup(listTemplate) == nil {
		listTemplate = "index.html"
	}
	listData := &PageData{
		Site:          siteInfo,
		Title:         "Posts",
		Description:   "All posts, newest first.",
		CanonicalPath: "/posts/",
		Posts:         posts,
		Tags:          tags,
		Pagination:    Pagination{Page: 1, TotalPages: 1},
		Year:          year,
		Generated:     generated,
	}
	if _, err := b.page("posts/index.html", b.pageFingerprint(listData), func() ([]byte, error) {
		return renderTemplate(tmpl, listTemplate, listData)
	}); err != nil {
		return nil, fmt.Errorf("posts page: %w", err)
	}

	// Tag index and tag pages.
	tagIndexData := &PageData{
		Site:          siteInfo,
		Title:         "Tags",
		Description:   "All tags on " + cfg.Title,
		CanonicalPath: "/tags/",
		Tags:          tags,
		Year:          year,
		Generated:     generated,
	}
	if _, err := b.page("tags/index.html", b.pageFingerprint(tagIndexData), func() ([]byte, error) {
		return renderTemplate(tmpl, "tags.html", tagIndexData)
	}); err != nil {
		return nil, fmt.Errorf("tags page: %w", err)
	}
	for _, tag := range tags {
		var tagged []*Post
		for _, p := range posts {
			for _, pt := range p.Tags {
				if pt == tag {
					tagged = append(tagged, p)
					break
				}
			}
		}
		data := &PageData{
			Site:          siteInfo,
			Title:         "Tag: " + tag.Name,
			Description:   fmt.Sprintf("Posts tagged %q", tag.Name),
			CanonicalPath: tag.URL,
			Posts:         tagged,
			Tag:           tag,
			Tags:          tags,
			Year:          year,
			Generated:     generated,
		}
		rel := strings.TrimPrefix(tag.URL, "/") + "index.html"
		if _, err := b.page(rel, b.pageFingerprint(data), func() ([]byte, error) {
			return renderTemplate(tmpl, "tag.html", data)
		}); err != nil {
			return nil, fmt.Errorf("tag %q: %w", tag.Name, err)
		}
	}

	// Archive.
	archiveData := &PageData{
		Site:          siteInfo,
		Title:         "Archive",
		Description:   "All posts by year",
		CanonicalPath: "/archive/",
		Posts:         posts,
		Years:         groupByYear(posts),
		Year:          year,
		Generated:     generated,
	}
	if _, err := b.page("archive/index.html", b.pageFingerprint(archiveData), func() ([]byte, error) {
		return renderTemplate(tmpl, "archive.html", archiveData)
	}); err != nil {
		return nil, fmt.Errorf("archive page: %w", err)
	}

	// 404 page.
	notFoundData := &PageData{
		Site:          siteInfo,
		Title:         "Page not found",
		CanonicalPath: "/404.html",
		Year:          year,
		Generated:     generated,
	}
	if _, err := b.page("404.html", b.pageFingerprint(notFoundData), func() ([]byte, error) {
		return renderTemplate(tmpl, "404.html", notFoundData)
	}); err != nil {
		return nil, err
	}

	// Feed, sitemap and robots.
	feedKey := feedFingerprint(cfg, posts)
	if _, err := b.page("feed.xml", feedKey, func() ([]byte, error) {
		return buildFeed(cfg, siteInfo, posts, generated)
	}); err != nil {
		return nil, err
	}

	if cfg.BaseURL != "" {
		sitemapKey := sitemapFingerprint(cfg, posts, tags, len(groups), hasChangelog)
		if _, err := b.page("sitemap.xml", sitemapKey, func() ([]byte, error) {
			return buildSitemap(cfg, posts, tags, len(groups), hasChangelog, generated), nil
		}); err != nil {
			return nil, err
		}
	}
	robotsKey := hashStrings("robots", cacheVersionString(), cfg.BaseURL)
	if _, err := b.page("robots.txt", robotsKey, func() ([]byte, error) {
		return []byte(robotsTxt(cfg)), nil
	}); err != nil {
		return nil, err
	}

	// Render all queued pages. Static assets are copied last so they can
	// override generated files.
	if err := b.flushJobs(); err != nil {
		return nil, err
	}
	if err := b.copyStatic(); err != nil {
		return nil, err
	}

	if err := b.prune(); err != nil {
		return nil, err
	}
	// The cache only powers future incremental builds; failing to persist it
	// must not fail an otherwise successful build.
	if err := b.saveCache(); err != nil {
		log.Printf("warning: %v", err)
	}

	return &Result{
		Posts:     len(posts),
		Pages:     b.pages,
		PDFs:      b.pdfCount,
		Markdowns: b.markdowns,
		Cached:    b.cached,
		Removed:   b.removed,
		Written:   b.written,
		OutputDir: out,
		Duration:  time.Since(start),
	}, nil
}

func cacheVersionString() string {
	return fmt.Sprintf("%d", cacheVersion)
}

// styleVersion fingerprints style.css so the stylesheet URL changes whenever
// the CSS changes, avoiding stale copies on mobile browsers and CDNs.
func styleVersion(cfg *Config) string {
	var parts [][]byte
	if cfg.ThemePath() == "" {
		if data, err := embeddedTheme.ReadFile("theme/static/style.css"); err == nil {
			parts = append(parts, data)
		}
	} else if data, err := os.ReadFile(filepath.Join(cfg.ThemePath(), "static", "style.css")); err == nil {
		parts = append(parts, data)
	}
	if data, err := os.ReadFile(filepath.Join(cfg.StaticPath(), "style.css")); err == nil {
		parts = append(parts, data)
	}
	if len(parts) == 0 {
		return ""
	}
	return hashBytes(parts...)[:12]
}

func loadTemplates(cfg *Config) (*template.Template, error) {
	funcs := template.FuncMap{
		"safe":  func(s string) template.HTML { return template.HTML(s) },
		"join":  strings.Join,
		"lower": strings.ToLower,
	}
	t := template.New("").Funcs(funcs)

	themePath := cfg.ThemePath()
	if themePath == "" {
		return t.ParseFS(embeddedTheme, "theme/*.html")
	}
	info, err := os.Stat(themePath)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("theme directory not found: %s", themePath)
	}
	files, err := filepath.Glob(filepath.Join(themePath, "*.html"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("theme %s contains no *.html templates", themePath)
	}
	return t.ParseFiles(files...)
}

func renderTemplate(t *template.Template, name string, data *PageData) ([]byte, error) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		return nil, fmt.Errorf("render template %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

func writeOutput(root, rel string, data []byte) error {
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func paginate(posts []*Post, perPage int) [][]*Post {
	if len(posts) == 0 {
		return [][]*Post{{}}
	}
	if perPage <= 0 {
		perPage = len(posts)
	}
	var groups [][]*Post
	for i := 0; i < len(posts); i += perPage {
		end := i + perPage
		if end > len(posts) {
			end = len(posts)
		}
		groups = append(groups, posts[i:end])
	}
	return groups
}

func groupByYear(posts []*Post) []YearGroup {
	var years []YearGroup
	index := make(map[int]int)
	for _, p := range posts {
		y := p.Date.Year()
		if p.Date.IsZero() {
			y = 0
		}
		pos, ok := index[y]
		if !ok {
			pos = len(years)
			index[y] = pos
			years = append(years, YearGroup{Year: y})
		}
		years[pos].Posts = append(years[pos].Posts, p)
	}
	return years
}

func robotsTxt(cfg *Config) string {
	var b strings.Builder
	b.WriteString("User-agent: *\nAllow: /\n")
	if cfg.BaseURL != "" {
		b.WriteString("\nSitemap: ")
		b.WriteString(cfg.BaseURLPath("/sitemap.xml"))
		b.WriteString("\n")
	}
	return b.String()
}

func (b *builder) copyStatic() error {
	cfg := b.cfg
	themePath := cfg.ThemePath()
	if themePath == "" {
		if err := b.copyEmbeddedStatic(); err != nil {
			return err
		}
	} else if info, err := os.Stat(filepath.Join(themePath, "static")); err == nil && info.IsDir() {
		if err := b.copyTree(filepath.Join(themePath, "static"), "static"); err != nil {
			return err
		}
	}
	if info, err := os.Stat(cfg.StaticPath()); err == nil && info.IsDir() {
		if err := b.copyTree(cfg.StaticPath(), ""); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) copyEmbeddedStatic() error {
	return fs.WalkDir(embeddedTheme, "theme/static", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := embeddedTheme.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("theme", path)
		if err != nil {
			return err
		}
		_, err = b.asset(filepath.ToSlash(rel), data)
		return err
	})
}

func (b *builder) copyTree(src, prefix string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch d.Name() {
		case ".gitkeep", ".DS_Store":
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if prefix != "" {
			rel = filepath.Join(prefix, rel)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = b.asset(filepath.ToSlash(rel), data)
		return err
	})
}

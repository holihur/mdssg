package site

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseFrontMatter(t *testing.T) {
	src := `---
title: "Hello: world"
date: 2024-01-02
tags: [go, "static site"]
draft: true
description: 'A test'
slug: custom-slug
toc: false
extra: value
---

# Body
`
	fm, body, err := parseFrontMatter(src, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Title != "Hello: world" {
		t.Errorf("title = %q", fm.Title)
	}
	if fm.Date.Format("2006-01-02") != "2024-01-02" {
		t.Errorf("date = %v", fm.Date)
	}
	if len(fm.Tags) != 2 || fm.Tags[0] != "go" || fm.Tags[1] != "static site" {
		t.Errorf("tags = %v", fm.Tags)
	}
	if !fm.Draft || fm.Description != "A test" || fm.Slug != "custom-slug" {
		t.Errorf("unexpected metadata: %+v", fm)
	}
	if fm.TOC == nil || *fm.TOC {
		t.Errorf("toc = %v, want false", fm.TOC)
	}
	if fm.Extra["extra"] != "value" {
		t.Errorf("extra = %v", fm.Extra)
	}
	if !strings.HasPrefix(body, "\n# Body") {
		t.Errorf("body = %q", body)
	}
}

func TestParseFrontMatterBlockList(t *testing.T) {
	src := `---
title: Post
tags:
  - go
  - web
---
Body
`
	fm, _, err := parseFrontMatter(src, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if len(fm.Tags) != 2 || fm.Tags[0] != "go" || fm.Tags[1] != "web" {
		t.Errorf("tags = %v", fm.Tags)
	}
}

func TestParseFrontMatterAbsent(t *testing.T) {
	fm, body, err := parseFrontMatter("# Just Markdown\n", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Title != "" || body != "# Just Markdown\n" {
		t.Errorf("unexpected result: %+v %q", fm, body)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello, World!":  "hello-world",
		"  Go   Static ": "go-static",
		"中文 标题":          "中文-标题",
		"already-slug":   "already-slug",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildSite(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{
  "title": "Test Site",
  "description": "Site description",
  "baseURL": "https://example.com",
  "author": "Tester",
  "perPage": 1
}`)
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), `---
title: Hello
date: 2024-01-02
tags: [go, web]
---

# Hello

This is **bold** and `+"`code`"+`.

## Details

More text.
`)
	writeTestFile(t, filepath.Join(dir, "content", "second.md"), `---
title: Second
date: 2023-05-01
tags: [go]
---
Second body.
`)
	writeTestFile(t, filepath.Join(dir, "content", "draft.md"), `---
title: Draft
date: 2024-02-02
draft: true
---
Not published.
`)
	writeTestFile(t, filepath.Join(dir, "static", "extra.txt"), "asset")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := BuildSite(cfg, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Posts != 2 {
		t.Fatalf("posts = %d, want 2 (draft excluded)", res.Posts)
	}
	out := cfg.OutputPath()

	expectFile := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
		return string(data)
	}

	index := expectFile("index.html")
	for _, want := range []string{"Test Site", "Hello", "Page 1 / 2", "/page/2/", `data-theme-value="dark"`} {
		if !strings.Contains(index, want) {
			t.Errorf("index.html missing %q", want)
		}
	}
	if strings.Contains(index, "Draft") {
		t.Error("index.html should not contain draft post")
	}
	expectFile("page/2/index.html")

	post := expectFile("posts/hello/index.html")
	for _, want := range []string{
		`<h1 id="hello">`,
		"<strong>bold</strong>",
		"<code>code</code>",
		`class="toc"`,
		`href="#details"`,
		`id="details"`,
		"/tags/go/",
		"1 min read",
		"style.css?v=",
	} {
		if !strings.Contains(post, want) {
			t.Errorf("post page missing %q", want)
		}
	}

	postsPage := expectFile("posts/index.html")
	for _, want := range []string{"Hello", "Second", "All posts, newest first."} {
		if !strings.Contains(postsPage, want) {
			t.Errorf("posts/index.html missing %q", want)
		}
	}

	expectFile("tags/index.html")
	expectFile("tags/go/index.html")
	expectFile("tags/web/index.html")
	expectFile("archive/index.html")
	expectFile("404.html")
	expectFile("robots.txt")
	expectFile("sitemap.xml")
	expectFile("static/style.css")
	if got := expectFile("extra.txt"); got != "asset" {
		t.Errorf("static asset = %q", got)
	}

	feed := expectFile("feed.xml")
	var parsed struct {
		Channel struct {
			Title string `xml:"title"`
			Items []struct {
				Title string `xml:"title"`
				Link  string `xml:"link"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal([]byte(feed), &parsed); err != nil {
		t.Fatalf("feed is not valid XML: %v", err)
	}
	if parsed.Channel.Title != "Test Site" || len(parsed.Channel.Items) != 2 {
		t.Errorf("unexpected feed: %+v", parsed.Channel)
	}
	if parsed.Channel.Items[0].Link != "https://example.com/posts/hello/" {
		t.Errorf("feed link = %q", parsed.Channel.Items[0].Link)
	}

	sitemap := expectFile("sitemap.xml")
	for _, want := range []string{"https://example.com/posts/", "https://example.com/posts/hello/"} {
		if !strings.Contains(sitemap, want) {
			t.Errorf("sitemap missing %q", want)
		}
	}

	// Drafts can be included explicitly.
	res, err = BuildSite(cfg, BuildOptions{Drafts: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Posts != 3 {
		t.Fatalf("drafts build posts = %d, want 3", res.Posts)
	}
}

func TestBuildSiteKeepsThemeOverride(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Custom","themeDir":"theme"}`)
	writeTestFile(t, filepath.Join(dir, "content", "p.md"), "---\ntitle: P\n---\nBody\n")
	writeTestFile(t, filepath.Join(dir, "theme", "layout.html"), `{{define "header"}}<html><body>{{end}}{{define "footer"}}</body></html>{{end}}{{define "postlist"}}{{range .Posts}}{{.Title}}{{end}}{{end}}{{define "pagination"}}{{end}}`)
	writeTestFile(t, filepath.Join(dir, "theme", "index.html"), `{{template "header" .}}INDEX{{template "footer" .}}`)
	writeTestFile(t, filepath.Join(dir, "theme", "post.html"), `{{template "header" .}}POST {{.Post.Content}}{{template "footer" .}}`)
	writeTestFile(t, filepath.Join(dir, "theme", "tag.html"), `{{template "header" .}}TAG{{template "footer" .}}`)
	writeTestFile(t, filepath.Join(dir, "theme", "tags.html"), `{{template "header" .}}TAGS{{template "footer" .}}`)
	writeTestFile(t, filepath.Join(dir, "theme", "archive.html"), `{{template "header" .}}ARCHIVE{{template "footer" .}}`)
	writeTestFile(t, filepath.Join(dir, "theme", "404.html"), `{{template "header" .}}404{{template "footer" .}}`)

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "INDEX") {
		t.Errorf("custom theme not used: %q", data)
	}
}

func TestInjectReload(t *testing.T) {
	out := string(injectReload([]byte("<html><body>hi</body></html>")))
	if !strings.Contains(out, "hi") || !strings.Contains(out, reloadScript) {
		t.Errorf("reload script not injected: %q", out)
	}
	if strings.Index(out, reloadScript) > strings.Index(out, "</body>") {
		t.Error("reload script must be injected before </body>")
	}
}

func TestWantsHTML(t *testing.T) {
	cases := map[string]bool{
		"/":              true,
		"/nope/":         true,
		"/posts/x/":      true,
		"/404.html":      true,
		"/static/x.css":  false,
		"/img/photo.png": false,
	}
	for in, want := range cases {
		if got := wantsHTML(in); got != want {
			t.Errorf("wantsHTML(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestTOCCanBeDisabled(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"TOC","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "content", "p.md"), `---
title: P
toc: false
---
## Section

Body.
`)
	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "p", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), `class="toc"`) {
		t.Error("toc should be disabled by front matter")
	}
	if !strings.Contains(string(page), `id="section"`) {
		t.Error("heading anchor should still be generated")
	}
}

func TestMermaidRendering(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Mermaid","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "content", "diagram.md"), "---\ntitle: Diagram\n---\n\n## Chart\n\n```mermaid\ngraph TD\n  A[Start] --> B[End]\n```\n")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "diagram", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{
		`<figure class="mermaid-diagram">`,
		`<svg`,
		`<rect`,
		`<polygon`,
		`>Start</text>`,
		`>End</text>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("server-rendered diagram missing %q", want)
		}
	}
	for _, unwanted := range []string{
		`<pre class="mermaid">`,
		"mermaid.min.js",
		"cdn.jsdelivr",
		"data-mermaid-src",
	} {
		if strings.Contains(html, unwanted) {
			t.Errorf("diagram page should not contain %q", unwanted)
		}
	}
	if _, err := os.Stat(filepath.Join(cfg.OutputPath(), "static", "mermaid.min.js")); !os.IsNotExist(err) {
		t.Errorf("javascript Mermaid bundle should not be emitted: %v", err)
	}

	writeTestFile(t, siteJSON, `{"title":"Mermaid","baseURL":"","mermaid":false}`)
	cfg, err = LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err = os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "diagram", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html = string(page)
	if strings.Contains(html, `class="mermaid-diagram"`) {
		t.Error("diagram should not render when disabled")
	}
	if !strings.Contains(html, `<pre class="mermaid-source"><code class="language-mermaid">graph TD`) {
		t.Error("disabled diagrams should fall back to a code block")
	}
}

func TestMermaidUnsupportedFailsBuild(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Mermaid","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "content", "pie.md"), "---\ntitle: Pie\n---\n\n```mermaid\nunknownDiagram\n  A --> B\n```\n")
	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildSite(cfg, BuildOptions{})
	if err == nil || !strings.Contains(err.Error(), "unsupported Mermaid diagram type") {
		t.Fatalf("unsupported Mermaid should fail the build with a diagnostic, got %v", err)
	}
}

func TestPostOrdering(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Order","baseURL":"","perPage":10}`)
	writeTestFile(t, filepath.Join(dir, "content", "old.md"), "---\ntitle: Oldest\ndate: 2024-01-01\n---\nOld\n")
	writeTestFile(t, filepath.Join(dir, "content", "new.md"), "---\ntitle: Newest\ndate: 2024-03-01\n---\nNew\n")
	writeTestFile(t, filepath.Join(dir, "content", "mid.md"), "---\ntitle: Middle\ndate: 2024-02-01\n---\nMid\n")
	writeTestFile(t, filepath.Join(dir, "content", "undated.md"), "---\ntitle: Undated\n---\nNo date\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}

	want := []string{"Newest", "Middle", "Oldest", "Undated"}
	for _, file := range []string{"index.html", "posts/index.html"} {
		page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), filepath.FromSlash(file)))
		if err != nil {
			t.Fatal(err)
		}
		last := -1
		for _, title := range want {
			pos := strings.Index(string(page), title)
			if pos < 0 {
				t.Fatalf("%s missing %q", file, title)
			}
			if pos <= last {
				t.Errorf("%s is out of order at %q", file, title)
			}
			last = pos
		}
	}
}

func TestListSummaryUsesFrontMatter(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Summary","baseURL":"","perPage":10}`)
	writeTestFile(t, filepath.Join(dir, "content", "custom.md"), `---
title: Custom
description: A hand-written summary.
---
Body text that should not appear in the summary.
`)
	writeTestFile(t, filepath.Join(dir, "content", "auto.md"), `---
title: Auto
---
Auto excerpt from the body.
`)

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if !strings.Contains(html, "A hand-written summary.") {
		t.Error("list summary should come from the front matter description")
	}
	if strings.Contains(html, "Body text that should not appear") {
		t.Error("body should not be summarized when description is set")
	}
	if !strings.Contains(html, "Auto excerpt from the body.") {
		t.Error("list summary should fall back to a body excerpt")
	}
}

func TestIncrementalBuild(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Incremental","baseURL":"https://example.com","pdf":false}`)
	content := func(title, date, body string) string {
		return "---\ntitle: " + title + "\ndate: " + date + "\n---\n\n" + body + "\n"
	}
	aPath := filepath.Join(dir, "content", "a.md")
	bPath := filepath.Join(dir, "content", "b.md")
	writeTestFile(t, aPath, content("A", "2024-01-02", "Alpha body."))
	writeTestFile(t, bPath, content("B", "2024-01-01", "Beta body."))

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	first, err := BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if first.Pages == 0 {
		t.Fatal("first incremental build should generate pages")
	}

	// Nothing changed: every output should come from the cache.
	second, err := BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if second.Pages != 0 {
		t.Errorf("unchanged rebuild rendered %d page(s), want 0", second.Pages)
	}
	if second.Written != 0 {
		t.Errorf("unchanged rebuild wrote %d file(s), want 0", second.Written)
	}
	if second.Cached == 0 {
		t.Error("unchanged rebuild should report cached pages")
	}

	// Editing one post regenerates its page and the pages that list it, but
	// not the whole site.
	writeTestFile(t, bPath, content("B", "2024-01-01", "Beta body updated."))
	third, err := BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if third.Pages == 0 || third.Pages >= first.Pages {
		t.Errorf("changed rebuild rendered %d page(s), want 1..%d", third.Pages, first.Pages-1)
	}
	bPage, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "b", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bPage), "Beta body updated") {
		t.Error("changed post page was not regenerated")
	}
	bMarkdown, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "b.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bMarkdown), "Beta body updated") {
		t.Error("changed raw Markdown was not regenerated")
	}

	// Deleting a post prunes its stale output.
	if err := os.Remove(bPath); err != nil {
		t.Fatal(err)
	}
	fourth, err := BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if fourth.Removed == 0 {
		t.Error("deleting a post should remove stale outputs")
	}
	if _, err := os.Stat(filepath.Join(cfg.OutputPath(), "posts", "b", "index.html")); !os.IsNotExist(err) {
		t.Errorf("stale post page should be removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.OutputPath(), "posts", "b.md")); !os.IsNotExist(err) {
		t.Errorf("stale raw Markdown should be removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.OutputPath(), "posts", "a", "index.html")); err != nil {
		t.Errorf("untouched post page disappeared: %v", err)
	}
}

func TestIncrementalBuildUsesParseCache(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Cache","baseURL":"","pdf":false}`)
	writeTestFile(t, filepath.Join(dir, "content", "a.md"), "---\ntitle: A\n---\nBody.\n")
	writeTestFile(t, filepath.Join(dir, "content", "b.md"), "---\ntitle: B\n---\nBody.\n")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	cache := make(map[string]*Post)
	if _, err := BuildSite(cfg, BuildOptions{Incremental: true, parseCache: cache}); err != nil {
		t.Fatal(err)
	}
	if len(cache) != 2 {
		t.Fatalf("parse cache size = %d, want 2", len(cache))
	}

	if err := os.Remove(filepath.Join(dir, "content", "a.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{Incremental: true, parseCache: cache}); err != nil {
		t.Fatal(err)
	}
	if len(cache) != 1 {
		t.Errorf("parse cache size after deletion = %d, want 1", len(cache))
	}
}

func TestIncrementalBuildInvalidatesAssetsAndConfig(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Assets","baseURL":"","pdf":false}`)
	writeTestFile(t, filepath.Join(dir, "content", "a.md"), "---\ntitle: A\n---\nBody.\n")
	assetPath := filepath.Join(dir, "static", "extra.txt")
	writeTestFile(t, assetPath, "one")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{Incremental: true}); err != nil {
		t.Fatal(err)
	}

	// Changing a static file rewrites only that asset.
	writeTestFile(t, assetPath, "two")
	res, err := BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Pages != 0 || res.Written != 1 {
		t.Errorf("asset change: pages = %d, written = %d, want 0 and 1", res.Pages, res.Written)
	}

	// Deleting the asset prunes it from the output.
	if err := os.Remove(assetPath); err != nil {
		t.Fatal(err)
	}
	res, err = BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Removed != 1 {
		t.Errorf("removed = %d, want 1", res.Removed)
	}
	if _, err := os.Stat(filepath.Join(cfg.OutputPath(), "extra.txt")); !os.IsNotExist(err) {
		t.Errorf("stale asset should be removed: %v", err)
	}

	// Changing site metadata invalidates every page.
	writeTestFile(t, siteJSON, `{"title":"Assets renamed","baseURL":"","pdf":false}`)
	cfg, err = LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	res, err = BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Pages == 0 {
		t.Error("config change should regenerate pages")
	}
}

func TestMarkdownOutput(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Raw","baseURL":"","pdf":false}`)
	source := "---\ntitle: Hello\ntags: [go]\n---\n\n# Hello\n\nRaw **Markdown** body.\n"
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), source)
	changelog := "# Changelog\n\n## 0.1.0\n\n- First release.\n"
	writeTestFile(t, filepath.Join(dir, "CHANGELOG.md"), changelog)

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	res, err := BuildSite(cfg, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Markdowns != 2 {
		t.Errorf("Markdowns = %d, want 2", res.Markdowns)
	}

	for rel, want := range map[string]string{
		"posts/hello.md": source,
		"changelog.md":   changelog,
	} {
		data, err := os.ReadFile(filepath.Join(cfg.OutputPath(), filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != want {
			t.Errorf("%s does not match the source Markdown", rel)
		}
	}

	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "hello", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<link rel="alternate" type="text/markdown" href="/posts/hello.md">`,
		`href="/posts/hello.md"`,
		"Raw Markdown",
	} {
		if !strings.Contains(string(page), want) {
			t.Errorf("post page missing %q", want)
		}
	}

	llms, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Raw",
		"- [Hello](/posts/hello.md)",
		"- [Changelog](/changelog.md)",
	} {
		if !strings.Contains(string(llms), want) {
			t.Errorf("llms.txt missing %q", want)
		}
	}

	// Disabling the option removes the raw files, the llms index and the links.
	writeTestFile(t, siteJSON, `{"title":"Raw","baseURL":"","pdf":false,"markdown":false}`)
	cfg, err = LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"posts/hello.md", "changelog.md", "llms.txt"} {
		if _, err := os.Stat(filepath.Join(cfg.OutputPath(), filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s should not exist when markdown is disabled: %v", rel, err)
		}
	}
	page, err = os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "hello", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "text/markdown") || strings.Contains(string(page), "/posts/hello.md") {
		t.Error("post page should not link to Markdown when disabled")
	}
}

func TestHeaderFooterMarkdown(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Snippets","baseURL":"","pdf":false}`)
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), "---\ntitle: Hello\n---\n\nBody.\n")
	headerPath := filepath.Join(dir, "header.md")
	footerPath := filepath.Join(dir, "footer.md")
	writeTestFile(t, headerPath, "**Global** header.\n")
	writeTestFile(t, footerPath, "[Footer link](/about/)\n")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{Incremental: true}); err != nil {
		t.Fatal(err)
	}
	check := func(rel, header, footer string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(cfg.OutputPath(), filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		html := string(data)
		hPos := strings.Index(html, `class="site-header-content"`)
		fPos := strings.Index(html, `class="site-footer-content"`)
		if hPos < 0 || !strings.Contains(html, header) {
			t.Errorf("%s is missing the rendered header snippet", rel)
		}
		if fPos < 0 || !strings.Contains(html, footer) {
			t.Errorf("%s is missing the rendered footer snippet", rel)
		}
		if hPos > fPos {
			t.Errorf("%s renders header after footer", rel)
		}
	}
	check("index.html", "<strong>Global</strong> header.", `<a href="/about/">Footer link</a>`)
	check("posts/hello/index.html", "<strong>Global</strong> header.", `<a href="/about/">Footer link</a>`)

	// Editing a snippet invalidates pages in an incremental build.
	writeTestFile(t, headerPath, "**Updated** header.\n")
	res, err := BuildSite(cfg, BuildOptions{Incremental: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Pages == 0 {
		t.Error("snippet change should regenerate pages")
	}
	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "<strong>Updated</strong> header.") {
		t.Error("updated header snippet was not rendered")
	}

	// "-" disables a snippet via config even when the file exists.
	writeTestFile(t, siteJSON, `{"title":"Snippets","baseURL":"","pdf":false,"headerFile":"-","footerFile":"-"}`)
	cfg, err = LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err = os.ReadFile(filepath.Join(cfg.OutputPath(), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "site-header-content") || strings.Contains(string(page), "site-footer-content") {
		t.Error("disabled snippets should not be rendered")
	}
}

func TestChangelogPage(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Docs","baseURL":"https://example.com"}`)
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), "---\ntitle: Hello\n---\nBody\n")
	writeTestFile(t, filepath.Join(dir, "CHANGELOG.md"), "# Changelog\n\n## 0.1.0\n\n### Added\n\n- first feature\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}

	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "changelog", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{
		"<h1>Changelog</h1>",
		`href="#0-1-0"`,
		"first feature",
		`href="/changelog/"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("changelog page missing %q", want)
		}
	}
	if strings.Count(html, "<h1>Changelog</h1>") != 1 {
		t.Error("changelog title should not be duplicated")
	}

	index, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `href="/changelog/"`) {
		t.Error("navigation should link to the changelog")
	}

	sitemap, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sitemap), "https://example.com/changelog/") {
		t.Error("sitemap should include the changelog")
	}
}

func TestPDFExport(t *testing.T) {
	font := "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
	if _, err := os.Stat(font); err != nil {
		t.Skip("DejaVu test font not available")
	}
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Docs","baseURL":"","pdfFont":"`+font+`"}`)
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), "---\ntitle: Hello\n---\n\n# Hello\n\nPDF body.\n")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	res, err := BuildSite(cfg, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.PDFs != 1 {
		t.Fatalf("PDFs = %d, want 1", res.PDFs)
	}

	pdfPath := filepath.Join(cfg.OutputPath(), "pdf", "hello.pdf")
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "%PDF-1.4") {
		t.Error("invalid PDF header")
	}
	if len(data) < 1000 {
		t.Errorf("PDF too small: %d bytes", len(data))
	}

	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "hello", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `href="/pdf/hello.pdf"`) {
		t.Error("post page is missing the PDF download link")
	}

	// Disabling PDF removes both the file and the link.
	writeTestFile(t, siteJSON, `{"title":"Docs","baseURL":"","pdf":false}`)
	cfg, err = LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	res, err = BuildSite(cfg, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.PDFs != 0 {
		t.Errorf("PDFs = %d, want 0 when disabled", res.PDFs)
	}
	if _, err := os.Stat(pdfPath); !os.IsNotExist(err) {
		t.Errorf("PDF should not exist when disabled: %v", err)
	}
	page, err = os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "hello", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), `href="/pdf/hello.pdf"`) {
		t.Error("PDF link should be absent when disabled")
	}
}

func TestParallelPageRenderingDeterministic(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{
  "title": "Parallel Site",
  "baseURL": "https://example.com",
  "outputDir": "out-a",
  "perPage": 2
}`)
	for i, title := range []string{"One", "Two", "Three", "Four"} {
		writeTestFile(t, filepath.Join(dir, "content", strings.ToLower(title)+".md"),
			"---\ntitle: "+title+"\ndate: 2024-01-0"+string(rune('1'+i))+"\n---\n\n# "+title+"\n")
	}
	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{Jobs: 1}); err != nil {
		t.Fatal(err)
	}
	cfg.OutputDir = "out-b"
	if _, err := BuildSite(cfg, BuildOptions{Jobs: 4}); err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(dir, "out-a"), filepath.Join(dir, "out-b")
	var files []string
	if err := filepath.WalkDir(a, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(a, path)
			files = append(files, rel)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, rel := range files {
		if rel == "feed.xml" || strings.HasPrefix(rel, "pdf/") {
			// Feed/PDF carry wall-clock creation timestamps.
			continue
		}
		da, err := os.ReadFile(filepath.Join(a, rel))
		if err != nil {
			t.Fatal(err)
		}
		db, err := os.ReadFile(filepath.Join(b, rel))
		if err != nil {
			t.Fatalf("parallel build missing %s: %v", rel, err)
		}
		if string(da) != string(db) {
			t.Fatalf("parallel output differs for %s", rel)
		}
	}
}

func TestNestedContentDirectories(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{
  "title": "Nested",
  "baseURL": "https://example.com",
  "perPage": 10
}`)
	writeTestFile(t, filepath.Join(dir, "content", "guides", "getting-started.md"), `---
title: Getting Started
date: 2024-01-02
---
# Start
`)
	writeTestFile(t, filepath.Join(dir, "content", "guides", "index.md"), `---
title: Guides
date: 2024-01-01
---
# Guides
`)
	writeTestFile(t, filepath.Join(dir, "content", "notes", "deep", "post.md"), `---
title: Deep Post
date: 2024-01-03
---
# Deep
`)
	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := BuildSite(cfg, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Posts != 3 {
		t.Fatalf("posts = %d, want 3", res.Posts)
	}
	out := cfg.OutputPath()
	for _, rel := range []string{
		"posts/guides/getting-started/index.html",
		"posts/guides/index.html",
		"posts/notes/deep/post/index.html",
		"posts/guides/getting-started.md",
		"posts/guides.md",
		"posts/notes/deep/post.md",
		"pdf/guides/getting-started.pdf",
		"pdf/guides.pdf",
		"pdf/notes/deep/post.pdf",
	} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing nested output %s: %v", rel, err)
		}
	}
	page, err := os.ReadFile(filepath.Join(out, "posts", "guides", "getting-started", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/posts/guides/getting-started/", "/pdf/guides/getting-started.pdf", "/posts/guides/getting-started.md"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("nested page missing %q", want)
		}
	}
}

func TestSiteNavTreeFromContent(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Nav","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), "---\ntitle: Hello\n---\n\n## Intro\n\nBody.\n")
	writeTestFile(t, filepath.Join(dir, "content", "guides", "index.md"), "---\ntitle: Guides\n---\n\n## Overview\n\nBody.\n")
	writeTestFile(t, filepath.Join(dir, "content", "guides", "start.md"), "---\ntitle: Getting Started\n---\n\n## Step\n\nBody.\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "guides", "start", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, want := range []string{
		`class="site-nav"`,
		`class="nav-tree"`,
		`href="/posts/guides/"`,
		`href="/posts/guides/start/" aria-current="page"`,
		`class="trail"`,
		"Getting Started",
		`class="toc"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("post page missing %q", want)
		}
	}
	if !strings.Contains(page, `href="/posts/guides/start/" aria-current="page"`) {
		t.Errorf("active tree node missing aria-current")
	}
}

func TestSideNavOverridesGeneratedTree(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Side","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "side.md"), "- Support\n  - [Contact](/posts/contact/)\n- [Hello](/posts/hello/)\n")
	writeTestFile(t, filepath.Join(dir, "content", "hello.md"), "---\ntitle: Hello\n---\n\n## Intro\n\nBody.\n")
	writeTestFile(t, filepath.Join(dir, "content", "contact.md"), "---\ntitle: Contact Page\n---\n\n## Reach\n\nBody.\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "hello", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, want := range []string{
		"Support",
		`href="/posts/contact/">Contact</a>`,
		`href="/posts/hello/" aria-current="page">Hello</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("sidebar missing %q", want)
		}
	}
}

func TestMobileHeadAndStyles(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Mobile","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "content", "p.md"), "---\ntitle: P\n---\n\n## Section\n\nBody.\n")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "p", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`content="width=device-width, initial-scale=1, viewport-fit=cover"`,
		`name="theme-color"`,
		`class="nav-home"`,
		`class="footer-credit"`,
		`class="post-actions"`,
		`class="post-actions-menu"`,
	} {
		if !strings.Contains(string(page), want) {
			t.Errorf("page missing %q", want)
		}
	}

	css, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "static", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"safe-area-inset-left",
		"min-height: 2.75rem",
		"max-width: 640px",
		"@media (hover: none)",
		".post-actions-menu",
		".credit-built",
	} {
		if !strings.Contains(string(css), want) {
			t.Errorf("style.css missing %q", want)
		}
	}
}

func TestInvalidMermaidFailsBuild(t *testing.T) {
	dir := t.TempDir()
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Invalid Mermaid","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "content", "bad.md"), "---\ntitle: Bad\n---\n\n```mermaid\nsequenceDiagram\n  !!! garbage\n```\n")
	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err == nil || !(strings.Contains(err.Error(), "inherited") || strings.Contains(err.Error(), "invalid syntax") || strings.Contains(err.Error(), "unrecognised")) {
		t.Fatalf("invalid Mermaid should fail the build with a diagnostic, got %v", err)
	}
}

func TestSearchPageAndDocChrome(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Docs","language":"zh-CN","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "side.md"), "- 入门\n  - [概览](/posts/docs/)\n  - [安装](/posts/docs/install/)\n")
	writeTestFile(t, filepath.Join(dir, "content", "docs", "index.md"), "---\ntitle: 概览\n---\n\n## 介绍\n\n正文。\n")
	writeTestFile(t, filepath.Join(dir, "content", "docs", "install.md"), "---\ntitle: 安装\n---\n\n## 步骤\n\n正文。\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"pages"`, `"title":"概览"`, `"url":"/posts/docs/"`} {
		if !strings.Contains(string(index), want) {
			t.Errorf("search.json missing %q", want)
		}
	}
	searchPage, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "search", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(searchPage), `id="search-input"`) {
		t.Error("search page missing input")
	}

	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "docs", "install", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{
		`class="breadcrumbs"`,
		`class="post-mobile-bar"`,
		`class="mobile-nav"`,
		`href="/posts/docs/install/" aria-current="page"`,
		`href="/posts/docs/"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("post page missing %q", want)
		}
	}
	// Prev/next follow the side.md order, not the date order.
	if !strings.Contains(html, `class="prev" href="/posts/docs/"`) {
		t.Error("previous doc should come from navigation order")
	}
}

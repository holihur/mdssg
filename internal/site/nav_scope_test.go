package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScopeNav(t *testing.T) {
	items := []*NavItem{
		{Title: "Docs", Children: []*NavItem{
			{Title: "Docs Home", URL: "/posts/docs/"},
		}},
		{Title: "Column", Children: []*NavItem{
			{Title: "Column Home", URL: "/posts/column/"},
			{Title: "Nested", Children: []*NavItem{{Title: "Deep", URL: "/posts/column/deep/"}}},
		}},
		{Title: "Standalone", URL: "/posts/standalone/"},
	}

	scoped, title := scopeNav(items, "/posts/column/deep/")
	if title != "Column" || len(scoped) != 1 || scoped[0].Title != "Column" {
		t.Fatalf("column scope = %q, %+v; want Column only", title, scoped)
	}

	scoped, title = scopeNav(items, "/posts/standalone/")
	if title != "" || len(scoped) != len(items) {
		t.Fatalf("standalone post should keep the full tree, got title %q, %d items", title, len(scoped))
	}

	scoped, title = scopeNav(items, "/unknown/")
	if title != "" || len(scoped) != len(items) {
		t.Fatalf("unknown page should keep the full tree, got title %q, %d items", title, len(scoped))
	}
}

func TestPostSidebarIsScopedToColumn(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Nav","baseURL":""}`)
	writeTestFile(t, filepath.Join(dir, "side.md"), `- 文档
  - [文档首页](/posts/docs/)
- 琥珀书
  - [栏目介绍](/posts/column/)
`)
	writeTestFile(t, filepath.Join(dir, "content", "docs", "index.md"), "---\ntitle: Docs\n---\n\nDocs body.\n")
	writeTestFile(t, filepath.Join(dir, "content", "column", "index.md"), "---\ntitle: Column\n---\n\nColumn body.\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	column, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "column", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(column)
	sidebar := sidebarHTML(page)
	if !strings.Contains(sidebar, `class="nav-group">琥珀书</summary>`) {
		t.Error("column page should show its own sidebar group")
	}
	if strings.Contains(sidebar, `href="/posts/docs/"`) {
		t.Error("column page sidebar must not link to another column")
	}
	if strings.Contains(sidebar, "全部页面") {
		t.Error("scoped sidebar should use the column title, not the all-pages label")
	}

	docs, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "docs", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	sidebar = sidebarHTML(string(docs))
	if !strings.Contains(sidebar, `href="/posts/docs/"`) {
		t.Error("docs page should keep its own sidebar")
	}
	if strings.Contains(sidebar, `href="/posts/column/"`) {
		t.Error("docs page sidebar must not link to another column")
	}
}

func sidebarHTML(page string) string {
	start := strings.Index(page, `<nav class="site-nav"`)
	if start < 0 {
		return ""
	}
	end := strings.Index(page[start:], `</nav>`)
	if end < 0 {
		return page[start:]
	}
	return page[start : start+end]
}

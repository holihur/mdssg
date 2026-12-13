package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedThemePartialOverride(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{
  "title": "Theme",
  "baseURL": "",
  "theme": "terminal",
  "themesDir": "themes"
}`)
	writeTestFile(t, filepath.Join(dir, "themes", "terminal", "theme.json"), `{
  "name": "Terminal",
  "version": "1.2.3",
  "author": "Tester",
  "config": {"accent": "green"}
}`)
	writeTestFile(t, filepath.Join(dir, "themes", "terminal", "post.html"),
		`{{template "header" .}}POST-OVERRIDE name={{.Site.Theme.Name}} version={{.Site.Theme.Version}} accent={{index .Site.Theme.Config "accent"}}{{template "footer" .}}`)
	writeTestFile(t, filepath.Join(dir, "themes", "terminal", "static", "style.css"), `.theme-marker { color: green; }`)
	writeTestFile(t, filepath.Join(dir, "content", "p.md"), "---\ntitle: P\n---\n\nBody.\n")

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.ThemePath(), filepath.Join(dir, "themes", "terminal"); got != want {
		t.Fatalf("ThemePath = %q, want %q", got, want)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}

	post, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "p", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"POST-OVERRIDE", "name=Terminal", "version=1.2.3", "accent=green"} {
		if !strings.Contains(string(post), want) {
			t.Errorf("post missing %q", want)
		}
	}

	// index.html is not overridden by the theme and should fall back to the
	// embedded template.
	index, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), "Theme") {
		t.Error("embedded index fallback was not used")
	}
	if strings.Contains(string(index), "POST-OVERRIDE") {
		t.Error("post override leaked into the index")
	}

	style, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "static", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(style), ".theme-marker") {
		t.Error("theme static asset was not copied")
	}
}

func TestThemeValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "site.json")

	writeTestFile(t, path, `{"title":"T","theme":"one","themeDir":"theme"}`)
	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "either theme or themeDir") {
		t.Fatalf("conflicting theme settings should fail, got %v", err)
	}

	writeTestFile(t, path, `{"title":"T","theme":"../escape"}`)
	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "directory name") {
		t.Fatalf("invalid theme name should fail, got %v", err)
	}

	writeTestFile(t, path, `{"title":"T","theme":"missing"}`)
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "content", "p.md"), "---\ntitle: P\n---\n\nBody.\n")
	if _, err := BuildSite(cfg, BuildOptions{}); err == nil || !strings.Contains(err.Error(), "theme directory not found") {
		t.Fatalf("missing theme directory should fail at build, got %v", err)
	}
}

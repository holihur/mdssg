package site

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func TestBuildHooks(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "hook.log")
	pre := "printf '%s\\n' pre >> " + shellQuote(marker) +
		"; mkdir -p content; printf '%s\\n' '---' 'title: Hooked' '---' '' 'Body' > content/hooked.md"
	post := "printf '%s\\n' post >> " + shellQuote(marker) +
		"; printf '%s\\n' done > public/post-hook.txt"

	cfgData, err := json.Marshal(map[string]any{
		"title":    "Hooks",
		"pdf":      false,
		"markdown": false,
		"hooks": map[string]string{
			"pre":  pre,
			"post": post,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "site.json"), string(cfgData))

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := BuildSite(cfg, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Posts != 1 {
		t.Fatalf("posts = %d, want 1 from pre hook content", res.Posts)
	}
	markerData, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(markerData); got != "pre\npost\n" {
		t.Fatalf("hook order = %q", got)
	}
	postFile, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "post-hook.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(postFile) != "done\n" {
		t.Fatalf("post hook output = %q", postFile)
	}
}

func TestHookFailureAbortsBuild(t *testing.T) {
	dir := t.TempDir()
	cfgData, err := json.Marshal(map[string]any{
		"title": "Hooks",
		"hooks": map[string]string{"pre": "exit 7"},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "site.json"), string(cfgData))

	cfg, err := LoadConfig(filepath.Join(dir, "site.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildSite(cfg, BuildOptions{})
	if err == nil || !strings.Contains(err.Error(), "pre hook failed") {
		t.Fatalf("err = %v; want pre hook failure", err)
	}
	if _, statErr := os.Stat(cfg.OutputPath()); !os.IsNotExist(statErr) {
		t.Fatalf("pre hook failure should leave output untouched: %v", statErr)
	}
}

func TestHookTimeoutValidation(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "site.json"), `{"title":"Hooks","hooks":{"timeout":"soon"}}`)
	if _, err := LoadConfig(filepath.Join(dir, "site.json")); err == nil {
		t.Fatal("expected invalid hooks.timeout to fail")
	}
}

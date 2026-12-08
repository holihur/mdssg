package site

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const defaultSiteJSON = `{
  "title": "My Site",
  "description": "A static site generated with Mdssg",
  "baseURL": "http://localhost:8080",
  "author": "",
  "language": "en",
  "contentDir": "content",
  "outputDir": "public",
  "staticDir": "static",
  "themeDir": "",
  "perPage": 10,
  "pdf": true,
  "markdown": true,
  "headerFile": "header.md",
  "footerFile": "footer.md",
  "sideFile": "side.md"
}
`

const defaultGitignore = `/public/
/bin/
.mdssg-cache.json
`

// Init scaffolds a new site in dir. Existing files are left untouched unless
// force is set. It returns the paths that were written.
func Init(dir string, force bool) ([]string, error) {
	if dir == "" {
		dir = "."
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	hello := fmt.Sprintf(`---
title: "Hello, Mdssg"
date: %s
tags: [hello, markdown]
draft: false
---

# Hello, Mdssg

This post was created by `+"`mdssg init`"+`. Edit it in `+"`content/`"+` and run:

`+"```bash\nmdssg serve\n```"+`

Then open <http://localhost:8080>.

## What to try

- Write **Markdown** with *emphasis*, `+"`code`"+` and ~~strikethrough~~
- Add `+"`---`"+` front matter to control the title, date, tags and draft status
- Create a new draft with `+"`mdssg new \"My post\"`"+`
- Run `+"`mdssg build`"+` to generate the static site in `+"`public/`"+`
`, now.Format(time.RFC3339))

	files := []struct {
		name string
		body string
	}{
		{"site.json", defaultSiteJSON},
		{"content/hello-world.md", hello},
		{"header.md", ""},
		{"footer.md", ""},
		{"static/.gitkeep", ""},
		{".gitignore", defaultGitignore},
	}

	var written []string
	for _, f := range files {
		path := filepath.Join(abs, filepath.FromSlash(f.name))
		if _, err := os.Stat(path); err == nil && !force {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return written, err
		}
		if err := os.WriteFile(path, []byte(f.body), 0o644); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}

// NewPost creates a draft post in the configured content directory.
func NewPost(cfg *Config, title string) (string, error) {
	slug := Slugify(title)
	if slug == "" {
		return "", fmt.Errorf("cannot derive a slug from %q", title)
	}
	now := time.Now().In(cfg.Location())
	name := now.Format("2006-01-02") + "-" + slug + ".md"
	path := filepath.Join(cfg.ContentPath(), name)
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(cfg.ContentPath(), 0o755); err != nil {
		return "", err
	}

	body := "---\n" +
		"title: " + strconv.Quote(title) + "\n" +
		"date: " + now.Format(time.RFC3339) + "\n" +
		"tags: []\n" +
		"draft: true\n" +
		"---\n\n" +
		"Write something here.\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

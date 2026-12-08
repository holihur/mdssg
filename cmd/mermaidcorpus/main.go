// Command mermaidcorpus extracts fenced Mermaid blocks from a documentation
// tree into a flat corpus of .mmd files plus a manifest.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"mdssg/internal/mermaid"
)

type manifestEntry struct {
	File   string `json:"file"`
	Source string `json:"source"`
	Line   int    `json:"line"`
	Type   string `json:"type"`
}

type block struct {
	line int
	text string
}

func main() {
	src := flag.String("src", "", "documentation root to scan")
	out := flag.String("out", "", "output directory for .mmd files")
	flag.Parse()
	if *src == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: mermaidcorpus -src <docs-dir> -out <corpus-dir>")
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fatal(err)
	}

	var manifest []manifestEntry
	n := 0
	err := filepath.WalkDir(*src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(*src, path)
		if err != nil {
			return err
		}
		for _, b := range extract(string(data)) {
			n++
			name := fmt.Sprintf("%05d.mmd", n)
			if err := os.WriteFile(filepath.Join(*out, name), []byte(b.text+"\n"), 0o644); err != nil {
				return err
			}
			manifest = append(manifest, manifestEntry{
				File:   name,
				Source: filepath.ToSlash(rel),
				Line:   b.line,
				Type:   mermaid.DiagramType(b.text),
			})
		}
		return nil
	})
	if err != nil {
		fatal(err)
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "manifest.json"), append(data, '\n'), 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("extracted %d mermaid block(s) from %s -> %s\n", len(manifest), *src, *out)
}

func extract(src string) []block {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []block
	for i := 0; i < len(lines); i++ {
		// Freeze the corpus to the same shape as the official docs: an
		// unindented ```mermaid fence closed by an unindented ``` line.
		if !strings.HasPrefix(lines[i], "```mermaid") {
			continue
		}
		start := i + 1
		end := start
		for end < len(lines) && strings.TrimRight(lines[end], " \t\r") != "```" {
			end++
		}
		if end >= len(lines) {
			break
		}
		text := strings.TrimRight(strings.Join(lines[start:end], "\n"), "\n")
		if strings.TrimSpace(text) != "" {
			out = append(out, block{line: i + 1, text: text})
		}
		i = end
	}
	return out
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

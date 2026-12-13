package site

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FrontMatter holds the metadata parsed from a content file header.
type FrontMatter struct {
	Title       string
	Description string
	Slug        string
	Author      string
	Template    string
	Date        time.Time
	Updated     time.Time
	Tags        []string
	Draft       bool
	TOC         *bool
	Extra       map[string]string
}

// parseFrontMatter splits a content file into metadata and a Markdown body.
// The header is delimited by a leading "---" line and a closing "---" or
// "..." line. The supported syntax is a small YAML subset: scalar keys,
// inline lists and block lists.
func parseFrontMatter(src string, loc *time.Location) (FrontMatter, string, error) {
	fm := FrontMatter{Extra: map[string]string{}}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return fm, src, nil
	}

	rest := src[4:]
	end := -1
	off := 0
	for off <= len(rest) {
		lineEnd := len(rest)
		if idx := strings.IndexByte(rest[off:], '\n'); idx >= 0 {
			lineEnd = off + idx
		}
		line := strings.TrimSpace(rest[off:lineEnd])
		if line == "---" || line == "..." {
			end = off
			break
		}
		if lineEnd == len(rest) {
			break
		}
		off = lineEnd + 1
	}
	if end < 0 {
		return fm, src, nil
	}

	meta := rest[:end]
	body := ""
	if nl := strings.IndexByte(rest[end:], '\n'); nl >= 0 {
		body = rest[end+nl+1:]
	}
	if err := parseMeta(meta, &fm, loc); err != nil {
		return fm, body, err
	}
	return fm, body, nil
}

func parseMeta(meta string, fm *FrontMatter, loc *time.Location) error {
	lines := strings.Split(meta, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)

		if val == "" {
			var items []string
			for i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if !strings.HasPrefix(next, "- ") && next != "-" {
					break
				}
				item := strings.TrimSpace(strings.TrimPrefix(next, "-"))
				if item != "" {
					items = append(items, unquote(item))
				}
				i++
			}
			if len(items) > 0 {
				if key == "tags" || key == "tag" || key == "categories" {
					fm.Tags = append(fm.Tags, items...)
				} else {
					fm.Extra[key] = strings.Join(items, ", ")
				}
			}
			continue
		}

		switch key {
		case "title":
			fm.Title = unquote(val)
		case "date", "published", "pubdate":
			t, err := parseDate(unquote(val), loc)
			if err != nil {
				return fmt.Errorf("invalid date %q: %w", val, err)
			}
			fm.Date = t
		case "updated", "modified":
			t, err := parseDate(unquote(val), loc)
			if err != nil {
				return fmt.Errorf("invalid updated date %q: %w", val, err)
			}
			fm.Updated = t
		case "tags", "tag", "categories":
			fm.Tags = append(fm.Tags, parseList(val)...)
		case "draft":
			fm.Draft = parseBool(val)
		case "toc":
			v := parseBool(val)
			fm.TOC = &v
		case "description", "summary", "excerpt":
			fm.Description = unquote(val)
		case "slug":
			fm.Slug = unquote(val)
		case "author":
			fm.Author = unquote(val)
		case "template", "layout":
			fm.Template = unquote(val)
		default:
			fm.Extra[key] = unquote(val)
		}
	}
	return nil
}

func parseDate(s string, loc *time.Location) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported date format")
}

func parseBool(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "on", "1":
		return true
	}
	return false
}

func parseList(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = unquote(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return s
	}
	if s[0] == '"' && s[len(s)-1] == '"' {
		if v, err := strconv.Unquote(s); err == nil {
			return v
		}
		return s[1 : len(s)-1]
	}
	if s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

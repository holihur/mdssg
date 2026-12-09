package mermaid

import (
	"sort"
	"strconv"
	"strings"
)

// Preamble is the optional static metadata at the top of a Mermaid diagram.
// It covers the documentation-level title/accessibility fields and the theme
// subset that affects static SVG/PDF output.
type Preamble struct {
	Title       string
	Description string
	Theme       string
	Layout      string
	MainBranch  string
	Vars        map[string]string
}

func parsePreamble(src string) (Preamble, string) {
	pre := Preamble{Vars: make(map[string]string)}
	src = strings.TrimLeft(strings.ReplaceAll(src, "\r\n", "\n"), "\n\r\t ")
	for {
		switch {
		case strings.HasPrefix(src, "---\n"):
			rest := src[4:]
			end := -1
			off := 0
			for off <= len(rest) {
				lineEnd := len(rest)
				if i := strings.IndexByte(rest[off:], '\n'); i >= 0 {
					lineEnd = off + i
				}
				line := strings.TrimSpace(rest[off:lineEnd])
				if line == "---" || line == "..." {
					end = lineEnd
					break
				}
				if lineEnd == len(rest) {
					break
				}
				off = lineEnd + 1
			}
			if end < 0 {
				return pre, src
			}
			parseFrontMatter(rest[:end], &pre)
			src = strings.TrimLeft(rest[end:], "\n\r\t ")
		case strings.HasPrefix(src, "%%{"):
			i := strings.Index(src, "}%%")
			if i < 0 {
				return pre, src
			}
			parseInit(src[:i+3], &pre)
			src = strings.TrimLeft(src[i+3:], "\n\r\t ")
		case strings.HasPrefix(src, "%%"):
			if i := strings.IndexByte(src, '\n'); i >= 0 {
				src = strings.TrimLeft(src[i+1:], "\n\r\t ")
			} else {
				return pre, ""
			}
		default:
			return pre, src
		}
	}
}

func parseFrontMatter(meta string, pre *Preamble) {
	section := ""
	inVars := false
	inGitGraph := false
	for _, raw := range strings.Split(meta, "\n") {
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
		key, val, ok := strings.Cut(strings.TrimSpace(raw), ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = unquote(strings.TrimSpace(val))
		if indent == 0 {
			inVars = false
			inGitGraph = false
			section = strings.ToLower(key)
			switch section {
			case "config":
				// nested values follow
			default:
				applyMetaField(pre, key, val)
			}
			continue
		}
		if section == "config" {
			switch strings.ToLower(key) {
			case "theme":
				pre.Theme = val
			case "layout":
				pre.Layout = val
			case "themevariables":
				inVars = true
			case "gitgraph":
				inGitGraph = true
			case "mainbranchname":
				if inGitGraph {
					pre.MainBranch = val
				}
			default:
				if inVars && val != "" {
					pre.Vars[key] = val
				}
			}
			continue
		}
		if inVars && val != "" {
			pre.Vars[key] = val
		}
	}
}

func applyMetaField(pre *Preamble, key, val string) {
	switch strings.ToLower(key) {
	case "title", "acctitle":
		pre.Title = val
	case "accdescr", "description":
		pre.Description = val
	case "theme":
		pre.Theme = val
	case "layout":
		pre.Layout = val
	}
}

func parseInit(s string, pre *Preamble) {
	s = strings.TrimPrefix(s, "%%{")
	s = strings.TrimSuffix(s, "}%%")
	s = strings.TrimSuffix(s, "}")
	if i := strings.Index(s, "init:"); i >= 0 {
		s = s[i+5:]
	}
	for _, key := range []string{"theme", "layout"} {
		if v := initValue(s, key); v != "" {
			if key == "theme" {
				pre.Theme = v
			} else {
				pre.Layout = v
			}
		}
	}
	if v := initValue(s, "mainBranchName"); v != "" {
		pre.MainBranch = v
	}
	// Theme variable names used by Mermaid's default/base themes. Only values
	// that map onto our semantic roles are consumed later.
	for _, key := range []string{
		"textColor", "primaryTextColor", "primaryColor", "primaryBorderColor",
		"lineColor", "background", "secondaryColor", "tertiaryColor",
		"fontFamily", "fontSize",
	} {
		if v := initValue(s, key); v != "" {
			pre.Vars[key] = v
		}
	}
}

func initValue(s, key string) string {
	for _, quote := range []string{`"`, `'`} {
		needle := quote + key + quote
		idx := strings.Index(s, needle)
		if idx < 0 {
			needle = key
			idx = strings.Index(s, needle)
		}
		if idx < 0 {
			continue
		}
		rest := strings.TrimSpace(s[idx+len(needle):])
		if !strings.HasPrefix(rest, ":") {
			continue
		}
		rest = strings.TrimSpace(rest[1:])
		if rest == "" {
			return ""
		}
		if rest[0] == '"' || rest[0] == '\'' {
			q := rest[0]
			if end := strings.IndexByte(rest[1:], q); end >= 0 {
				return rest[1 : 1+end]
			}
		}
		end := strings.IndexAny(rest, ",}")
		if end < 0 {
			end = len(rest)
		}
		return strings.TrimSpace(rest[:end])
	}
	return ""
}

var roleVars = map[ColorRole]string{
	ColorText:       "--fg",
	ColorMuted:      "--muted",
	ColorAccent:     "--accent",
	ColorBorder:     "--border",
	ColorSurface:    "--code-bg",
	ColorSurfaceAlt: "--bg",
}

func themePalette(pre Preamble) map[ColorRole]string {
	pal := make(map[ColorRole]string)
	theme := strings.ToLower(pre.Theme)
	switch theme {
	case "dark":
		pal = map[ColorRole]string{
			ColorText: "#e7e7ea", ColorSurfaceAlt: "#101014", ColorMuted: "#9ca3af",
			ColorAccent: "#6cb6ff", ColorBorder: "#2a2a30", ColorSurface: "#1a1a20",
		}
	case "forest":
		pal = map[ColorRole]string{
			ColorText: "#1f2d1f", ColorSurfaceAlt: "#f5fbf3", ColorMuted: "#557055",
			ColorAccent: "#2f7d32", ColorBorder: "#b7d3b0", ColorSurface: "#e8f3e5",
		}
	case "neutral":
		pal = map[ColorRole]string{
			ColorText: "#222222", ColorSurfaceAlt: "#ffffff", ColorMuted: "#666666",
			ColorAccent: "#555555", ColorBorder: "#d0d0d0", ColorSurface: "#f4f4f4",
		}
	}
	mapVar := func(key string, role ColorRole) {
		if v := pre.Vars[key]; v != "" {
			pal[role] = v
		}
	}
	mapVar("textColor", ColorText)
	mapVar("primaryTextColor", ColorText)
	mapVar("primaryColor", ColorSurface)
	mapVar("primaryBorderColor", ColorBorder)
	mapVar("lineColor", ColorMuted)
	mapVar("background", ColorSurfaceAlt)
	if len(pal) == 0 {
		return nil
	}
	return pal
}

func themeStyle(pre Preamble) string {
	pal := themePalette(pre)
	if len(pal) == 0 {
		return ""
	}
	keys := make([]int, 0, len(pal))
	for role := range pal {
		keys = append(keys, int(role))
	}
	sort.Ints(keys)
	var b strings.Builder
	b.WriteString("svg{")
	for _, role := range keys {
		b.WriteString(roleVars[ColorRole(role)])
		b.WriteByte(':')
		b.WriteString(pal[ColorRole(role)])
		b.WriteByte(';')
	}
	b.WriteByte('}')
	return b.String()
}

func preambleInt(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

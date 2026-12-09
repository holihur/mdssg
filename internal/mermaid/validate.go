package mermaid

import "strings"

// validateDiagramSyntax rejects lines that no supported grammar can consume.
// It is intentionally conservative: ambiguous free-form labels (mindmap,
// timeline, block) are left to their parsers, while statement-oriented
// diagrams reject leftover prose early with a useful line number.
func validateDiagramSyntax(typ, src string) error {
	switch diagType(typ) {
	case "sequencediagram":
		return validateSequenceSyntax(src)
	case "classdiagram":
		return validateClassSyntax(src)
	case "erdiagram":
		return validateERSyntax(src)
	case "gitgraph":
		return validateGitSyntax(src)
	case "architecture-beta", "architecture":
		return validateArchitectureSyntax(src)
	case "timeline":
		return validateTimelineSyntax(src)
	}
	return nil
}

func eachLogicalLine(src string, fn func(int, string) error) error {
	for i, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if err := fn(i+1, line); err != nil {
			return err
		}
	}
	return nil
}

func validateSequenceSyntax(src string) error {
	return eachLogicalLine(src, func(n int, line string) error {
		lower := strings.ToLower(line)
		known := []string{
			"sequencediagram", "participant ", "actor ", "note ", "autonumber", "box",
			"create ", "destroy ", "activate ", "deactivate ", "loop ", "alt ",
			"opt ", "par ", "critical ", "break ", "rect ", "else", "and ",
			"option ", "end", "title ", "link ", "links ",
		}
		for _, p := range known {
			if strings.HasPrefix(lower, p) {
				return nil
			}
		}
		if strings.Contains(line, "->") || strings.Contains(line, "-->>") ||
			strings.Contains(line, "--x") || strings.Contains(line, "-x") || strings.Contains(line, "-)") ||
			strings.Contains(line, "->>") {
			return nil
		}
		return diagnose("sequencediagram", n, "unrecognised sequence statement %q", line)
	})
}

func validateClassSyntax(src string) error {
	known := []string{"classdiagram", "class ", "classdef ", "cssclass ", "style ", "namespace ", "note ", "link ", "click ", "callback ", "direction ", "}"}
	inClass := false
	return eachLogicalLine(src, func(n int, line string) error {
		lower := strings.ToLower(line)
		if strings.HasSuffix(line, "{") && strings.HasPrefix(lower, "class ") {
			inClass = true
			return nil
		}
		if inClass {
			if line == "}" {
				inClass = false
			}
			return nil
		}
		for _, p := range known {
			if strings.HasPrefix(lower, p) {
				return nil
			}
		}
		if strings.HasPrefix(line, "<<") || strings.Contains(line, ":") || strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") ||
			strings.ContainsAny(line, "<>|*") || strings.Contains(line, "o--") || strings.Contains(line, "o..") || strings.Contains(line, "--") ||
			strings.Contains(line, "..") || len(strings.Fields(line)) == 1 {
			return nil
		}
		return diagnose("classdiagram", n, "unrecognised class statement %q", line)
	})
}

func validateERSyntax(src string) error {
	inBlock := false
	return eachLogicalLine(src, func(n int, line string) error {
		lower := strings.ToLower(line)
		if inBlock {
			if line == "}" {
				inBlock = false
			}
			return nil
		}
		if strings.HasSuffix(line, "{") {
			inBlock = true
			return nil
		}
		known := []string{"erdiagram", "subgraph ", "end", "classdef ", "class ", "style ", "direction ", "}"}
		for _, p := range known {
			if strings.HasPrefix(lower, p) {
				return nil
			}
		}
		if strings.Contains(line, "--") || strings.Contains(line, "..") ||
			strings.Contains(strings.ToLower(line), " to ") || len(strings.Fields(line)) == 1 ||
			strings.HasPrefix(strings.TrimSpace(line), "\"") || strings.HasPrefix(strings.TrimSpace(line), "'") {
			return nil
		}
		return diagnose("erdiagram", n, "unrecognised ER statement %q", line)
	})
}

func validateGitSyntax(src string) error {
	return eachLogicalLine(src, func(n int, line string) error {
		lower := strings.ToLower(line)
		for _, p := range []string{"gitgraph", "commit", "branch ", "checkout ", "switch ", "merge ", "cherry-pick ", "reset "} {
			if strings.HasPrefix(lower, p) {
				return nil
			}
		}
		return diagnose("gitgraph", n, "unrecognised gitGraph statement %q", line)
	})
}

func validateArchitectureSyntax(src string) error {
	return eachLogicalLine(src, func(n int, line string) error {
		lower := strings.ToLower(line)
		for _, p := range []string{"architecture", "group ", "service ", "junction ", "align ", "title "} {
			if strings.HasPrefix(lower, p) {
				return nil
			}
		}
		if strings.Contains(line, "--") {
			return nil
		}
		return diagnose("architecture", n, "unrecognised architecture statement %q", line)
	})
}

func validateTimelineSyntax(src string) error {
	return eachLogicalLine(src, func(n int, line string) error {
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "timeline") || strings.HasPrefix(lower, "title ") ||
			strings.HasPrefix(lower, "section ") || strings.Contains(line, ":") {
			return nil
		}
		if fields := strings.Fields(line); len(fields) > 0 && fields[0][0] >= '0' && fields[0][0] <= '9' {
			return nil
		}
		return diagnose("timeline", n, "unrecognised timeline statement %q", line)
	})
}

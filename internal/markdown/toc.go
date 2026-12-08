package markdown

import (
	"strconv"
	"strings"
	"unicode"
)

// TOCItem is one heading in a table of contents. Items are nested according
// to heading levels.
type TOCItem struct {
	Level    int
	ID       string
	Text     string
	Children []*TOCItem
}

// TOC returns all headings of the document as a nested tree.
func TOC(doc *Node) []*TOCItem {
	return TOCLevels(doc, 1, 6)
}

// TOCLevels returns the headings whose level is within [min, max] as a nested
// tree. Headings outside the range are skipped but do not break nesting of the
// remaining headings.
func TOCLevels(doc *Node, min, max int) []*TOCItem {
	var flat []*TOCItem
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Kind == Heading && n.ID != "" && n.Level >= min && n.Level <= max {
			flat = append(flat, &TOCItem{Level: n.Level, ID: n.ID, Text: n.PlainText()})
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(doc)

	var roots []*TOCItem
	var stack []*TOCItem
	for _, item := range flat {
		for len(stack) > 0 && stack[len(stack)-1].Level >= item.Level {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			roots = append(roots, item)
		} else {
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, item)
		}
		stack = append(stack, item)
	}
	return roots
}

// assignHeadingIDs gives every heading a unique, URL-friendly anchor.
func assignHeadingIDs(doc *Node) {
	used := make(map[string]bool)
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Kind == Heading {
			base := headingID(n.PlainText())
			if base == "" {
				base = "section"
			}
			id := base
			for i := 1; used[id]; i++ {
				id = base + "-" + strconv.Itoa(i)
			}
			used[id] = true
			n.ID = id
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(doc)
}

func headingID(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

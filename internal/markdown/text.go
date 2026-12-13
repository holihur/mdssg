package markdown

import "strings"

func plainText(n *Node) string {
	var b strings.Builder
	writePlainText(&b, n)
	return strings.TrimSpace(b.String())
}

func writePlainText(b *strings.Builder, n *Node) {
	switch n.Kind {
	case Text, Code:
		b.WriteString(n.Literal)
	case CodeBlock:
		b.WriteString(n.Literal)
		b.WriteByte(' ')
	case Media:
		b.WriteString(n.Alt)
		b.WriteByte(' ')
	case SoftBreak, HardBreak:
		b.WriteByte(' ')
	case RawHTML, HTMLBlock, TaskCheckbox, ThematicBreak:
		return
	case Image:
		for _, c := range n.Children {
			writePlainText(b, c)
		}
		b.WriteByte(' ')
	default:
		for _, c := range n.Children {
			writePlainText(b, c)
		}
		if isBlockKind(n.Kind) {
			b.WriteByte(' ')
		}
	}
}

func isBlockKind(k Kind) bool {
	switch k {
	case Document, Paragraph, Heading, BlockQuote, List, ListItem, Table, TableRow, TableCell, Media:
		return true
	}
	return false
}

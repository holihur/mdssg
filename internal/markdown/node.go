// Package markdown implements a dependency-free, AST-based Markdown parser
// and HTML renderer.
//
// The parser produces a tree of [Node] values for block and inline elements.
// It intentionally avoids regular expressions: block structure is recognised
// by small scanners and inline structure by a CommonMark-style delimiter
// stack. Supported syntax covers common static-site needs:
//
//   - ATX and Setext headings, paragraphs, thematic breaks
//   - fenced and indented code blocks
//   - blockquotes and (nested) ordered/unordered lists
//   - GFM tables, task lists and strikethrough
//   - links, images, reference links, autolinks and inline HTML
//   - code spans, emphasis/strong, hard/soft line breaks, escapes
package markdown

// Kind identifies the type of an AST node.
type Kind uint8

const (
	Document Kind = iota
	Paragraph
	Heading
	ThematicBreak
	CodeBlock
	Media
	HTMLBlock
	BlockQuote
	List
	ListItem
	Table
	TableRow
	TableCell

	Text
	Emphasis
	Strong
	Strikethrough
	Link
	Image
	Code
	RawHTML
	SoftBreak
	HardBreak
	TaskCheckbox

	refLink // internal: unresolved reference link
)

// Node is a node in the Markdown AST. Container nodes store their children in
// Children; leaf nodes use the scalar fields that fit their Kind.
type Node struct {
	Kind Kind

	// Level is the heading level (1-6).
	Level int
	// ID is the unique anchor assigned to headings (empty for other nodes).
	ID string
	// Literal holds text, code-span, code-block or raw-HTML contents.
	Literal string
	// Info is the fenced code block info string (e.g. "go").
	Info string
	// Dest and Title are used by links and images.
	Dest  string
	Title string

	// Media nodes are written by the site's build-time plugins. Data holds
	// the raw PNG/JPEG/SVG bytes; Literal holds UTF-8 text for format "text".
	// Format is "png", "jpeg", "svg" or "text".
	Data   []byte
	Format string
	Alt    string
	Width  int

	// Ordered and Start describe lists; Start is the first item number.
	Ordered bool
	Start   int
	// Tight marks a list whose paragraphs are rendered without <p>.
	Tight bool

	// Aligns holds per-column table alignment ("left", "right", "center" or "").
	Aligns []string
	// Header marks a table row as the header row.
	Header bool

	// HasTask and Checked describe task-list items.
	HasTask bool
	Checked bool

	Children []*Node

	// Fields below are used while resolving reference links.
	refLabel string
	refRaw   string
	refImage bool
}

// Text returns the plain-text content of the node tree. Block elements are
// separated by spaces, inline elements are concatenated, and raw HTML is
// omitted. Useful for summaries, word counts and search indexes.
func (n *Node) PlainText() string {
	return plainText(n)
}

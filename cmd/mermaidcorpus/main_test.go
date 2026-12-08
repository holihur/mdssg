package main

import "testing"

func TestExtract(t *testing.T) {
	src := "intro\n\n```mermaid\ngraph TD\n  A --> B\n```\n\n" +
		"  ```mermaid\n  indented example is not part of the frozen corpus\n  ```\n\n" +
		"```mermaid-example\nerDiagram\n  A ||--|| B : has\n```\n"
	blocks := extract(src)
	if len(blocks) != 2 {
		t.Fatalf("blocks = %d, want 2", len(blocks))
	}
	if blocks[0].line != 3 || blocks[0].text != "graph TD\n  A --> B" {
		t.Errorf("first block = %+v", blocks[0])
	}
	if blocks[1].line != 12 || blocks[1].text != "erDiagram\n  A ||--|| B : has" {
		t.Errorf("second block = %+v", blocks[1])
	}
}

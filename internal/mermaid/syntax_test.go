package mermaid

import (
	"errors"
	"strings"
	"testing"
)

func sceneLabels(scene *Scene) string {
	var labels []string
	for _, t := range scene.Texts {
		labels = append(labels, t.Content)
	}
	return strings.Join(labels, "|")
}

func mustRender(t *testing.T, src string) *Scene {
	t.Helper()
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	return scene
}

func TestBlockPreservesLabelsAndNesting(t *testing.T) {
	src := `block
columns 1
  db(("DB"))
  block:ID
    A
    B["A wide one in the middle"]
    C
  end
  ID --> C
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "A wide one in the middle") {
		t.Fatalf("wide block label missing: %s", labels)
	}
	if strings.Contains(labels, "A|wide|one|in|the|middle") {
		t.Fatalf("block label was split into words: %s", labels)
	}
	if len(scene.Nodes) != 4 {
		t.Fatalf("block nodes = %d, want 4", len(scene.Nodes))
	}
}

func TestTreemapPreservesHierarchy(t *testing.T) {
	src := `treemap-beta
"Category A"
    "Item A1": 10
    "Item A2": 20
"Category B"
    "Item B1": 15
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	for _, want := range []string{"Category A", "Category B", "Item A1", "Item A2", "Item B1"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing treemap label %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) != 5 || len(scene.Edges) != 3 {
		t.Fatalf("treemap nodes/edges = %d/%d, want 5/3", len(scene.Nodes), len(scene.Edges))
	}
}

func TestC4KeepsDeclaredLabelsAndBoundary(t *testing.T) {
	src := `C4Context
title System Context
Enterprise_Boundary(b0, "BankBoundary0") {
  Person(customerA, "Banking Customer A")
  System(SystemAA, "Internet Banking System")
}
BiRel(customerA, SystemAA, "Uses")
Rel(SystemAA, customerA, "Sends e-mails to")
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	for _, want := range []string{"Banking Customer A", "Internet Banking System", "BankBoundary0", "Uses", "Sends e-mails to", "System Context"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing C4 label %q in %s", want, labels)
		}
	}
	for _, bad := range []string{"customerA", "SystemAA"} {
		if strings.Contains(labels, bad) {
			t.Errorf("C4 id %q leaked instead of declared label: %s", bad, labels)
		}
	}
	if len(scene.Edges) != 2 {
		t.Fatalf("C4 edges = %d, want 2", len(scene.Edges))
	}
}

func TestRequirementFieldsRendered(t *testing.T) {
	src := `requirementDiagram
requirement test_req {
id: 1
text: the test text.
risk: high
verifymethod: test
}
element test_entity {
type: simulation
}
test_entity - satisfies -> test_req
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	for _, want := range []string{"test_req", "id: 1", "text: the test text.", "risk: high", "verifymethod: test", "type: simulation", "satisfies"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing requirement label %q in %s", want, labels)
		}
	}
}

func TestVennUnionLabel(t *testing.T) {
	src := `venn-beta
set Desirable
set Feasible
set Viable
union Desirable,Feasible,Viable["Innovation"]
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "Innovation") {
		t.Fatalf("venn union label missing: %s", labels)
	}
	if len(scene.Nodes) != 4 {
		t.Fatalf("venn semantic nodes = %d, want 4", len(scene.Nodes))
	}
}

func TestMindmapRootLabelCleaned(t *testing.T) {
	src := `mindmap
  root((mindmap))
    Origins
      Long history
      ::icon(fa fa-book)
    Tools
      Pen and paper
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "root((mindmap))") {
		t.Fatalf("raw mindmap wrapper leaked: %s", labels)
	}
	if !strings.Contains(labels, "mindmap") || !strings.Contains(labels, "Long history") {
		t.Fatalf("mindmap labels missing: %s", labels)
	}
	if strings.Contains(labels, "::icon") || strings.Contains(labels, "fa fa-book") {
		t.Fatalf("icon directive leaked as node: %s", labels)
	}
}

func TestRailroadHasGrammarStructure(t *testing.T) {
	src := `railroad-ebnf-beta
sign = "+" | "-" ;
number = sign? digit+ ;
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	for _, want := range []string{"sign", "+", "-", "number", "digit"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing railroad token %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) < 6 {
		t.Fatalf("railroad semantic nodes = %d, want >= 6", len(scene.Nodes))
	}
}

func TestZenUMLMessagesAndFrames(t *testing.T) {
	src := `zenuml
  Alice->Bob: Hello
  opt {
    Bob->Alice: Thanks
  }
`
	scene := mustRender(t, src)
	labels := sceneLabels(scene)
	for _, want := range []string{"Alice", "Bob", "Hello", "Thanks", "opt"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing ZenUML label %q in %s", want, labels)
		}
	}
	if len(scene.Edges) != 2 {
		t.Fatalf("ZenUML edges = %d, want 2", len(scene.Edges))
	}
}

func TestInvalidSyntaxIsDiagnostic(t *testing.T) {
	cases := []struct {
		src, typ string
		line     int
	}{
		{"stateDiagram-v2\n A -->\n", "statediagram", 2},
		{"erDiagram\n A ||--\n", "erdiagram", 2},
		{"graph TD\n A -->\n", "flowchart", 2},
		{"classDiagram\n class {\n", "classdiagram", 2},
	}
	for _, tc := range cases {
		_, err := Render(tc.src)
		var de *DiagnosticError
		if !errors.As(err, &de) {
			t.Errorf("%q: got %T %v, want DiagnosticError", tc.src, err, err)
			continue
		}
		if de.Type != tc.typ || de.Line != tc.line {
			t.Errorf("%q: diagnostic type/line = %q/%d, want %q/%d", tc.src, de.Type, de.Line, tc.typ, tc.line)
		}
	}
}

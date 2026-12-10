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

func TestBlockMultipleRefsAndColumns(t *testing.T) {
	scene := mustRender(t, "block\ncolumns 3\n a b c d\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"a", "b", "c", "d"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing block node %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) != 4 {
		t.Fatalf("block nodes = %d, want 4", len(scene.Nodes))
	}
	if scene.Nodes[0].Y == scene.Nodes[3].Y {
		t.Error("columns 3 should wrap the fourth block to a new row")
	}
	scene = mustRender(t, "block\ncolumns 3\n a[\"A label\"] b:2 c:2 d\n")
	if !strings.Contains(sceneLabels(scene), "A label") {
		t.Errorf("block labelled ref missing: %s", sceneLabels(scene))
	}
}

func TestTreeViewHierarchyAndMetadata(t *testing.T) {
	scene := mustRender(t, `treeView-beta
├── src/
│   ├── App.tsx :::highlight icon(logos:react) ## main component
│   └── index.ts ## entry point
└── package.json
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"src/", "App.tsx", "index.ts", "package.json"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing treeview label %q in %s", want, labels)
		}
	}
	for _, bad := range []string{"├──", "│", ":::", "icon(", "##", "logos:react"} {
		if strings.Contains(labels, bad) {
			t.Errorf("treeview metadata %q leaked: %s", bad, labels)
		}
	}
	if len(scene.Edges) != 2 {
		t.Fatalf("treeview edges = %d, want 2", len(scene.Edges))
	}
}

func TestPacketRelativeOffsets(t *testing.T) {
	scene := mustRender(t, `packet
title UDP Packet
+16: "Source Port"
+16: "Destination Port"
32-47: "Length"
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"UDP Packet", "Source Port", "Destination Port", "Length"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing packet label %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) != 3 {
		t.Fatalf("packet fields = %d, want 3", len(scene.Nodes))
	}
}

func TestXYChartNamedSeries(t *testing.T) {
	scene := mustRender(t, `xychart-beta
title "An Example Chart"
x-axis ["90d", "60d"]
y-axis "Seconds" 0 --> 100
line "avg" [48.1, 41.5]
line "p95" [112.2, 75.3]
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"An Example Chart", "Seconds", "avg", "p95"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing xychart label %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, `"An Example Chart"`) {
		t.Errorf("xychart title kept quotes: %s", labels)
	}
}

func TestWardleyEvolveAndNote(t *testing.T) {
	scene := mustRender(t, `wardley-beta
title Tea
component Kettle [0.43, 0.35]
component Power [0.10, 0.70]
Kettle -> Power
evolve Kettle 0.62
note "Power evolves" [0.30, 0.49]
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Tea", "Kettle", "Power", "evolve", "Power evolves"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing wardley label %q in %s", want, labels)
		}
	}
}

func TestEventModelingDataAndFrames(t *testing.T) {
	scene := mustRender(t, `eventmodeling
tf 01 ui CartUI
tf 02 cmd AddItem [[AddItem01]]
data AddItem01 {
  description: 'john'
  price: 20.4
}
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"CartUI", "AddItem", "description: 'john'", "price: 20.4"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing eventmodeling label %q in %s", want, labels)
		}
	}
	if len(scene.Edges) != 1 {
		t.Fatalf("eventmodeling edges = %d, want 1", len(scene.Edges))
	}
}

func TestIshikawaHierarchy(t *testing.T) {
	scene := mustRender(t, `ishikawa-beta
    Blurry Photo
    Process
        Out of focus
    Equipment
        LENS
            Dirty lens
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Blurry Photo", "Process", "Out of focus", "Equipment", "LENS", "Dirty lens"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing ishikawa label %q in %s", want, labels)
		}
	}
	if len(scene.Edges) < 4 {
		t.Fatalf("ishikawa edges = %d, want >= 4", len(scene.Edges))
	}
}

func TestGitGraphCommitLabelsAndTypes(t *testing.T) {
	scene := mustRender(t, `gitGraph
commit "Ashish"
commit id:"1111"
commit tag:"test"
commit type: HIGHLIGHT
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Ashish", "1111", "test"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing gitGraph label %q in %s", want, labels)
		}
	}
	if len(scene.Ellipses) < 4 {
		t.Fatalf("gitGraph commit count = %d, want >= 4", len(scene.Ellipses))
	}
}

func TestGanttAfterUntilAndMilestone(t *testing.T) {
	scene := mustRender(t, `gantt
dateFormat YYYY-MM-DD
excludes weekends
title Plan
section A
Base :base, 2014-01-06, 3d
Next :next, after base, 2d
Until :until next, 2014-01-20
Milestone :milestone, m1, 2014-01-25, 0d
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Plan", "Base", "Next", "Until", "Milestone"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing gantt label %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) != 4 {
		t.Fatalf("gantt tasks = %d, want 4", len(scene.Nodes))
	}
}

func TestAccessibilityDirectivesNotRenderedAsNodes(t *testing.T) {
	scene := mustRender(t, `classDiagram
accTitle: My Class Diagram
accDescr: My Class Diagram Description
Vehicle <|-- Car
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "accTitle") || strings.Contains(labels, "accDescr") {
		t.Fatalf("accessibility directives leaked: %s", labels)
	}
	if scene.Title != "My Class Diagram" || scene.Description != "My Class Diagram Description" {
		t.Fatalf("accessibility metadata not extracted: %q / %q", scene.Title, scene.Description)
	}
	if len(scene.Nodes) != 2 {
		t.Fatalf("class nodes = %d, want 2", len(scene.Nodes))
	}
}

func TestStyleClassTokensStripped(t *testing.T) {
	classScene := mustRender(t, "classDiagram\nAnimal:::pink <|-- Mineral\n")
	if strings.Contains(sceneLabels(classScene), ":::") {
		t.Fatalf("class style leaked: %s", sceneLabels(classScene))
	}
	stateScene := mustRender(t, "stateDiagram\n[*] --> Still:::notMoving\nStill --> Crash:::badBadEvent\n")
	if strings.Contains(sceneLabels(stateScene), ":::") {
		t.Fatalf("state style leaked: %s", sceneLabels(stateScene))
	}
	erScene := mustRender(t, "erDiagram\nCAR:::someclass ||--o{ PERSON:::foo : has\n")
	if strings.Contains(sceneLabels(erScene), ":::") {
		t.Fatalf("ER style leaked: %s", sceneLabels(erScene))
	}
}

func TestKanbanIndentationAndMetadata(t *testing.T) {
	scene := mustRender(t, `kanban
  id1[Todo]
    id2[Create JISON]
    id3[Update DB function]
  id7[In progress]
    id8[Design grammar]
  id2@{
    assigned: knsv
    priority: high
  }
  style n1 stroke:#AA00FF
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Todo", "Create JISON", "Update DB function", "In progress", "Design grammar", "assigned: knsv", "priority: high"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing kanban label %q in %s", want, labels)
		}
	}
	for _, bad := range []string{"id1[Todo]", "id2@{", "style n1"} {
		if strings.Contains(labels, bad) {
			t.Errorf("kanban syntax leaked %q: %s", bad, labels)
		}
	}
	if len(scene.Nodes) != 5 {
		t.Fatalf("kanban semantic nodes = %d, want 7", len(scene.Nodes))
	}
}

func TestCynefinTransitions(t *testing.T) {
	scene := mustRender(t, `cynefin-beta
complex
  "Market research"
complicated
  "Competitive analysis"
complex --> complicated : "Pattern identified"
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "complex -->") {
		t.Fatalf("cynefin transition leaked: %s", labels)
	}
	if !strings.Contains(labels, "Pattern identified") {
		t.Fatalf("cynefin label missing: %s", labels)
	}
	if len(scene.Edges) != 1 {
		t.Fatalf("cynefin edges = %d, want 1", len(scene.Edges))
	}
}

func TestEventModelingChain(t *testing.T) {
	scene := mustRender(t, `eventmodeling
rf 02 evt CartCreated
tf 01 rmo CartUI ->> 02
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "->>") {
		t.Fatalf("eventmodeling chain leaked: %s", labels)
	}
	if len(scene.Edges) != 2 {
		t.Fatalf("eventmodeling edges = %d, want 2", len(scene.Edges))
	}
}

func TestBlockCompositeShapes(t *testing.T) {
	scene := mustRender(t, `block
  Start(("Start")) space:2
  Decision{{"Make Decision"}} right<["Yes"]>(right) Process1["Process A"]
  r3<["Done"]>(down) End(("End"))
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Start", "Make Decision", "Process A", "End"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing block label %q in %s", want, labels)
		}
	}
	for _, bad := range []string{"{{", "Process1[", "space"} {
		if strings.Contains(labels, bad) {
			t.Errorf("block syntax leaked %q: %s", bad, labels)
		}
	}
}

func TestMindmapStyleLineSkipped(t *testing.T) {
	scene := mustRender(t, "mindmap\n Root\n  A[A]\n  :::urgent large\n  B\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, ":::") || strings.Contains(labels, "urgent") {
		t.Fatalf("mindmap style leaked: %s", labels)
	}
	if !strings.Contains(labels, "A") || !strings.Contains(labels, "B") {
		t.Fatalf("mindmap nodes missing: %s", labels)
	}
}

func TestQuadrantAxisEndpoints(t *testing.T) {
	scene := mustRender(t, `quadrantChart
x-axis Low Reach --> High Reach
y-axis Low Engagement --> High Engagement
Campaign A: [0.3, 0.6]
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Low Reach", "High Reach", "Low Engagement", "High Engagement", "Campaign A"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing quadrant label %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, "-->") {
		t.Fatalf("quadrant axis arrow leaked: %s", labels)
	}
}

func TestC4ElementDescriptions(t *testing.T) {
	scene := mustRender(t, `C4Component
Container(spa, "Single Page Application", "javascript", "Provides all the functionality.")
Component(sign, "Sign In Controller", "MVC", "Allows users to sign in.")
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Provides all the functionality.", "Allows users to sign in."} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing C4 description %q in %s", want, labels)
		}
	}
}

func TestVennTextNodes(t *testing.T) {
	scene := mustRender(t, `venn-beta
set A["Frontend"]
  text A1["React"]
set B["Backend"]
union A,B["Shared"]
  text AB1["OpenAPI"]
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Frontend", "Backend", "Shared", "React", "OpenAPI"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing venn text %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) != 5 {
		t.Fatalf("venn nodes = %d, want 5", len(scene.Nodes))
	}
}

func TestPacketSingleBitFields(t *testing.T) {
	scene := mustRender(t, "packet\n106: \"URG\"\n107: \"ACK\"\n108: \"PSH\"\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"URG", "ACK", "PSH"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing packet bit %q in %s", want, labels)
		}
	}
	if len(scene.Nodes) != 3 {
		t.Fatalf("packet fields = %d, want 3", len(scene.Nodes))
	}
}

func TestStateDescriptionSyntax(t *testing.T) {
	scene := mustRender(t, "stateDiagram-v2\ns2 : This is a state description\n")
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "This is a state description") {
		t.Fatalf("state description missing: %s", labels)
	}
	if strings.Contains(labels, "s2 :") {
		t.Fatalf("state id leaked into label: %s", labels)
	}
	if len(scene.Nodes) != 1 || scene.Nodes[0].ID != "s2" {
		t.Fatalf("state node = %+v, want id s2", scene.Nodes)
	}
}

func TestTreeViewDescriptionsVisible(t *testing.T) {
	scene := mustRender(t, "treeView-beta\n├── index.ts ## entry point\n└── .env ## environment variables\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"index.ts", "entry point", ".env", "environment variables"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing treeview description %q in %s", want, labels)
		}
	}
}

func TestVisibleTextCleanup(t *testing.T) {
	scene := mustRender(t, `flowchart LR
A["A double quote:#quot;"] --> B["A dec char:#9829;"]
C["Line one<br/>Line two"] --> D["This **is** _Markdown_"]
`)
	labels := sceneLabels(scene)
	for _, want := range []string{`A double quote:"`, "A dec char:♥", "Line one", "Line two", "This is Markdown"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing cleaned label %q in %s", want, labels)
		}
	}
	for _, bad := range []string{"#quot;", "#9829;", "<br", "**"} {
		if strings.Contains(labels, bad) {
			t.Errorf("raw markup %q leaked: %s", bad, labels)
		}
	}
}

func TestGanttAxisFormat(t *testing.T) {
	scene := mustRender(t, `gantt
dateFormat X
axisFormat %s
section S
Task :a, 0, 86400
`)
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "0") || strings.Contains(labels, "01-01") {
		t.Fatalf("axisFormat %%s not applied: %s", labels)
	}
}

func TestClassStateERStylesApplied(t *testing.T) {
	classScene := mustRender(t, "classDiagram\nclassDef bad fill:#f00,color:#fff\nclass A:::bad\nA --> B\n")
	found := false
	for _, r := range classScene.Rects {
		if r.FillHex == "#f00" {
			found = true
		}
	}
	if !found {
		t.Fatal("classDef fill was not applied to class")
	}
	stateScene := mustRender(t, "stateDiagram\nclassDef bad fill:#f00,stroke:yellow\n[*] --> A:::bad\n")
	found = false
	for _, r := range stateScene.Rects {
		if r.FillHex == "#f00" && r.StrokeHex == "yellow" {
			found = true
		}
	}
	if !found {
		t.Fatal("state classDef style was not applied")
	}
	erScene := mustRender(t, "erDiagram\nclassDef bad fill:#0f0\nA:::bad ||--o{ B : has\n")
	found = false
	for _, r := range erScene.Rects {
		if r.FillHex == "#0f0" {
			found = true
		}
	}
	if !found {
		t.Fatal("ER classDef style was not applied")
	}
}

func TestSequenceActorMetadata(t *testing.T) {
	scene := mustRender(t, `sequenceDiagram
participant Alice@{ "type" : "boundary" }
participant Bob
Alice->>Bob: Hello
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "@{") || strings.Contains(labels, `"type"`) {
		t.Fatalf("sequence actor metadata leaked: %s", labels)
	}
	if strings.Count(labels, "Alice") != 1 {
		t.Fatalf("sequence participant duplicated: %s", labels)
	}
}

func TestTimelineMultipleEvents(t *testing.T) {
	scene := mustRender(t, `timeline
2024 : Release : Hotfix
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, " : ") {
		t.Fatalf("timeline separator leaked: %s", labels)
	}
	if !strings.Contains(labels, "Release") || !strings.Contains(labels, "Hotfix") {
		t.Fatalf("timeline events missing: %s", labels)
	}
}

func TestERAliasRelationship(t *testing.T) {
	scene := mustRender(t, `erDiagram
CAR 1 to zero or more NAMED-DRIVER : allows
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"CAR", "NAMED-DRIVER", "allows"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing ER alias label %q in %s", want, labels)
		}
	}
	if len(scene.Edges) != 1 {
		t.Fatalf("ER alias edges = %d, want 1", len(scene.Edges))
	}
}

func TestClassBidirectionalInheritance(t *testing.T) {
	scene := mustRender(t, "classDiagram\nAnimal <|--|> Zebra\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "|>") {
		t.Fatalf("class bidirectional syntax leaked: %s", labels)
	}
	if len(scene.Nodes) != 2 || len(scene.Edges) != 1 {
		t.Fatalf("class bidirectional nodes/edges = %d/%d, want 2/1", len(scene.Nodes), len(scene.Edges))
	}
}

func TestEREntityStyleToken(t *testing.T) {
	scene := mustRender(t, `erDiagram
classDef someclass fill:#f96
CAR:::someclass {
  string registrationNumber
}
`)
	if strings.Contains(sceneLabels(scene), ":::") {
		t.Fatalf("ER entity style leaked: %s", sceneLabels(scene))
	}
	found := false
	for _, r := range scene.Rects {
		if r.FillHex == "#f96" {
			found = true
		}
	}
	if !found {
		t.Fatal("ER entity classDef style not applied")
	}
}

func TestSequenceBreakTags(t *testing.T) {
	scene := mustRender(t, `sequenceDiagram
participant Alice as Alice<br/>Johnson
Alice->John: Hello<br/>John
`)
	labels := sceneLabels(scene)
	for _, bad := range []string{"<br/>", "<br>"} {
		if strings.Contains(labels, bad) {
			t.Fatalf("sequence break tag leaked: %s", labels)
		}
	}
	if !strings.Contains(labels, "Alice Johnson") || !strings.Contains(labels, "Hello John") {
		t.Fatalf("sequence break tag not converted: %s", labels)
	}
}

func TestInvalidSyntaxDiagnostics(t *testing.T) {
	cases := []struct {
		src, typ string
		line     int
	}{
		{"stateDiagram-v2\n[*] --> A\n!!!! garbage\n", "statediagram", 3},
		{"mindmap\nroot\n))) garbage\n", "mindmap", 3},
		{"journey\n!!!! junk\n", "journey", 2},
		{"pie\n@@@ gunk\n", "pie", 2},
		{"gantt\nno colon here\n", "gantt", 2},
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

func TestStateConcurrencySeparator(t *testing.T) {
	scene := mustRender(t, `stateDiagram-v2
state Active {
  [*] --> NumLockOff
  --
  [*] --> CapsLockOff
}
`)
	for _, n := range scene.Nodes {
		if n.Label == "--" || n.ID == "--" {
			t.Fatalf("concurrency separator became a node: %+v", scene.Nodes)
		}
	}
}

func TestClassBacktickNames(t *testing.T) {
	scene := mustRender(t, "classDiagram\nclass `Animal Class!`\nclass `Car Class`\n`Animal Class!` --> `Car Class`\n")
	if len(scene.Nodes) != 2 {
		t.Fatalf("backtick classes = %d, want 2: %+v", len(scene.Nodes), scene.Nodes)
	}
	labels := sceneLabels(scene)
	if strings.Contains(labels, "`") || strings.Contains(labels, "Animal|") {
		t.Fatalf("backtick class leaked: %s", labels)
	}
}

func TestFlowchartLongEdgeLabel(t *testing.T) {
	scene := mustRender(t, "flowchart TD\nA[Start] --> B{Is it?}\nB -- No ----> E[End]\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "No --") {
		t.Fatalf("long edge label retained arrow suffix: %s", labels)
	}
	if !strings.Contains(labels, "No") {
		t.Fatalf("long edge label missing: %s", labels)
	}
}

func TestBlockLabeledEdge(t *testing.T) {
	scene := mustRender(t, "block\nA-- \"X\" -->B\n")
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "X") {
		t.Fatalf("block edge label missing: %s", labels)
	}
	if len(scene.Nodes) != 2 {
		t.Fatalf("block labeled edge nodes = %d, want 2: %+v", len(scene.Nodes), scene.Nodes)
	}
	if len(scene.Edges) != 1 || scene.Edges[0].Label != "X" {
		t.Fatalf("block labeled edge = %+v, want label X", scene.Edges)
	}
}

func TestEdgeLabelBreakTag(t *testing.T) {
	scene := mustRender(t, "flowchart LR\nA -- \"Two line<br/>edge comment\" --> B\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "<br") {
		t.Fatalf("edge break tag leaked: %s", labels)
	}
	if !strings.Contains(labels, "Two line") || !strings.Contains(labels, "edge comment") {
		t.Fatalf("edge label missing: %s", labels)
	}
}

func TestERBareEntityStyle(t *testing.T) {
	scene := mustRender(t, "erDiagram\nclassDef someclass fill:#f96\nHOUSE:::someclass\n")
	found := false
	for _, r := range scene.Rects {
		if r.FillHex == "#f96" {
			found = true
		}
	}
	if !found {
		t.Fatal("bare ER entity classDef style not applied")
	}
}

func TestTimelineEventsAreIndependent(t *testing.T) {
	scene := mustRender(t, "timeline\n2024 : Release : Hotfix\n: Follow-up\n")
	if len(scene.Nodes) != 3 {
		t.Fatalf("timeline events = %d, want 3: %+v", len(scene.Nodes), scene.Nodes)
	}
	labels := sceneLabels(scene)
	for _, want := range []string{"Release", "Hotfix", "Follow-up"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing timeline event %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, " · ") {
		t.Fatalf("timeline events were merged: %s", labels)
	}
}

func TestFlowchartMultilineMarkdownLabels(t *testing.T) {
	scene := mustRender(t, "flowchart LR\nsubgraph \"One\"\n  a(\"`The **cat**\n  in the hat`\") -- \"edge label\" --> b{{\"`The **dog** in the hog`\"}}\nend\n")
	if len(scene.Nodes) != 2 || len(scene.Edges) != 1 {
		t.Fatalf("multiline flowchart nodes/edges = %d/%d, want 2/1: %+v", len(scene.Nodes), len(scene.Edges), scene.Nodes)
	}
	labels := sceneLabels(scene)
	for _, want := range []string{"The cat", "in the hat", "The dog in the hog", "edge label"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing multiline label %q in %s", want, labels)
		}
	}
}

func TestStateNotesAndInlineComments(t *testing.T) {
	scene := mustRender(t, `stateDiagram-v2
State1: The state with a note
note right of State1
  Important information
  notes.
end note
State1 --> State2 %% another comment
note left of State2 : left note
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Important information", "notes.", "left note"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing state note %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, "%%") || strings.Contains(labels, "Important information! You can write") {
		t.Errorf("state note/comment leaked as state text: %s", labels)
	}
	if len(scene.Nodes) != 2 {
		t.Fatalf("state nodes = %d, want 2 (notes are not states): %+v", len(scene.Nodes), scene.Nodes)
	}
}

func TestMindmapShapeDelimiters(t *testing.T) {
	for _, src := range []string{"mindmap\nid{{I am a hexagon}}\n", "mindmap\nid))I am a bang((\n"} {
		scene := mustRender(t, src)
		labels := sceneLabels(scene)
		if strings.Contains(labels, "{{") || strings.Contains(labels, "}}") || strings.Contains(labels, "))") || strings.Contains(labels, "((") {
			t.Errorf("mindmap shape delimiter leaked: %s", labels)
		}
	}
}

func TestWardleyInlineComments(t *testing.T) {
	scene := mustRender(t, "wardley-beta\ncomponent Infrastructure [0.30, 0.20] %% comment\ncomponent Product [0.70, 0.60]\n")
	if len(scene.Nodes) != 2 {
		t.Fatalf("wardley components = %d, want 2: %+v", len(scene.Nodes), scene.Nodes)
	}
	if strings.Contains(sceneLabels(scene), "%%") {
		t.Fatalf("wardley comment leaked: %s", sceneLabels(scene))
	}
}

func TestERSubgraphs(t *testing.T) {
	scene := mustRender(t, `erDiagram
subgraph title1
  A1 ||--|| A2 : links
end
subgraph title2
  B1 ||--|| B2 : links
end
subgraph title3
  C1 ||--|| C2 : links
end
title1 ||--|| title2 : links
title2 ||--|| title3 : links
title2 ||--|| C2 : links
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"title1", "title2", "title3", "A1", "A2", "B1", "C1", "C2"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing ER subgraph label %q in %s", want, labels)
		}
	}
	for _, bad := range []string{"subgraph title1", "subgraph", "end"} {
		if strings.Contains(labels, bad) {
			t.Errorf("ER subgraph syntax leaked %q: %s", bad, labels)
		}
	}
	if len(scene.Nodes) != 6 {
		t.Fatalf("ER subgraph entities = %d, want 6: %+v", len(scene.Nodes), scene.Nodes)
	}
	if len(scene.Edges) != 6 {
		t.Fatalf("ER subgraph edges = %d, want 6", len(scene.Edges))
	}
	// Nested subgraphs must not become entities either.
	nested := mustRender(t, `erDiagram
subgraph outer
  subgraph inner
    P
  end
  P ||--o{ Q : has
end
`)
	for _, n := range nested.Nodes {
		if strings.HasPrefix(n.Label, "subgraph") || n.Label == "end" {
			t.Fatalf("nested ER subgraph leaked entity %q", n.Label)
		}
	}
}

func TestClassLabelsAndNamespaceAliases(t *testing.T) {
	scene := mustRender(t, `classDiagram
namespace Auth["Authentication Service"] {
  class UserService["User Service"] {
    +login()
  }
}
`)
	if len(scene.Nodes) != 1 || scene.Nodes[0].Label != "User Service" {
		t.Fatalf("class label/namespace = %+v", scene.Nodes)
	}
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "Authentication Service") || strings.Contains(labels, "Auth[") {
		t.Fatalf("namespace alias leaked: %s", labels)
	}
}

func TestRadarAxisAliases(t *testing.T) {
	scene := mustRender(t, "radar-beta\naxis m[\"Math\"], s[\"Science\"], e[\"English\"]\ncurve a[\"Alice\"]{1, 2, 3}\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"Math", "Science", "English", "Alice"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing radar alias %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, "[") || strings.Contains(labels, "]") {
		t.Fatalf("radar alias brackets leaked: %s", labels)
	}
}

func TestERQuotedLabels(t *testing.T) {
	scene := mustRender(t, "erDiagram\nCUSTOMER ||--o{ INVOICE : \"liable for\"\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, `"`) {
		t.Fatalf("ER label quotes leaked: %s", labels)
	}
	if !strings.Contains(labels, "liable for") {
		t.Fatalf("ER label missing: %s", labels)
	}
}

func TestGitGraphQuotedBranchAndMainBranch(t *testing.T) {
	scene := mustRender(t, `---
config:
  gitGraph:
    mainBranchName: develop
---
gitGraph
commit
branch "docs/2910_update-guidelines" order: 1
commit
checkout develop
merge "docs/2910_update-guidelines"
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, `"`) || strings.Contains(labels, "order:") {
		t.Fatalf("gitGraph branch attributes leaked: %s", labels)
	}
	if !strings.Contains(labels, "develop") || !strings.Contains(labels, "docs/2910_update-guidelines") {
		t.Fatalf("gitGraph branch labels missing: %s", labels)
	}
}

func TestQuotedNamesAcrossTypes(t *testing.T) {
	tree := mustRender(t, "treeView-beta\n\"packages\"\n  \"mermaid\"\n")
	if strings.Contains(sceneLabels(tree), `"`) {
		t.Fatalf("treeView quotes leaked: %s", sceneLabels(tree))
	}
	wardley := mustRender(t, "wardley-beta\ncomponent \"Custom Service\" [0.5, 0.5]\n")
	if strings.Contains(sceneLabels(wardley), `"`) {
		t.Fatalf("wardley quotes leaked: %s", sceneLabels(wardley))
	}
	venn := mustRender(t, "venn-beta\ntitle \"Team overlap\"\nset A\nset B\n")
	if strings.Contains(sceneLabels(venn), `"`) {
		t.Fatalf("venn quotes leaked: %s", sceneLabels(venn))
	}
}

func TestUnclosedSyntaxDiagnostics(t *testing.T) {
	cases := []string{"flowchart TD\n A[unclosed\n", "classDiagram\n class {{{\n"}
	for _, src := range cases {
		_, err := Render(src)
		var de *DiagnosticError
		if !errors.As(err, &de) {
			t.Errorf("%q: got %T %v, want DiagnosticError", src, err, err)
		}
	}
}

func TestFlowchartEdgeIDs(t *testing.T) {
	scene := mustRender(t, "flowchart LR\nA e1@--> B\nA e2@==> C\ne1@{ animation: fast }\n")
	if len(scene.Nodes) != 3 || len(scene.Edges) != 2 {
		t.Fatalf("edge-id nodes/edges = %d/%d, want 3/2: %+v", len(scene.Nodes), len(scene.Edges), scene.Nodes)
	}
	labels := sceneLabels(scene)
	if strings.Contains(labels, "e1") || strings.Contains(labels, "e2") {
		t.Fatalf("edge ids leaked as nodes: %s", labels)
	}
}

func TestSequenceParticipantMetadata(t *testing.T) {
	scene := mustRender(t, `sequenceDiagram
participant API@{ "type": "boundary", "alias": "Internal Name" } as External Name
participant DB@{ "type": "database", "alias": "Internal DB" }
API->>DB: Query
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"External Name", "Internal DB", "Query"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing participant metadata label %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, "@{") || strings.Contains(labels, "type") {
		t.Fatalf("participant metadata leaked: %s", labels)
	}
	if len(scene.Ellipses) < 2 {
		t.Fatalf("database participant shape missing: ellipses=%d", len(scene.Ellipses))
	}
}

func TestClassAnnotationsAndLinks(t *testing.T) {
	scene := mustRender(t, `classDiagram
class Shape
<<interface>> Shape
class Vehicle <<abstract>>
link Shape "https://example.com" "tooltip"
click Vehicle href "https://example.org"
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"interface", "abstract"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing class annotation %q in %s", want, labels)
		}
	}
	if len(scene.Texts) == 0 {
		t.Fatal("empty class scene")
	}
	svg := scene.SVG()
	if !strings.Contains(svg, `href="https://example.com"`) || !strings.Contains(svg, `href="https://example.org"`) {
		t.Fatalf("class links missing from SVG: %s", svg)
	}
}

func TestERAttributeComments(t *testing.T) {
	scene := mustRender(t, `erDiagram
PERSON {
  string driversLicense PK "The license #"
  string(99) firstName "Only 99 characters are allowed"
}
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"string  driversLicense  PK  The license #", "string(99)  firstName  Only 99 characters are allowed"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing ER attribute %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, `"`) {
		t.Fatalf("ER attribute quotes leaked: %s", labels)
	}
}

func TestClassNotesRendered(t *testing.T) {
	scene := mustRender(t, "classDiagram\nnote \"This is a general note\"\nnote for MyClass \"This is a note for a class\"\nclass MyClass\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"This is a general note", "This is a note for a class"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing class note %q in %s", want, labels)
		}
	}
	if len(scene.Notes) != 2 {
		t.Fatalf("semantic notes = %d, want 2", len(scene.Notes))
	}
}

func TestGarbageDiagnosticsAcrossTypes(t *testing.T) {
	cases := []struct{ src, typ string }{
		{"sequenceDiagram\nAlice->>Bob: hi\nthis is total nonsense\n", "sequencediagram"},
		{"classDiagram\nclass A\nthis is total nonsense\n", "classdiagram"},
		{"erDiagram\nCUSTOMER\nthis is total nonsense\n", "erdiagram"},
		{"flowchart TD\nA --> B\nthis is total nonsense\n", "flowchart"},
		{"stateDiagram-v2\nA --> B\nthis is total nonsense\n", "statediagram"},
		{"gitGraph\ncommit\nthis is total nonsense\n", "gitgraph"},
		{"timeline\n2020 : A\nthis is total nonsense\n", "timeline"},
		{"architecture-beta\nservice A\nthis is total nonsense\n", "architecture-beta"},
	}
	for _, tc := range cases {
		_, err := Render(tc.src)
		var de *DiagnosticError
		if !errors.As(err, &de) {
			t.Errorf("%s: got %T %v, want DiagnosticError", tc.typ, err, err)
			continue
		}
		if de.Line == 0 || de.Message == "" {
			t.Errorf("%s: diagnostic lacks line/reason: %+v", tc.typ, de)
		}
	}
	for _, src := range []string{
		"mindmap\nroot\n!!! garbage\n",
		"block\nA\n!!! garbage\n",
	} {
		if _, err := Render(src); err == nil {
			t.Errorf("garbage diagram should fail: %q", src)
		}
	}
}

func TestGarbageTokensInsideLabelsAreValid(t *testing.T) {
	scene := mustRender(t, "flowchart TD\nA[\"Go!!! now\"] --> B[ok]\n")
	if !strings.Contains(sceneLabels(scene), "Go!!! now") {
		t.Fatalf("valid label was rejected/cleaned: %s", sceneLabels(scene))
	}
	scene = mustRender(t, "classDiagram\nnote \"Important!!!\"\nclass A\n")
	if !strings.Contains(sceneLabels(scene), "Important!!!") {
		t.Fatalf("valid class note was rejected: %s", sceneLabels(scene))
	}
}

func TestValidExclamationLabels(t *testing.T) {
	cases := []string{
		"sequenceDiagram\nAlice->>Bob: Fix!!! the bug\n",
		"stateDiagram-v2\nA --> B : Fix!!! the bug\n",
		"timeline\n2024 : Fix!!! the bug\n",
		"mindmap\nroot\n  Fix!!! the bug\n",
	}
	for _, src := range cases {
		if _, err := Render(src); err != nil {
			t.Errorf("valid label rejected: %q: %v", src, err)
		}
	}
}

func TestZenUMLAnnotationsAliasesAndNew(t *testing.T) {
	scene := mustRender(t, `zenuml
@Actor Alice
@Database Bob
A as AliasA
new Worker(with, args)
Alice->Bob: Hi
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Alice", "Bob", "AliasA", "Worker"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing ZenUML label %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, "@Actor") || strings.Contains(labels, "@Database") {
		t.Fatalf("ZenUML annotation leaked: %s", labels)
	}
}

func TestQuadrantAndGanttInvalidSyntax(t *testing.T) {
	if _, err := Render("quadrantChart\nPoint A: [nope, nope]\n"); err == nil {
		t.Error("invalid quadrant point should fail")
	}
	if _, err := Render("gantt\nTask : 2024-99-99, 2d\n"); err == nil {
		t.Error("invalid gantt date should fail")
	}
}

func TestClassCSSClass(t *testing.T) {
	scene := mustRender(t, "classDiagram\nclass Animal\ncssClass \"Animal\" highlight\nclassDef highlight fill:#f96\n")
	found := false
	for _, r := range scene.Rects {
		if r.FillHex == "#f96" {
			found = true
		}
	}
	if !found {
		t.Fatal("cssClass style not applied")
	}
}

func TestTimelinePeriodWithoutEvent(t *testing.T) {
	scene := mustRender(t, "timeline\ntitle T\n2002\n2004 : Facebook\n")
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "2002") || !strings.Contains(labels, "Facebook") {
		t.Fatalf("timeline period missing: %s", labels)
	}
}

func TestERSubgraphAliasTitle(t *testing.T) {
	scene := mustRender(t, "erDiagram\nsubgraph id1 [title 1]\nCUSTOMER\nend\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "id1 [") {
		t.Fatalf("ER subgraph title leaked id/brackets: %s", labels)
	}
	if !strings.Contains(labels, "title 1") {
		t.Fatalf("ER subgraph title missing: %s", labels)
	}
}

func TestGitMergeCherryPickAndBranchUnderscores(t *testing.T) {
	scene := mustRender(t, `gitGraph
commit id: "1"
branch very_nice_feature
checkout very_nice_feature
commit id: "2"
checkout main
merge very_nice_feature id: "customID" tag: "customTag" type: REVERSE
cherry-pick id: "MERGE" parent: "2"
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"very_nice_feature", "customID", "customTag", "MERGE"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing gitGraph label %q in %s", want, labels)
		}
	}
	if strings.Contains(labels, "verynicefeature") {
		t.Fatalf("branch underscores were stripped: %s", labels)
	}
}

func TestGitGraphInitMainBranch(t *testing.T) {
	scene := mustRender(t, "%%{init: {'gitGraph': {'mainBranchName': 'develop'}}}%%\ngitGraph\ncommit\n")
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "develop") || strings.Contains(labels, "main") {
		t.Fatalf("init mainBranchName ignored: %s", labels)
	}
}

func TestKanbanInlineMetadataCard(t *testing.T) {
	scene := mustRender(t, "kanban\ntodo[Todo]\n  id3[Update Database Function]@{ ticket: MC-2037, assigned: 'knsv' }\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"Todo", "Update Database Function", "ticket: MC-2037", "assigned: knsv"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing kanban card/metadata %q in %s", want, labels)
		}
	}
}

func TestXYChartPointLabelsAndAxisTitle(t *testing.T) {
	scene := mustRender(t, "xychart\nx-axis \"Date\" [\"Apr 2022\", \"Feb 2023\"]\ny-axis \"Parameters\" 0 --> 600\nline [540 \"PaLM\", 65 \"LLaMA-65B\"]\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"Date", "Parameters", "PaLM", "LLaMA-65B"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing xychart label %q in %s", want, labels)
		}
	}
}

func TestWardleyPipelineAndLabeledLinks(t *testing.T) {
	scene := mustRender(t, "wardley-beta\ncomponent Database [0.40, 0.60]\npipeline Database {\n component \"File System\" [0.25]\n component \"SQL DB\" [0.50]\n}\ncomponent Cache [0.65, 0.45]\nCache +'backup'> Database\n")
	labels := sceneLabels(scene)
	for _, want := range []string{"File System", "SQL DB", "Cache", "Database", "backup"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing wardley label %q in %s", want, labels)
		}
	}
}

func TestBlockRoundedLabels(t *testing.T) {
	scene := mustRender(t, "block\nid1(\"Start\")-->id2(\"Stop\")\n")
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "Start") || !strings.Contains(labels, "Stop") {
		t.Fatalf("block rounded labels missing: %s", labels)
	}
	if strings.Contains(labels, "id1") || strings.Contains(labels, "id2") {
		t.Fatalf("block ids leaked instead of labels: %s", labels)
	}
}

func TestC4DeploymentTypeFields(t *testing.T) {
	scene := mustRender(t, "C4Deployment\nDeployment_Node(mob, \"Customer's mobile device\", \"Apple IOS or Android\") {\n Container(mobile, \"Mobile App\", \"Xamarin\", \"desc\")\n}\n")
	if !strings.Contains(sceneLabels(scene), "Apple IOS or Android") {
		t.Fatalf("C4 deployment type missing: %s", sceneLabels(scene))
	}
}

func TestFlowchartSecondMultilineSubgraph(t *testing.T) {
	scene := mustRender(t, `flowchart LR
subgraph "One"
  a("`+"`"+`The **cat**
  in the hat`+"`"+`") -- "edge label" --> b{{"`+"`"+`The **dog** in the hog`+"`"+`"}}
end
subgraph "`+"`"+`**Two**`+"`"+`"
  c("`+"`"+`The **cat**
  in the hat`+"`"+`") -- "`+"`"+`Bold **edge label**`+"`"+`" --> d("The dog in the hog")
end
`)
	if len(scene.Nodes) != 4 || len(scene.Edges) != 2 {
		t.Fatalf("second multiline subgraph nodes/edges = %d/%d, want 4/2: %+v", len(scene.Nodes), len(scene.Edges), scene.Nodes)
	}
	labels := sceneLabels(scene)
	if !strings.Contains(labels, "Bold edge label") {
		t.Fatalf("bold edge label missing: %s", labels)
	}
}

func TestWardleyAnnotationsAcceleratorsEvolution(t *testing.T) {
	scene := mustRender(t, `wardley-beta
evolution Genesis@0.25 -> Custom@0.5 -> Product@0.75 -> Commodity@1.0
component "Mobile App" [0.80, 0.85] (build)
accelerator "Cloud Native" [0.20, 0.85]
deaccelerator "Legacy Data" [0.45, 0.35]
annotation 1,[0.70, 0.60] "Integration layer"
`)
	labels := sceneLabels(scene)
	for _, want := range []string{"Genesis", "Custom", "Product", "Commodity", "Cloud Native", "Legacy Data", "Integration layer"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing wardley label %q in %s", want, labels)
		}
	}
}

func TestArchitectureJunctionsHidden(t *testing.T) {
	scene := mustRender(t, `architecture-beta
service left(disk)[Left]
service right(disk)[Right]
junction center
left:R -- L:center
center:R -- L:right
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "center") {
		t.Fatalf("architecture junction leaked as visible text: %s", labels)
	}
	for _, n := range scene.Nodes {
		if n.Label == "center" {
			t.Fatalf("architecture junction leaked as node: %+v", n)
		}
	}
}

func TestMathLabelsPlainText(t *testing.T) {
	scene := mustRender(t, "flowchart TD\nA[\"$$x^2$$\"] --> B[ok]\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "$$") {
		t.Fatalf("math delimiters leaked: %s", labels)
	}
	if !strings.Contains(labels, "x^2") {
		t.Fatalf("math content missing: %s", labels)
	}
}

func TestWardleyDirectionalLinksAndLabelOffsets(t *testing.T) {
	scene := mustRender(t, `wardley-beta
component A [0.5, 0.5]
component B [0.6, 0.6]
component C [0.7, 0.7]
component "Web App" [0.75, 0.80] label [-60, 10] (build)
A +<> B
A +< C
A --> B
`)
	if len(scene.Edges) != 3 {
		t.Fatalf("wardley directional edges = %d, want 3: %+v", len(scene.Edges), scene.Edges)
	}
	labels := sceneLabels(scene)
	if strings.Contains(labels, "label [") {
		t.Fatalf("wardley label positioning leaked: %s", labels)
	}
	if !strings.Contains(labels, "Web App") {
		t.Fatalf("wardley component label missing: %s", labels)
	}
}

func TestWardleyCoordinateAxes(t *testing.T) {
	scene := mustRender(t, "wardley-beta\ncomponent Low [0.1, 0.9]\ncomponent High [0.9, 0.1]\n")
	byID := map[string]SceneNode{}
	for _, n := range scene.Nodes {
		byID[n.ID] = n
	}
	low, high := byID["wardley-Low"], byID["wardley-High"]
	if low.X <= high.X {
		t.Errorf("evolution axis order wrong: low=%v high=%v", low.X, high.X)
	}
	if low.Y <= high.Y {
		t.Errorf("visibility axis order wrong: low=%v high=%v", low.Y, high.Y)
	}
}

func TestWardleyPipelineSharesVisibility(t *testing.T) {
	scene := mustRender(t, `wardley-beta
component Database [0.40, 0.60]
pipeline Database {
  component "File System" [0.25]
  component "SQL DB" [0.50]
  component "NoSQL" [0.70]
  component "Cloud DB" [0.85]
}
`)
	var y0 float64
	var xs []float64
	for _, n := range scene.Nodes {
		if strings.HasPrefix(n.ID, "wardley-") && n.Label != "Database" {
			if y0 == 0 {
				y0 = n.Y
			}
			if n.Y != y0 {
				t.Errorf("pipeline component %s y=%v, want %v", n.Label, n.Y, y0)
			}
			xs = append(xs, n.X)
		}
	}
	if len(xs) != 4 {
		t.Fatalf("pipeline components = %d, want 4", len(xs))
	}
	for i := 1; i < len(xs); i++ {
		if xs[i] <= xs[i-1] {
			t.Errorf("pipeline evolution order wrong: %v", xs)
		}
	}
}

func TestWardleyNoteAndAcceleratorAxes(t *testing.T) {
	scene := mustRender(t, "wardley-beta\nnote \"A\" [0.20, 0.80]\naccelerator \"B\" [0.80, 0.20]\n")
	byID := map[string]SceneNode{}
	for _, n := range scene.Nodes {
		byID[n.ID] = n
	}
	a, b := byID["note-A"], byID["wardley-accelerator-B"]
	if a.X <= b.X || a.Y <= b.Y {
		t.Errorf("note/accelerator axes not mapped as [visibility, evolution]: A=%+v B=%+v", a, b)
	}
}

func TestWardleyDecoratorsAndAnnotationsBox(t *testing.T) {
	scene := mustRender(t, "wardley-beta\ncomponent A [0.5, 0.5] (build) (inertia)\nannotations [0.10, 0.20]\nannotation 1,[0.50, 0.50] \"Critical component\"\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "(build)") || strings.Contains(labels, "(inertia)") {
		t.Fatalf("wardley decorators leaked: %s", labels)
	}
	if !strings.Contains(labels, "Critical component") {
		t.Fatalf("annotation text missing: %s", labels)
	}
}

func TestWardleyNumberedAnnotationsAndPipelineLinks(t *testing.T) {
	scene := mustRender(t, `wardley-beta
component Database [0.40, 0.60]
pipeline Database {
  component "File System" [0.25]
  component "SQL DB" [0.50]
  component "NoSQL" [0.70]
  component "Cloud DB" [0.85]
}
annotations [0.10, 0.20]
annotation 1,[0.50, 0.50] "Critical component"
`)
	if len(scene.Edges) != 3 {
		t.Fatalf("pipeline evolution links = %d, want 3", len(scene.Edges))
	}
	labels := sceneLabels(scene)
	for _, want := range []string{"1", "Critical component", "1. Critical component"} {
		if !strings.Contains(labels, want) {
			t.Errorf("missing annotation label %q in %s", want, labels)
		}
	}
}

func TestWardleySemicolonAndDashedLinks(t *testing.T) {
	scene := mustRender(t, "wardley-beta\ncomponent A [0.5, 0.5]\ncomponent B [0.6, 0.6]\nA -> B; link label\nA -.-> B\n")
	if len(scene.Edges) != 2 {
		t.Fatalf("wardley labeled/dashed edges = %d, want 2: %+v", len(scene.Edges), scene.Edges)
	}
	if scene.Edges[0].Label != "link label" {
		t.Fatalf("semicolon label missing: %+v", scene.Edges[0])
	}
	dashed := false
	for _, l := range scene.Lines {
		if len(l.Dash) > 0 {
			dashed = true
		}
	}
	if !dashed {
		t.Fatal("dashed wardley link not rendered dashed")
	}
}

func TestZenUMLMethodCallsAndReturns(t *testing.T) {
	scene := mustRender(t, `zenuml
Client->A.method() {
  B.method() {
    if(condition) {
      return x1
      A->Client: x11
    }
  }
  return x2
}
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "->") || strings.Contains(labels, "if(condition) {") || strings.Contains(labels, ".method") {
		t.Fatalf("ZenUML call syntax leaked: %s", labels)
	}
	if !strings.Contains(labels, "method()") || !strings.Contains(labels, "x11") {
		t.Fatalf("ZenUML method/message missing: %s", labels)
	}
	for _, bad := range []string{"Client->A", "return x"} {
		if strings.Contains(labels, bad) {
			t.Fatalf("ZenUML return/arrow leaked: %s", labels)
		}
	}
}

func TestSequenceNamedEntities(t *testing.T) {
	scene := mustRender(t, "sequenceDiagram\nA->>B: I ♥ you #infin; times\n")
	labels := sceneLabels(scene)
	if strings.Contains(labels, "#infin;") {
		t.Fatalf("named entity leaked: %s", labels)
	}
	if !strings.Contains(labels, "∞") {
		t.Fatalf("named entity not decoded: %s", labels)
	}
}

func TestZenUMLBareSyncMessage(t *testing.T) {
	scene := mustRender(t, `zenuml
A.SyncMessage
A.SyncMessage(with, parameters) {
  B.nestedSyncMessage()
}
`)
	labels := sceneLabels(scene)
	if strings.Contains(labels, "A.SyncMessage") {
		t.Fatalf("bare sync message leaked as participant: %s", labels)
	}
	if !strings.Contains(labels, "SyncMessage") || !strings.Contains(labels, "nestedSyncMessage()") {
		t.Fatalf("sync message labels missing: %s", labels)
	}
	if len(scene.Edges) < 2 {
		t.Fatalf("sync message edges = %d, want >= 2", len(scene.Edges))
	}
}

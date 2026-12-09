package mermaid

import (
	"errors"
	"strings"
	"testing"
)

func TestFlowchart(t *testing.T) {
	src := `graph TD
  A[Markdown] --> B[AST]
  B --> C(HTML)
  C --> D{Deploy}
  D -->|Pages| E[CDN]
  D -- Self-hosted --> F[Server]
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene size: %v x %v", scene.Width, scene.Height)
	}
	if len(scene.Rects) < 4 {
		t.Errorf("rects = %d, want at least 4", len(scene.Rects))
	}
	if len(scene.Polygons) == 0 {
		t.Error("expected arrow polygons")
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Markdown", "AST", "HTML", "Deploy", "CDN", "Server", "Pages", "Self-hosted"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing label %q in %q", want, joined)
		}
	}
	svg := scene.SVG()
	for _, want := range []string{`<svg`, `viewBox="0 0 `, `<rect`, `<polygon`, `var(--fg)`} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
}

func TestFlowchartHorizontal(t *testing.T) {
	scene, err := Render("flowchart LR\n A --> B\n B --> C\n")
	if err != nil {
		t.Fatal(err)
	}
	if scene.Width <= scene.Height {
		t.Errorf("LR layout should be wider than tall: %v x %v", scene.Width, scene.Height)
	}
}

func TestSequence(t *testing.T) {
	src := `sequenceDiagram
  participant User
  participant CLI as mdssg
  participant FS as filesystem
  User->>CLI: mdssg build
  CLI->>FS: render content
  FS-->>CLI: public/
  CLI-->>User: done
  Note over User,CLI: build flow
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Rects) < 4 {
		t.Errorf("rects = %d, want participant boxes and note", len(scene.Rects))
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"User", "mdssg", "filesystem", "render content", "public/", "build flow"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	svg := scene.SVG()
	if !strings.Contains(svg, `stroke-dasharray="4 4"`) {
		t.Error("sequence lifelines should be dashed")
	}
}

func TestClassDiagram(t *testing.T) {
	src := `classDiagram
  class Post {
    +string Title
    +string Slug
    +Render() HTML
  }
  class Site {
    +string Title
    +Build() error
  }
  Site "1" --> "*" Post: contains
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Post", "Site", "+string Title", "+Render() HTML", "contains", "1", "*"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	if !strings.Contains(scene.SVG(), "<polygon") {
		t.Error("class relation should have an arrow head")
	}
}

func TestSVGEscapesLabels(t *testing.T) {
	scene, err := Render("graph TD\n A[a & b < c] --> B\n")
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	if strings.Contains(svg, "a & b < c") {
		t.Error("label was not XML-escaped")
	}
	if !strings.Contains(svg, "a &amp; b &lt; c") {
		t.Error("escaped label missing")
	}
}

func TestUnsupported(t *testing.T) {
	if _, err := Render("unknownDiagram\n A --> B\n"); err == nil {
		t.Fatal("unsupported diagram should fail")
	}
}

func TestPreamble(t *testing.T) {
	src := `---
title: Example
config:
  theme: base
---
%%{init: {'theme':'dark'}}%%
graph TD
  A --> B
`
	if got := DiagramType(src); got != "graph" {
		t.Errorf("DiagramType = %q", got)
	}
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	if !strings.Contains(joined, "A") || !strings.Contains(joined, "B") {
		t.Errorf("diagram content missing: %q", joined)
	}
	if strings.Contains(joined, "theme") || strings.Contains(joined, "config") {
		t.Errorf("preamble leaked into the diagram: %q", joined)
	}
}

func TestScenePrimitives(t *testing.T) {
	arrow := Marker{
		ID:     "arrow",
		Path:   NewPath([]Point{{X: 10, Y: 0}, {X: 0, Y: 4}, {X: 0, Y: -4}}, true),
		RefX:   10,
		RefY:   0,
		Width:  10,
		Height: 8,
	}
	arrow.Path.Fill = ColorAccent
	path := Path{
		Segments: []PathSeg{
			{Op: PathMove, P1: Point{X: 0, Y: 0}},
			{Op: PathLine, P1: Point{X: 10, Y: 0}},
			{Op: PathQuad, P1: Point{X: 15, Y: 5}, P2: Point{X: 20, Y: 0}},
			{Op: PathCubic, P1: Point{X: 22, Y: 2}, P2: Point{X: 24, Y: 4}, P3: Point{X: 26, Y: 0}},
			{Op: PathClose},
		},
		Fill:       ColorSurface,
		Stroke:     ColorBorder,
		StrokeSize: 1.2,
	}
	group := Group{
		Transform: Translate(5, 6).Mul(Rotate(30)),
		Clip:      &Clip{X: 0, Y: 0, W: 30, H: 20},
		Rects:     []Rect{{X: 0, Y: 0, W: 10, H: 8, RX: 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1}},
		Paths:     []Path{path},
		Lines:     []Line{{X1: 0, Y1: 0, X2: 10, Y2: 0, Stroke: ColorMuted, Width: 1, MarkerEnd: "arrow"}},
		Texts:     []Text{{X: 4, Y: 4, Content: "label", Size: 10, Rotate: 15, Color: ColorText}},
		Groups: []Group{{
			Transform: Translate(2, 2),
			Rects:     []Rect{{X: 0, Y: 0, W: 4, H: 4, Fill: ColorAccent}},
		}},
	}
	scene := &Scene{Width: 100, Height: 80, Title: "Title", Description: "Desc", Markers: []Marker{arrow}}
	scene.Groups = []Group{group}

	svg := scene.SVG()
	for _, want := range []string{
		"<title>Title</title>",
		"<desc>Desc</desc>",
		`<marker id="arrow"`,
		`<clipPath id="clip-g-0">`,
		`<g transform="matrix(`,
		`<path d="M`,
		`marker-end="url(#arrow)"`,
		`transform="rotate(15.00`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
	if svg != scene.SVG() {
		t.Error("SVG output is not deterministic")
	}

	flat := scene.Flatten()
	if len(flat.Rects) != 0 || len(flat.Polygons) != 2 {
		t.Errorf("flatten rects/polygons = %d/%d, want 0/2", len(flat.Rects), len(flat.Polygons))
	}
	if len(flat.Paths) != 1 || len(flat.Lines) != 1 || len(flat.Texts) != 1 {
		t.Errorf("flattened primitives missing: paths=%d lines=%d texts=%d", len(flat.Paths), len(flat.Lines), len(flat.Texts))
	}
	if flat.Texts[0].Rotate != 45 {
		t.Errorf("text rotation = %v, want 45", flat.Texts[0].Rotate)
	}
	if flat.Lines[0].MarkerEnd != "arrow" {
		t.Error("flatten dropped marker reference")
	}
	if flat.Paths[0].Segments[1].P1 == path.Segments[1].P1 {
		t.Error("flatten did not transform path points")
	}
}

func TestScenePathNoneAndFit(t *testing.T) {
	path := Path{
		Segments:   []PathSeg{{Op: PathMove, P1: Point{X: 10, Y: 10}}, {Op: PathLine, P1: Point{X: 300, Y: 120}}},
		Fill:       ColorNone,
		Stroke:     ColorAccent,
		StrokeSize: 2,
	}
	scene := &Scene{Width: 50, Height: 50, Paths: []Path{path}}
	scene.fit()
	if scene.Width < 300 || scene.Height < 120 {
		t.Errorf("fit did not include path bounds: %v x %v", scene.Width, scene.Height)
	}
	if !strings.Contains(scene.SVG(), `fill="none"`) {
		t.Error("ColorNone path should render with fill=none")
	}
}

func TestPreambleTheme(t *testing.T) {
	src := `---
title: Diagram title
accDescr: Accessible description
config:
  theme: dark
  themeVariables:
    primaryColor: "#123456"
---
graph TD
  A --> B
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	if scene.Title != "Diagram title" || scene.Description != "Accessible description" {
		t.Errorf("metadata = %q / %q", scene.Title, scene.Description)
	}
	svg := scene.SVG()
	for _, want := range []string{"<title>Diagram title</title>", "<desc>Accessible description</desc>", "--code-bg:#123456", "--fg:#e7e7ea"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}

	init := "%%{init: {'theme':'forest', 'themeVariables': {'lineColor':'#ff0000'}}}%%\ngraph LR\n A-->B\n"
	scene, err = Render(init)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(scene.Style, "--muted:#ff0000") {
		t.Errorf("init theme variables not applied: %q", scene.Style)
	}
}

func TestFlowchartSubgraph(t *testing.T) {
	src := `graph TD
  subgraph One [First]
    A[Start] --> B[Inside]
  end
  subgraph Two [Second]
    C[Other] --> D[End]
  end
  B --> C
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"First", "Second", "Start", "Inside", "Other", "End"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene size %v x %v", scene.Width, scene.Height)
	}
}

func TestFlowchartShapesAndArrows(t *testing.T) {
	src := `graph TD
  A@{ shape: hex, label: "Hex" } --> B([Stadium])
  B --> C[(DB)]
  C --> D{{Prep}}
  D --> E[/Input/]
  E --> F[/Trap\]
  F --> G((Circle))
  G --> H>Odd]
  H --> I[[Sub]]
  I <--> J
  J --o K
  K o--o L
  L --> M & N
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Hex", "Stadium", "DB", "Prep", "Input", "Trap", "Circle", "Odd", "Sub", "M", "N"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene %v x %v", scene.Width, scene.Height)
	}
}

func TestFlowchartStylesAndClick(t *testing.T) {
	src := `graph TD
  A[Start]:::hot --> B
  B --> C
  classDef hot fill:#f00,stroke:#0f0,stroke-width:3px,color:#fff
  class B warm
  classDef warm fill:#00f
  style A stroke:#000
  linkStyle 0 stroke:#f0f
  click A href "https://example.com"
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	for _, want := range []string{`fill="#f00"`, `fill="#00f"`, `stroke="#f0f"`, `href="https://example.com"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene %v x %v", scene.Width, scene.Height)
	}
}

func TestSequenceFeatures(t *testing.T) {
	src := `sequenceDiagram
  autonumber
  participant A
  participant B
  activate A
  A->>+B: hello
  loop Every minute
    B-->>-A: ok
  end
  alt success
    A->>B: yes
  else failure
    B->>A: no
  end
  Note left of A: left note
  Note right of B: right note
  deactivate A
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	for _, want := range []string{"1: hello", "LOOP Every minute", "ALT success", "ELSE failure", "left note", "right note"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
	// Activation bars are the only narrow 8px rects in this scene.
	found := false
	for _, r := range scene.Rects {
		if r.W == 8 {
			found = true
		}
	}
	if !found {
		t.Error("activation bar not rendered")
	}
}

func TestSequenceBoxesAndDestroy(t *testing.T) {
	src := `sequenceDiagram
  box Aqua Group
    participant A
    participant B
  end
  create participant C
  A->>C: hello
  destroy C
  B->>A: done
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	if !strings.Contains(svg, "Group") {
		t.Error("box label missing")
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene %v x %v", scene.Width, scene.Height)
	}
}

func TestStateDiagram(t *testing.T) {
	src := `stateDiagram-v2
  [*] --> Still
  Still --> Moving : move
  Moving --> Still : stop
  Moving --> [*]
  state Fork <<fork>>
  state Join <<join>>
  state "Composite" as C {
    [*] --> A
    A --> B
  }
  C --> A
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"Still", "Moving", "move", "stop", "Composite", "A", "B"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene %v x %v", scene.Width, scene.Height)
	}
}

func TestERDiagram(t *testing.T) {
	src := `erDiagram
  CUSTOMER ||--o{ ORDER : places
  CUSTOMER {
    string name
    string custNumber PK
  }
  ORDER {
    int orderNumber PK
    string deliveryAddress
  }
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, txt := range scene.Texts {
		labels = append(labels, txt.Content)
	}
	joined := strings.Join(labels, "|")
	for _, want := range []string{"CUSTOMER", "ORDER", "string  name", "int  orderNumber  PK", "places"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	if scene.Width <= 0 || scene.Height <= 0 {
		t.Fatalf("invalid scene %v x %v", scene.Width, scene.Height)
	}
}

func TestClassAnnotationsAndNamespace(t *testing.T) {
	src := `classDiagram
  namespace Company {
    class User {
      <<interface>>
      +String name
      +login() bool
    }
  }
  class Admin
  User <|.. Admin : implements
`
	scene, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	for _, want := range []string{"«interface»", "User", "Admin", "+String name", "implements"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
}

func TestPieChart(t *testing.T) {
	scene, err := Render("pie title Pets\n \"Dogs\": 386\n \"Cats\": 85\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Polygons) != 2 {
		t.Errorf("polygons = %d, want 2", len(scene.Polygons))
	}
	svg := scene.SVG()
	for _, want := range []string{"Dogs", "Cats", "386", "85", "#4e79a7"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
}

func TestERAlias(t *testing.T) {
	scene, err := Render("erDiagram\n  CUSTOMER[\"Customer\"] {\n    string name\n  }\n  CUSTOMER ||--o{ ORDER : places\n")
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	if !strings.Contains(svg, "Customer") || !strings.Contains(svg, "places") {
		t.Error("ER alias or relation label missing")
	}
}

func TestTimelineJourneyKanban(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"timeline", "timeline\n title History\n section 2020\n  Launch : first\n section 2021\n  Growth : second\n", []string{"History", "2020", "Launch", "first", "Growth", "second"}},
		{"journey", "journey\n title Day\n section Work\n  Code: 5: Me\n  Review: 3\n", []string{"Day", "Work", "Code", "Review", "Score 5", "Me"}},
		{"kanban", "kanban\n  Todo\n    [Write docs]\n  Done\n    [Ship]\n", []string{"Todo", "Write docs", "Done", "Ship"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scene, err := Render(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			svg := scene.SVG()
			for _, want := range tc.want {
				if !strings.Contains(svg, want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}

func TestGitGraph(t *testing.T) {
	scene, err := Render("gitGraph\n  commit id: \"a1\" tag: \"v1\"\n  branch develop\n  checkout develop\n  commit id: \"b1\"\n  checkout main\n  merge develop\n")
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	for _, want := range []string{"main", "develop", "a1", "v1", "b1"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
}

func TestGantt(t *testing.T) {
	scene, err := Render("gantt\n dateFormat YYYY-MM-DD\n section Work\n Task 1 :a1, 2024-01-01, 30d\n Task 2 :after a1, 10d\n")
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	for _, want := range []string{"Work", "Task 1", "Task 2"} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q", want)
		}
	}
}

func TestQuadrantXY(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
	}{
		{"quadrant", "quadrantChart\n title Reach\n x-axis Low --> High\n y-axis Low --> High\n quadrant-1 Expand\n A: [0.2,0.8]\n", []string{"Reach", "Expand", "A"}},
		{"xychart", "xychart-beta\n title Sales\n x-axis [jan, feb, mar]\n y-axis 0 --> 100\n bar [10, 40, 70]\n line [20, 50, 80]\n", []string{"Sales", "jan", "feb", "mar"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scene, err := Render(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			svg := scene.SVG()
			for _, want := range tc.want {
				if !strings.Contains(svg, want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}

func TestDataDiagrams(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
	}{
		{"sankey", "sankey-beta\n A,B,10\n B,C,5\n", []string{"A", "B", "C"}},
		{"packet", "packet-beta\n 0-15: \"Source\"\n 16-31: \"Dest\"\n", []string{"Source", "Dest"}},
		{"radar", "radar-beta\n axis A, B, C\n curve one{1,2,3}\n max 5\n", []string{"A", "B", "C", "one"}},
		{"treemap", "treemap-beta\n \"A\": 10\n \"B\": 20\n", []string{"A", "B", "10", "20"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scene, err := Render(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			svg := scene.SVG()
			for _, want := range tc.want {
				if !strings.Contains(svg, want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}

func TestDiagnosticError(t *testing.T) {
	_, err := Render("unknownDiagram\n  A --> B\n")
	if err == nil {
		t.Fatal("expected an error")
	}
	var diag *DiagnosticError
	if !errors.As(err, &diag) {
		t.Fatalf("error type = %T, want *DiagnosticError", err)
	}
	if diag.Type != "unknowndiagram" || diag.Line != 1 || diag.Message == "" {
		t.Errorf("diagnostic = %+v", diag)
	}
	if !strings.Contains(err.Error(), "line 1") {
		t.Errorf("error text = %q", err)
	}
}

func TestFlowchartIconAndMarkdownLabel(t *testing.T) {
	scene, err := Render("graph TD\n  A@{ shape: rect, label: \"**Bold** label\", icon: \"fa:user\" } --> B\n")
	if err != nil {
		t.Fatal(err)
	}
	svg := scene.SVG()
	if !strings.Contains(svg, "Bold label") || !strings.Contains(svg, ">U</text>") {
		t.Errorf("icon or cleaned markdown label missing")
	}
}

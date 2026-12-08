package mermaid

import "testing"

func TestAllDiagramTypesSmoke(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"flowchart", "flowchart TD\n A[Start] --> B[End]\n"},
		{"graph", "graph LR\n A --> B\n"},
		{"sequence", "sequenceDiagram\n A->>B: hello\n B-->>A: ok\n"},
		{"class", "classDiagram\n class A\n class B\n A --> B : uses\n"},
		{"state", "stateDiagram-v2\n [*] --> A\n A --> [*]\n"},
		{"er", "erDiagram\n A ||--o{ B : has\n"},
		{"pie", "pie\n \"A\": 1\n \"B\": 2\n"},
		{"timeline", "timeline\n section S\n 2020 : A\n"},
		{"journey", "journey\n section S\n Task: 5: Me\n"},
		{"kanban", "kanban\n Todo\n  Task\n"},
		{"gitgraph", "gitGraph\n commit\n branch dev\n checkout dev\n commit\n"},
		{"gantt", "gantt\n dateFormat YYYY-MM-DD\n section S\n Task: 2020-01-01, 2d\n"},
		{"quadrant", "quadrantChart\n x-axis Low --> High\n y-axis Low --> High\n A: [0.2, 0.3]\n"},
		{"xychart", "xychart-beta\n x-axis [a, b]\n y-axis 0 --> 10\n bar [1, 2]\n"},
		{"sankey", "sankey-beta\n A,B,1\n B,C,1\n"},
		{"packet", "packet-beta\n 0-7: \"byte\"\n"},
		{"radar", "radar-beta\n axis a, b, c\n curve c {1, 2, 3}\n"},
		{"treemap", "treemap-beta\n \"A\": 1\n \"B\": 2\n"},
		{"mindmap", "mindmap\n root\n  child\n"},
		{"zenuml", "zenuml\n A->B: hello\n"},
		{"eventmodeling", "eventmodeling\n tf 1 A\n"},
		{"wardley", "wardley-beta\n component A [0.5, 0.5]\n"},
		{"venn", "venn-beta\n set A\n set B\n union A,B[\"Both\"]\n"},
		{"cynefin", "cynefin-beta\n clear\n  A\n"},
		{"requirement", "requirementDiagram\n requirement r {\n id: 1\n text: x\n}\n"},
		{"architecture", "architecture-beta\n service A\n"},
		{"c4", "C4Context\n Person(a, \"A\")\n System(b, \"B\")\n Rel(a, b, \"Uses\")\n"},
		{"block", "block\n A\n B\n A --> B\n"},
		{"railroad", "railroad-beta\n a = \"x\" ;\n"},
		{"ishikawa", "ishikawa-beta\n A\n  B\n"},
		{"treeview", "treeview-beta\n A\n  B\n"},
		{"swimlane", "swimlane-beta\n A --> B\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scene, err := Render(tc.src)
			if err != nil {
				t.Fatalf("Render(%s) failed: %v", tc.name, err)
			}
			if scene.Width <= 0 || scene.Height <= 0 || len(scene.Texts) == 0 {
				t.Fatalf("%s produced an empty scene: %+v", tc.name, scene)
			}
		})
	}
}

package mermaid

import (
	"errors"
	"strings"
)

// Render parses Mermaid source and lays it out into a backend-independent
// scene. Supported diagram types are flowcharts (graph/flowchart),
// sequenceDiagram and classDiagram.
func Render(src string) (scene *Scene, err error) {
	defer func() {
		if r := recover(); r != nil {
			scene = nil
			err = diagnose("", headerLine(src), "render panic: %v", r)
		}
	}()
	pre, body := parsePreamble(strings.ReplaceAll(src, "\r\n", "\n"))
	body, accTitle, accDescr := stripAccessibility(body)
	if pre.Title == "" {
		pre.Title = accTitle
	}
	if pre.Description == "" {
		pre.Description = accDescr
	}
	lines := strings.Split(body, "\n")
	header := ""
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		header = line
		break
	}
	line := headerLine(src)
	if header == "" {
		return nil, diagnose("", line, "empty Mermaid source")
	}
	fields := strings.Fields(header)
	if len(fields) == 0 {
		return nil, diagnose("", line, "empty Mermaid source")
	}
	typ := strings.ToLower(fields[0])
	if gl, gt := garbageLine(body); gl > 0 {
		return nil, diagnose(diagType(typ), gl, "invalid syntax %q", gt)
	}
	if verr := validateDiagramSyntax(typ, body); verr != nil {
		return nil, verr
	}
	switch typ {
	case "graph", "flowchart":
		direction := "TD"
		if len(fields) > 1 {
			direction = fields[1]
		}
		scene, err = parseFlowchart(body, direction)
	case "sequencediagram", "sequence-diagram":
		scene, err = parseSequence(body)
	case "classdiagram", "class-diagram":
		scene, err = parseClass(body)
	case "statediagram", "statediagram-v2", "state-diagram", "state-diagram-v2":
		scene, err = parseState(body)
	case "erdiagram", "er-diagram":
		scene, err = parseER(body)
	case "pie":
		scene, err = parsePie(body)
	case "timeline":
		scene, err = parseTimeline(body)
	case "journey":
		scene, err = parseJourney(body)
	case "kanban":
		scene, err = parseKanban(body)
	case "gitgraph", "gitgraph:":
		scene, err = parseGitGraph(body, pre.MainBranch)
	case "swimlane-beta":
		direction := "TB"
		if len(fields) > 1 {
			direction = fields[1]
		}
		scene, err = parseFlowchart(body, direction)
	case "gantt":
		scene, err = parseGantt(body)
	case "quadrantchart", "quadrant-chart":
		scene, err = parseQuadrant(body)
	case "xychart", "xychart-beta":
		scene, err = parseXYChart(body)
	case "sankey", "sankey-beta":
		scene, err = parseSankey(body)
	case "packet", "packet-beta":
		scene, err = parsePacket(body)
	case "radar", "radar-beta":
		scene, err = parseRadar(body)
	case "treemap", "treemap-beta":
		scene, err = parseTreemap(body)
	case "mindmap", "treeview", "treeview-beta":
		scene, err = parseTree(body)
	case "zenuml":
		scene, err = parseZenUML(body)
	case "eventmodeling":
		scene, err = parseEventModeling(body)
	case "wardley", "wardley-beta":
		scene, err = parseWardley(body)
	case "venn", "venn-beta":
		scene, err = parseVenn(body)
	case "cynefin", "cynefin-beta":
		scene, err = parseCynefin(body)
	case "requirementdiagram", "requirement":
		scene, err = parseRequirement(body)
	case "architecture-beta", "architecture":
		scene, err = parseArchitecture(body)
	case "c4context", "c4container", "c4component", "c4dynamic", "c4deployment":
		scene, err = parseC4(body)
	case "block", "block-beta":
		scene, err = parseBlock(body)
	case "railroad", "railroad-beta", "railroad-ebnf-beta", "railroad-abnf-beta", "railroad-peg-beta":
		scene, err = parseRailroad(body)
	case "ishikawa", "ishikawa-beta":
		scene, err = parseIshikawa(body)
	case "...":
		scene = &Scene{Width: 40, Height: 20}
	default:
		return nil, diagnose(strings.ToLower(fields[0]), line, "unsupported Mermaid diagram type %q", fields[0])
	}
	if err != nil {
		var de *DiagnosticError
		if errors.As(err, &de) {
			if de.Type == "" {
				de.Type = strings.ToLower(fields[0])
			} else {
				de.Type = strings.ToLower(de.Type)
			}
			return nil, de
		}
		return nil, diagnose(strings.ToLower(fields[0]), line, "%v", err)
	}
	if pre.Title != "" && scene.Title == "" {
		scene.Title = pre.Title
	}
	if pre.Description != "" && scene.Description == "" {
		scene.Description = pre.Description
	}
	scene.Style = themeStyle(pre)
	scene.Colors = themePalette(pre)
	scene.Kind = strings.ToLower(fields[0])
	if pre.Title != "" {
		scene.Translate(0, 49)
		scene.Height += 49
		if strings.HasPrefix(scene.Kind, "state") {
			scene.Width += 5.5
		}
		scene.addText(Text{X: scene.Width / 2, Y: 24, Content: pre.Title, Size: 16, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	return scene, nil
}

func diagType(typ string) string {
	switch typ {
	case "graph":
		return "flowchart"
	case "statediagram-v2", "state-diagram", "state-diagram-v2":
		return "statediagram"
	case "class-diagram":
		return "classdiagram"
	case "er-diagram":
		return "erdiagram"
	}
	return typ
}

func headerLine(src string) int {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	inFront := false
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if i == 0 && line == "---" {
			inFront = true
			continue
		}
		if inFront {
			if line == "---" || line == "..." {
				inFront = false
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		return i + 1
	}
	return 1
}

// DiagramType returns the lower-case diagram keyword, or "" when the source
// has no header. YAML front matter and directives are ignored.
func DiagramType(src string) string {
	_, body := parsePreamble(strings.ReplaceAll(src, "\r\n", "\n"))
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		return strings.ToLower(fields[0])
	}
	return ""
}

// SVG renders Mermaid source directly to an inline SVG string.
func SVG(src string) (string, error) {
	scene, err := Render(src)
	if err != nil {
		return "", err
	}
	return scene.SVG(), nil
}

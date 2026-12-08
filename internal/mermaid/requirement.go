package mermaid

import "strings"

// parseRequirement renders requirement and element declarations including
// their id/text/risk/verifymethod/type/docRef fields. Requirement nodes use the
// entity shape so all attributes are visible in SVG and PDF.
func parseRequirement(src string) (*Scene, error) {
	p := newFlowParser()
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "requirementdiagram") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "classdef ") || strings.HasPrefix(lower, "class ") || strings.HasPrefix(lower, "style ") {
			handleStyleLine(p, line)
			continue
		}
		if (strings.HasPrefix(lower, "requirement ") || strings.HasPrefix(lower, "element ") ||
			strings.HasSuffix(lower, "requirement ") || strings.HasPrefix(lower, "functionalrequirement ") ||
			strings.HasPrefix(lower, "performancerequirement ") || strings.HasPrefix(lower, "interfacerequirement ") ||
			strings.HasPrefix(lower, "physicalrequirement ") || strings.HasPrefix(lower, "designconstraint ")) &&
			strings.HasSuffix(line, "{") {
			prefix := line[:strings.Index(line, " ")]
			if !strings.HasSuffix(strings.ToLower(prefix), "requirement") && !strings.EqualFold(prefix, "element") &&
				!strings.EqualFold(prefix, "designConstraint") {
				prefix = strings.Fields(line)[0]
			}
			name := strings.TrimSpace(strings.TrimSuffix(line[len(prefix):], "{"))
			if name == "" {
				return nil, diagnose("requirement", i+1, "declaration has no name")
			}
			name, class := splitStyleClass(unquote(name))
			n := p.node(name)
			if class != "" {
				n.classes = append(n.classes, class)
			}
			n.shape = shapeEntity
			n.label = name
			for i+1 < len(lines) {
				i++
				attr := strings.TrimSpace(lines[i])
				if attr == "}" {
					break
				}
				if attr == "" || strings.HasPrefix(attr, "%%") {
					continue
				}
				key, val, ok := strings.Cut(attr, ":")
				if ok {
					n.attrs = append(n.attrs, strings.TrimSpace(key)+": "+unquote(strings.TrimSpace(val)))
				} else {
					n.attrs = append(n.attrs, unquote(attr))
				}
			}
			if i >= len(lines) || strings.TrimSpace(lines[i]) != "}" {
				return nil, diagnose("requirement", i+1, "unterminated declaration %q", n.label)
			}
			continue
		}
		if idx := strings.Index(line, " - "); idx > 0 {
			left := strings.TrimSpace(line[:idx])
			rest := strings.TrimSpace(line[idx+3:])
			if arrow := strings.Index(rest, " -> "); arrow >= 0 {
				label := strings.TrimSpace(rest[:arrow])
				right := strings.TrimSpace(rest[arrow+4:])
				addRequirementEdge(p, left, right, label, false)
				continue
			}
		}
		if idx := strings.Index(line, " <- "); idx > 0 {
			left := strings.TrimSpace(line[:idx])
			rest := strings.TrimSpace(line[idx+4:])
			if dash := strings.Index(rest, " - "); dash >= 0 {
				label := strings.TrimSpace(rest[:dash])
				right := strings.TrimSpace(rest[dash+3:])
				addRequirementEdge(p, right, left, label, false)
				continue
			}
		}
		if idx := strings.Index(line, " -> "); idx > 0 {
			addRequirementEdge(p, strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+4:]), "", false)
			continue
		}
		if !strings.ContainsAny(line, "{}") && !strings.ContainsAny(line, " \t") {
			n := p.node(unquote(line))
			n.shape = shapeEntity
			n.label = unquote(line)
		}
	}
	if len(p.order) == 0 {
		return nil, diagnose("requirement", headerLine(src), "empty requirement diagram")
	}
	p.resolveStyles()
	p.measure()
	scene := p.layout("TB")
	scene.fit()
	return scene, nil
}

func addRequirementEdge(p *flowParser, fromName, toName, label string, reverse bool) {
	fromName = unquote(strings.TrimSpace(fromName))
	toName = unquote(strings.TrimSpace(toName))
	if fromName == "" || toName == "" {
		return
	}
	from, to := p.node(fromName), p.node(toName)
	from.shape, to.shape = shapeEntity, shapeEntity
	if from.label == "" {
		from.label = fromName
	}
	if to.label == "" {
		to.label = toName
	}
	if reverse {
		from, to = to, from
	}
	p.edges = append(p.edges, &flowEdge{from: from, to: to, label: label, arrow: true})
}

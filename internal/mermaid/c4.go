package mermaid

import (
	"strings"
)

// parseC4 keeps the C4 model hierarchy (boundaries), titles, declared labels
// and relations. Earlier versions treated every relationship endpoint as an
// independent node, which overwrote Person/System labels with their ids.
func parseC4(src string) (*Scene, error) {
	p := newFlowParser()
	var stack []*flowCluster
	title := ""
	lines := strings.Split(src, "\n")
	ensure := func(id, label string) *flowNode {
		id = unquote(strings.TrimSpace(id))
		n := p.node(id)
		n.shape = shapeEntity
		if n.label == "" || n.label == n.id {
			n.label = unquote(strings.TrimSpace(label))
		}
		if n.label == "" {
			n.label = id
		}
		if len(stack) > 0 && n.parent == "" && n.cluster == nil {
			n.parent = stack[len(stack)-1].id
		}
		return n
	}
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "c4") || strings.HasPrefix(lower, "update") || strings.HasPrefix(lower, "hide") {
			continue
		}
		if strings.HasPrefix(lower, "title ") {
			title = unquote(strings.TrimSpace(line[6:]))
			continue
		}
		if line == "}" {
			if len(stack) == 0 {
				return nil, diagnose("c4", i+1, "unexpected closing brace")
			}
			stack = stack[:len(stack)-1]
			continue
		}
		if open := strings.IndexByte(line, '('); open > 0 {
			fn := strings.TrimSpace(line[:open])
			fnLower := strings.ToLower(fn)
			args := c4Args(line)
			if len(args) == 0 {
				continue
			}
			if strings.HasSuffix(strings.TrimSpace(line), "{") {
				id, label := unquote(args[0]), unquote(args[0])
				if len(args) > 1 && args[1] != "" {
					label = unquote(args[1])
				}
				if len(args) > 2 && strings.TrimSpace(args[2]) != "" {
					label += " — " + unquote(args[2])
				}
				c := &flowCluster{id: "__sg_" + id, title: label}
				if len(stack) > 0 {
					c.parent = stack[len(stack)-1].id
				}
				c.node = &flowNode{id: c.id, label: c.title, shape: shapeRect, cluster: c, parent: c.parent, order: len(p.order)}
				p.clusters = append(p.clusters, c)
				p.clusterByID[id] = c
				p.clusterByID[c.id] = c
				p.nodes[c.id] = c.node
				p.order = append(p.order, c.node)
				stack = append(stack, c)
				continue
			}
			if strings.HasPrefix(fnLower, "rel") || strings.HasPrefix(fnLower, "birel") {
				if len(args) < 2 {
					return nil, diagnose("c4", i+1, "relation needs source and target")
				}
				from := ensure(args[0], args[0])
				to := ensure(args[1], args[1])
				label := ""
				if len(args) > 2 {
					label = unquote(args[2])
				}
				if len(args) > 3 && strings.TrimSpace(args[3]) != "" {
					label += "\n[" + unquote(args[3]) + "]"
				}
				if strings.HasPrefix(fnLower, "rel_back") {
					from, to = to, from
				}
				e := &flowEdge{from: from, to: to, label: label, arrow: true}
				if strings.HasPrefix(fnLower, "birel") {
					e.startArrow = true
				}
				p.edges = append(p.edges, e)
				continue
			}
			// C4 element: Person, System, Container, Component, Database, Queue...
			if len(args) >= 1 {
				id, label := unquote(args[0]), unquote(args[0])
				if len(args) >= 2 && strings.TrimSpace(args[1]) != "" {
					label = unquote(args[1])
				}
				n := ensure(id, label)
				for ai := 2; ai < len(args); ai++ {
					if v := strings.TrimSpace(args[ai]); v != "" {
						n.attrs = append(n.attrs, unquote(v))
					}
				}
			}
			// A boundary opening brace may share the same line.
			if strings.Contains(line, "{") {
				if len(stack) > 0 {
					// already pushed above
				}
			}
		}
	}
	if len(p.order) == 0 {
		return nil, diagnose("c4", headerLine(src), "empty C4 diagram")
	}
	p.measure()
	scene := p.layout("TB")
	scene.Title = title
	scene.fit()
	if title != "" {
		scene.Translate(0, 38)
		scene.Height += 38
		scene.addText(Text{X: scene.Width / 2, Y: 22, Content: title, Size: 16, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	return scene, nil
}

func c4Args(line string) []string {
	open := strings.IndexByte(line, '(')
	close := strings.LastIndexByte(line, ')')
	if open < 0 || close <= open {
		return nil
	}
	body := line[open+1 : close]
	var out []string
	var b strings.Builder
	quote := byte(0)
	for i := 0; i < len(body); i++ {
		c := body[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				b.WriteByte(c)
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case ',':
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	if strings.TrimSpace(b.String()) != "" {
		out = append(out, strings.TrimSpace(b.String()))
	}
	return out
}

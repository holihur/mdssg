package mermaid

import "strings"

func parseArchitecture(src string) (*Scene, error) {
	p := newFlowParser()
	groups := map[string]*flowCluster{}
	addGroup := func(id, label string) *flowCluster {
		c := &flowCluster{id: "__sg_" + id, title: label}
		c.node = &flowNode{id: c.id, label: label, shape: shapeRect, cluster: c, order: len(p.order)}
		p.clusters = append(p.clusters, c)
		p.clusterByID[id] = c
		p.nodes[c.id] = c.node
		p.order = append(p.order, c.node)
		return c
	}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "architecture") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "group ") {
			rest := strings.TrimSpace(line[len("group "):])
			id, label := archIDLabel(rest)
			if id != "" {
				groups[id] = addGroup(id, label)
			}
			continue
		}
		if strings.HasPrefix(lower, "junction ") {
			id := strings.TrimSpace(line[len("junction "):])
			n := p.node(id)
			n.hidden = true
			n.shape = shapeText
			n.label = ""
			continue
		}
		if strings.HasPrefix(lower, "service ") {
			rest := strings.TrimSpace(line[len("service "):])
			in := ""
			if idx := strings.Index(strings.ToLower(rest), " in "); idx >= 0 {
				in = strings.TrimSpace(rest[idx+4:])
				rest = strings.TrimSpace(rest[:idx])
			}
			id, label := archIDLabel(rest)
			n := p.node(id)
			n.shape = shapeRect
			n.label = label
			if g := groups[in]; g != nil {
				n.parent = g.id
			}
			continue
		}
		if idx := strings.Index(line, "--"); idx >= 0 {
			left := strings.TrimSpace(line[:idx])
			right := strings.TrimSpace(line[idx+2:])
			if c := strings.IndexByte(left, ':'); c >= 0 {
				left = strings.TrimSpace(left[:c])
			}
			if c := strings.IndexByte(right, ':'); c >= 0 {
				right = strings.TrimSpace(right[c+1:])
			}
			if left != "" && right != "" {
				from, to := p.node(left), p.node(right)
				from.shape, to.shape = shapeRect, shapeRect
				p.edges = append(p.edges, &flowEdge{from: from, to: to, arrow: true})
			}
		}
	}
	if len(p.order) == 0 {
		return nil, errEmpty("architecture")
	}
	p.measure()
	scene := p.layout("TB")
	scene.fit()
	return scene, nil
}

func archIDLabel(rest string) (string, string) {
	if open := strings.IndexByte(rest, '('); open >= 0 {
		id := strings.TrimSpace(rest[:open])
		label := id
		if lb := strings.IndexByte(rest[open:], '['); lb >= 0 {
			lb += open
			if rb := strings.IndexByte(rest[lb:], ']'); rb >= 0 {
				label = strings.TrimSpace(rest[lb+1 : lb+rb])
			}
		}
		return unquote(id), unquote(label)
	}
	fields := strings.Fields(rest)
	if len(fields) > 0 {
		return unquote(fields[0]), unquote(rest)
	}
	return "", ""
}

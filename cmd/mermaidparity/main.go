// Command mermaidparity compares Go-rendered scene geometry with an official
// Mermaid SVG reference for supported node-id patterns. Geometry is
// layout-relative: node centers are normalized by their own bounding box.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"mdssg/internal/mermaid"
)

type refNode struct {
	x, y float64
}

var (
	viewBoxRE  = regexp.MustCompile(`viewBox="([-\d.]+) ([-\d.]+) ([-\d.]+) ([-\d.]+)"`)
	edgeIDRE   = regexp.MustCompile(`id="(?:my-svg-)?((?:L[_-]|id_|edge\d+|e\d+)[^"]*)"`)
	edgeTailRE = regexp.MustCompile(`_\d+$`)
	edgeLblRE  = regexp.MustCompile(`(?s)<g[^>]*class="edgeLabel"[^>]*>(.*?)</g>`)
	noteLblRE  = regexp.MustCompile(`class="label noteLabel"`)
	erEdgeRE   = regexp.MustCompile(`^id_entity-(.+?)-\d+_entity-(.+?)-\d+_\d+$`)
	tagRE      = regexp.MustCompile(`<[^>]+>`)
	flowRE     = regexp.MustCompile(`<g class="[^"]*node[^"]*"[^>]*id="[^"]*-flowchart-([^"]+?)-\d+"[^>]*transform="translate\(([-\d.]+),\s*([-\d.]+)\)"`)
	classRE    = regexp.MustCompile(`<g class="[^"]*node[^"]*"[^>]*id="[^"]*-classId-([^"]+?)-\d+"[^>]*transform="translate\(([-\d.]+),\s*([-\d.]+)\)"`)
	stateRE    = regexp.MustCompile(`<g class="[^"]*node[^"]*"[^>]*id="[^"]*-state-([^"]+?)-\d+"[^>]*transform="translate\(([-\d.]+),\s*([-\d.]+)\)"`)
	entityRE   = regexp.MustCompile(`<g class="[^"]*node[^"]*"[^>]*id="[^"]*-entity-([^"]+?)-\d+"[^>]*transform="translate\(([-\d.]+),\s*([-\d.]+)\)"`)
)

func main() {
	srcPath := flag.String("src", "", "Mermaid source file")
	refPath := flag.String("ref", "", "official SVG reference")
	tolerance := flag.Float64("tol", 0.05, "maximum normalized node-center error")
	failOnError := flag.Bool("fail", false, "exit non-zero on topology or geometry failures")
	topologyOnly := flag.Bool("topology", false, "exit non-zero only on topology mismatches")
	flag.Parse()
	if *srcPath == "" || *refPath == "" {
		fmt.Fprintln(os.Stderr, "usage: mermaidparity -src file.mmd -ref file.svg [-tol 0.05] [-fail|-topology]")
		os.Exit(2)
	}
	src, err := os.ReadFile(*srcPath)
	if err != nil {
		fatal(err)
	}
	scene, err := mermaid.Render(string(src))
	if err != nil {
		fatal(err)
	}
	svg, err := os.ReadFile(*refPath)
	if err != nil {
		fatal(err)
	}
	if !viewBoxRE.Match(svg) {
		fatal(fmt.Errorf("reference SVG has no viewBox"))
	}
	refs := map[string]refNode{}
	for _, re := range []*regexp.Regexp{flowRE, classRE, stateRE, entityRE} {
		for _, mm := range re.FindAllSubmatch(svg, -1) {
			x, _ := strconv.ParseFloat(string(mm[2]), 64)
			y, _ := strconv.ParseFloat(string(mm[3]), 64)
			refs[normNodeID(string(mm[1]))] = refNode{x: x, y: y}
		}
	}
	if len(refs) == 0 {
		fatal(fmt.Errorf("no official nodes matched"))
	}
	ours := map[string]mermaid.SceneNode{}
	for _, n := range scene.Nodes {
		ours[normNodeID(n.ID)] = n
	}
	refEdgeIDs := map[string]bool{}
	for _, mm := range edgeIDRE.FindAllSubmatch(svg, -1) {
		refEdgeIDs[string(mm[1])] = true
	}
	refLabels := 0
	for _, mm := range edgeLblRE.FindAllSubmatch(svg, -1) {
		text := strings.TrimSpace(htmlUnescape(string(tagRE.ReplaceAll(mm[1], []byte(" ")))))
		if text != "" {
			refLabels++
		}
	}
	ourLabels := 0
	for _, e := range scene.Edges {
		if strings.TrimSpace(e.Label) != "" {
			ourLabels++
		}
	}
	refNotes := len(noteLblRE.FindAll(svg, -1))
	ourNotes := len(scene.Notes)
	refPairs := map[string]bool{}
	if scene.Kind == "flowchart" || scene.Kind == "graph" || scene.Kind == "classdiagram" {
		for id := range refEdgeIDs {
			if a, b, ok := splitOfficialEdge(id, refs); ok {
				refPairs[a+"\x00"+b] = true
			}
		}
	}
	if strings.HasPrefix(scene.Kind, "erdiagram") {
		for id := range refEdgeIDs {
			if m := erEdgeRE.FindStringSubmatch(id); len(m) == 3 {
				refPairs[m[1]+"\x00"+m[2]] = true
			}
		}
	}
	ourPairs := map[string]bool{}
	for _, e := range scene.Edges {
		ourPairs[normNodeID(e.From)+"\x00"+normNodeID(e.To)] = true
	}
	connRef, connMatch := 0, 0
	for p := range refPairs {
		connRef++
		if ourPairs[p] {
			connMatch++
		}
	}
	// Compare layout-relative node positions. Canvas margins and note
	// widgets differ between Mermaid and this renderer, so normalize each
	// axis by the node bounding box before measuring the error.
	oursMinX, oursMaxX, oursMinY, oursMaxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	refMinX, refMaxX, refMinY, refMaxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	common := make(map[string]bool)
	for id, n := range ours {
		r, ok := refs[id]
		if !ok {
			continue
		}
		common[id] = true
		oursMinX, oursMaxX = math.Min(oursMinX, n.X), math.Max(oursMaxX, n.X)
		oursMinY, oursMaxY = math.Min(oursMinY, n.Y), math.Max(oursMaxY, n.Y)
		refMinX, refMaxX = math.Min(refMinX, r.x), math.Max(refMaxX, r.x)
		refMinY, refMaxY = math.Min(refMinY, r.y), math.Max(refMaxY, r.y)
	}
	maxErr, sum, count := 0.0, 0.0, 0
	missing, extra := 0, 0
	var worst string
	norm := func(v, min, max float64) float64 {
		if max-min < 0.000001 {
			return 0.5
		}
		return (v - min) / (max - min)
	}
	for id := range ours {
		if _, ok := refs[id]; !ok {
			extra++
		}
	}
	for id, r := range refs {
		n, ok := ours[id]
		if !ok || !common[id] {
			missing++
			continue
		}
		dx := math.Abs(norm(n.X, oursMinX, oursMaxX) - norm(r.x, refMinX, refMaxX))
		dy := math.Abs(norm(n.Y, oursMinY, oursMaxY) - norm(r.y, refMinY, refMaxY))
		e := math.Max(dx, dy)
		sum += e
		count++
		if e > maxErr {
			maxErr, worst = e, id
		}
	}
	if count == 0 {
		fatal(fmt.Errorf("no common node ids"))
	}
	fmt.Printf("bbox-normalized nodes %d/%d matched (missing %d, extra %d); edges ref=%d ours=%d; labels ref=%d ours=%d; notes ref=%d ours=%d; connectivity %d/%d; max=%.3f%% (%s) mean=%.3f%%; tolerance=%.1f%%\n",
		count, len(refs), missing, extra, len(refEdgeIDs), len(scene.Edges), refLabels, ourLabels,
		refNotes, ourNotes, connMatch, connRef, 100*maxErr, worst, 100*sum/float64(count), 100**tolerance)
	topoOK := missing == 0 && extra == 0 && len(refEdgeIDs) == len(scene.Edges) && refLabels == ourLabels && refNotes == ourNotes && (connRef == 0 || connMatch == connRef)
	if topoOK {
		fmt.Println("topology ok")
	} else {
		fmt.Println("topology mismatch")
	}
	if *topologyOnly && !topoOK {
		os.Exit(1)
	}
	if *failOnError && (!topoOK || maxErr > *tolerance) {
		os.Exit(1)
	}
}

func splitOfficialEdge(id string, nodes map[string]refNode) (string, string, bool) {
	id = strings.TrimPrefix(id, "my-svg-")
	for _, prefix := range []string{"L_", "L-", "id_"} {
		if strings.HasPrefix(id, prefix) {
			id = strings.TrimPrefix(id, prefix)
			break
		}
	}
	id = edgeTailRE.ReplaceAllString(id, "")
	for i := 1; i < len(id); i++ {
		if id[i] != '_' && id[i] != '-' {
			continue
		}
		a, b := id[:i], id[i+1:]
		if _, ok := nodes[a]; ok {
			if _, ok := nodes[b]; ok {
				return a, b, true
			}
		}
	}
	return "", "", false
}

func htmlUnescape(s string) string {
	return strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&#39;", "'", "&quot;", "\"").Replace(s)
}

func normNodeID(id string) string {
	switch id {
	case "root_start":
		return "__start"
	case "root_end":
		return "__end"
	}
	return id
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(2)
}

var _ = strings.TrimSpace

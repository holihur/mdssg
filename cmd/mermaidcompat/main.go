// Command mermaidcompat reports how much of a frozen Mermaid corpus the Go
// renderer handles. It is a development and CI tool, not part of the site
// build.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"mdssg/internal/mermaid"
)

type typeStat struct {
	Pass  int `json:"pass"`
	Total int `json:"total"`
}

type failure struct {
	File  string `json:"file"`
	Type  string `json:"type"`
	Error string `json:"error"`
}

type report struct {
	Total    int                 `json:"total"`
	Passed   int                 `json:"passed"`
	Failed   int                 `json:"failed"`
	Percent  float64             `json:"percent"`
	Types    map[string]typeStat `json:"types"`
	Failures []failure           `json:"failures,omitempty"`
}

func main() {
	asJSON := flag.Bool("json", false, "emit JSON instead of text")
	verbose := flag.Bool("v", false, "list failures")
	failOnError := flag.Bool("fail", false, "exit 1 when any diagram fails")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: mermaidcompat [-json] [-v] [-fail] <corpus-dir>")
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	dir := flag.Arg(0)
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	rep := report{Types: make(map[string]typeStat)}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".mmd") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		src := strings.TrimSpace(string(data))
		typ := mermaid.DiagramType(src)
		if typ == "" {
			typ = "(none)"
		}
		stat := rep.Types[typ]
		stat.Total++
		rep.Total++
		if _, err := mermaid.Render(src); err != nil {
			rep.Failed++
			rep.Failures = append(rep.Failures, failure{File: entry.Name(), Type: typ, Error: err.Error()})
		} else {
			rep.Passed++
			stat.Pass++
		}
		rep.Types[typ] = stat
	}
	if rep.Total > 0 {
		rep.Percent = 100 * float64(rep.Passed) / float64(rep.Total)
	}
	sort.Slice(rep.Failures, func(i, j int) bool { return rep.Failures[i].File < rep.Failures[j].File })

	if *asJSON {
		out, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(out))
	} else {
		fmt.Printf("total %d pass %d (%.1f%%)\n", rep.Total, rep.Passed, rep.Percent)
		keys := make([]string, 0, len(rep.Types))
		for k := range rep.Types {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			a, b := rep.Types[keys[i]], rep.Types[keys[j]]
			if a.Total != b.Total {
				return a.Total > b.Total
			}
			return keys[i] < keys[j]
		})
		for _, k := range keys {
			s := rep.Types[k]
			fmt.Printf("%-24s %4d/%-4d %5.1f%%\n", k, s.Pass, s.Total, 100*float64(s.Pass)/float64(s.Total))
		}
		if *verbose {
			for _, f := range rep.Failures {
				fmt.Printf("FAIL %-12s %-24s %s\n", f.File, f.Type, f.Error)
			}
		}
	}
	if *failOnError && rep.Failed > 0 {
		os.Exit(1)
	}
}

package markdown

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The fixture is the example set from CommonMark 0.31.2:
// https://spec.commonmark.org/0.31.2/spec.json
type commonMarkExample struct {
	Markdown string `json:"markdown"`
	HTML     string `json:"html"`
	Example  int    `json:"example"`
	Section  string `json:"section"`
}

var (
	specHeadingID = regexp.MustCompile(`<h([1-6]) id="[^"]*"`)
	specAnchor    = regexp.MustCompile(`<a class="heading-anchor"[^>]*>#</a>`)
	specToken     = regexp.MustCompile(`<span class="tok-[^"]*">`)
)

func normalizeSpecHTML(s string, actual bool) string {
	if actual {
		s = specHeadingID.ReplaceAllString(s, "<h$1")
		s = specAnchor.ReplaceAllString(s, "")
		for specToken.MatchString(s) {
			s = specToken.ReplaceAllString(s, "")
			s = strings.Replace(s, "</span>", "", 1)
		}
	}
	s = strings.ReplaceAll(s, "<br />", "<br>")
	s = strings.ReplaceAll(s, "<hr />", "<hr>")
	s = regexp.MustCompile(`<img([^>]*?) />`).ReplaceAllString(s, `<img$1>`)
	return s
}

func TestCommonMarkConformance(t *testing.T) {
	b, err := os.ReadFile("testdata/commonmark-0.31.2.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []commonMarkExample
	if err := json.Unmarshal(b, &examples); err != nil {
		t.Fatal(err)
	}
	pass := 0
	for _, ex := range examples {
		got := normalizeSpecHTML(Render(ex.Markdown), true)
		want := normalizeSpecHTML(ex.HTML, false)
		if got == want {
			pass++
		}
	}
	rate := float64(pass) * 100 / float64(len(examples))
	t.Logf("CommonMark 0.31.2: %d/%d = %.1f%%", pass, len(examples), rate)
	if pass != len(examples) {
		t.Fatalf("CommonMark conformance %d/%d; want 652/652", pass, len(examples))
	}
}

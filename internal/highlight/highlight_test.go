package highlight

import (
	"strings"
	"testing"
)

func TestUnsupportedIsEscaped(t *testing.T) {
	got := Render(`<script>alert("x")</script>`, "text")
	if got != `&lt;script&gt;alert("x")&lt;/script&gt;` {
		t.Errorf("got %q", got)
	}
	if Supported("text") {
		t.Error("text should not be supported")
	}
	if !Supported("Go") || !Supported("{.go}") || !Supported("javascript") {
		t.Error("language aliases should be supported")
	}
}

func TestGo(t *testing.T) {
	out := Render("func main() {\n\tx := \"hi\" // c\n}", "go")
	for _, want := range []string{
		`<span class="tok-keyword">func</span>`,
		`<span class="tok-function">main</span>`,
		`<span class="tok-string">"hi"</span>`,
		`<span class="tok-comment">// c</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("go output missing %s\n%s", want, out)
		}
	}
}

func TestJavaScript(t *testing.T) {
	out := Render("const x = true; // hi\nconsole.log(x);", "js")
	for _, want := range []string{
		`<span class="tok-keyword">const</span>`,
		`<span class="tok-literal">true</span>`,
		`<span class="tok-comment">// hi</span>`,
		`<span class="tok-builtin">console</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("js output missing %s\n%s", want, out)
		}
	}
}

func TestPython(t *testing.T) {
	out := Render("def f(x):\n    # comment\n    return print(x)", "py")
	for _, want := range []string{
		`<span class="tok-keyword">def</span>`,
		`<span class="tok-function">f</span>`,
		`<span class="tok-comment"># comment</span>`,
		`<span class="tok-keyword">return</span>`,
		`<span class="tok-builtin">print</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("python output missing %s\n%s", want, out)
		}
	}
}

func TestJSON(t *testing.T) {
	out := Render(`{"name": "site", "count": 2, "ok": true}`, "json")
	for _, want := range []string{
		`<span class="tok-property">"name"</span>`,
		`<span class="tok-string">"site"</span>`,
		`<span class="tok-number">2</span>`,
		`<span class="tok-literal">true</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("json output missing %s\n%s", want, out)
		}
	}
}

func TestShell(t *testing.T) {
	out := Render("echo $HOME # comment\ncd /tmp", "bash")
	for _, want := range []string{
		`<span class="tok-builtin">echo</span>`,
		`<span class="tok-variable">$HOME</span>`,
		`<span class="tok-comment"># comment</span>`,
		`<span class="tok-builtin">cd</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("shell output missing %s\n%s", want, out)
		}
	}
}

func TestHTML(t *testing.T) {
	out := Render(`<div class="box">hi</div><script>const a = 1;</script>`, "html")
	for _, want := range []string{
		`<span class="tok-tag">div</span>`,
		`<span class="tok-attr">class</span>`,
		`<span class="tok-string">"box"</span>`,
		`<span class="tok-keyword">const</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("html output missing %s\n%s", want, out)
		}
	}
}

func TestCSS(t *testing.T) {
	out := Render(".box { color: #fff; margin: 0 auto; }", "css")
	for _, want := range []string{
		`<span class="tok-tag">.box</span>`,
		`<span class="tok-property">color</span>`,
		`<span class="tok-number">#fff</span>`,
		`<span class="tok-property">margin</span>`,
		`<span class="tok-literal">auto</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("css output missing %s\n%s", want, out)
		}
	}
}

func TestSQL(t *testing.T) {
	out := Render("SELECT * FROM users WHERE id = 1;", "sql")
	for _, want := range []string{
		`<span class="tok-keyword">SELECT</span>`,
		`<span class="tok-keyword">FROM</span>`,
		`<span class="tok-keyword">WHERE</span>`,
		`<span class="tok-number">1</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("sql output missing %s\n%s", want, out)
		}
	}
}

func TestYAML(t *testing.T) {
	out := Render("name: \"site\"\n# comment\nenabled: true\n", "yaml")
	for _, want := range []string{
		`<span class="tok-property">name</span>`,
		`<span class="tok-string">"site"</span>`,
		`<span class="tok-comment"># comment</span>`,
		`<span class="tok-literal">true</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("yaml output missing %s\n%s", want, out)
		}
	}
}

func TestTOML(t *testing.T) {
	out := Render("[site]\ntitle = \"x\"\n", "toml")
	for _, want := range []string{
		`<span class="tok-tag">[site]</span>`,
		`<span class="tok-property">title </span>`,
		`<span class="tok-string">"x"</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("toml output missing %s\n%s", want, out)
		}
	}
}

func TestDiff(t *testing.T) {
	out := Render("+added\n-removed\n@@ -1 +1 @@\n", "diff")
	for _, want := range []string{
		`<span class="tok-added">+added`,
		`<span class="tok-deleted">-removed`,
		`<span class="tok-meta">@@`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("diff output missing %s\n%s", want, out)
		}
	}
}

func TestEscapingInsideTokens(t *testing.T) {
	out := Render(`let s = "<b>&";`, "js")
	if strings.Contains(out, "<b>") {
		t.Errorf("raw HTML leaked: %s", out)
	}
	if !strings.Contains(out, `&lt;b&gt;&amp;`) {
		t.Errorf("token text not escaped: %s", out)
	}
}

func TestSpans(t *testing.T) {
	code := "package main\n\n// hi\nvar x = \"a&b\"\n"
	spans := Spans(code, "go")
	var b strings.Builder
	classes := map[string]bool{}
	for _, sp := range spans {
		b.WriteString(sp.Text)
		if sp.Class != "" {
			classes[sp.Class] = true
		}
	}
	if b.String() != code {
		t.Errorf("spans lost text:\n got: %q\nwant: %q", b.String(), code)
	}
	for _, want := range []string{"keyword", "comment", "string"} {
		if !classes[want] {
			t.Errorf("missing %q span", want)
		}
	}
	if !strings.Contains(b.String(), `"a&b"`) {
		t.Error("entities were not decoded")
	}
	// Unknown languages still yield a single plain span.
	plain := Spans("<x>", "unknown")
	if len(plain) != 1 || plain[0].Class != "" || plain[0].Text != "<x>" {
		t.Errorf("unknown language spans = %+v", plain)
	}
}

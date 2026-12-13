package highlight

import (
	"strings"
	"testing"
)

func TestUnsupportedIsEscaped(t *testing.T) {
	got := Render(`<script>alert("x")</script>`, "text")
	if got != `&lt;script&gt;alert(&quot;x&quot;)&lt;/script&gt;` {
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
		`<span class="tok-string">&quot;hi&quot;</span>`,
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
		`<span class="tok-property">&quot;name&quot;</span>`,
		`<span class="tok-string">&quot;site&quot;</span>`,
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
		`<span class="tok-string">&quot;box&quot;</span>`,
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
		`<span class="tok-string">&quot;site&quot;</span>`,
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
		`<span class="tok-string">&quot;x&quot;</span>`,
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

func TestDockerfile(t *testing.T) {
	code := `# syntax=docker/dockerfile:1
FROM golang:1.27 AS build
ARG VERSION=dev
RUN echo $VERSION
RUN go build -ldflags "-X main.version=$VERSION" -o /out/app .
COPY --from=build /out/app /app
CMD ["/app"]
`
	out := Render(code, "dockerfile")
	for _, want := range []string{
		`<span class="tok-comment"># syntax=docker/dockerfile:1</span>`,
		`<span class="tok-keyword">FROM</span>`,
		`<span class="tok-keyword">AS</span>`,
		`<span class="tok-property">VERSION</span>`,
		`<span class="tok-variable">$VERSION</span>`,
		`<span class="tok-attr">--from=build</span>`,
		`<span class="tok-punct">[</span>`,
		`<span class="tok-string">&quot;/app&quot;</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("dockerfile output missing %s\n%s", want, out)
		}
	}
	for _, alias := range []string{"docker", "containerfile", "Dockerfile"} {
		if !Supported(alias) {
			t.Errorf("%s should be supported", alias)
		}
	}
}

func TestWAT(t *testing.T) {
	code := `(module
  ;; log
  (import "env" "log" (func $log (param i32)))
  (; outer (; nested ;) ;)
  (func $add (param $a i32) (param $b i32) (result i32)
    local.get $a
    i32.const 0x10
    i32.add)
  (export "add" (func $add))
)`
	out := Render(code, "wat")
	for _, want := range []string{
		`<span class="tok-keyword">module</span>`,
		`<span class="tok-comment">;; log</span>`,
		`<span class="tok-string">&quot;env&quot;</span>`,
		`<span class="tok-variable">$log</span>`,
		`<span class="tok-type">i32</span>`,
		`<span class="tok-builtin">local.get</span>`,
		`<span class="tok-builtin">i32.add</span>`,
		`<span class="tok-number">0x10</span>`,
		`<span class="tok-comment">(; outer (; nested ;) ;)</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("wat output missing %s\n%s", want, out)
		}
	}
	for _, alias := range []string{"wast", "webassembly"} {
		if !Supported(alias) {
			t.Errorf("%s should be supported", alias)
		}
	}
}

func TestWIT(t *testing.T) {
	code := `package example:adder;

// interface comment
interface math {
  type point = record { x: u32, y: u32 }
  add: func(a: u32, b: u32) -> u32;
}

world adder {
  import wasi:clocks/wall-clock@0.2.0;
  export math;
}`
	out := Render(code, "wit")
	for _, want := range []string{
		`<span class="tok-keyword">package</span>`,
		`<span class="tok-type">example:adder</span>`,
		`<span class="tok-comment">// interface comment</span>`,
		`<span class="tok-keyword">interface</span>`,
		`<span class="tok-function">add</span>`,
		`<span class="tok-keyword">func</span>`,
		`<span class="tok-type">u32</span>`,
		`<span class="tok-keyword">record</span>`,
		`<span class="tok-property">x</span>`,
		`<span class="tok-operator">-&gt;</span>`,
		`<span class="tok-meta">@0.2.0</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("wit output missing %s\n%s", want, out)
		}
	}
	if !Supported("wit") {
		t.Error("wit should be supported")
	}
}

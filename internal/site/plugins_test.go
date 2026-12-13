package site

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPluginRendersPNG(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "qr.png")
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.Set(x, y, color.RGBA{R: 20, G: 80, B: 160, A: 255})
		}
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pngPath, pngData.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{
  "title": "Plugin",
  "baseURL": "",
  "pdf": false,
  "plugins": {
    "qrcode": {
      "command": "/bin/cat",
      "args": ["`+pngPath+`"],
      "format": "png",
      "input": "stdin",
      "width": 180
    }
  }
}`)
	writeTestFile(t, filepath.Join(dir, "content", "qr.md"), "---\ntitle: QR\n---\n\nBefore.\n\n```qrcode\nhttps://example.com\n```\n\nAfter.\n")

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "qr", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{
		`class="plugin-output"`,
		`data:image/png;base64,`,
		`alt="qrcode: https://example.com"`,
		`style="max-width:180px"`,
		`Before.`,
		`After.`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("plugin page missing %q", want)
		}
	}
	if strings.Contains(html, "language-qrcode") {
		t.Error("plugin code block should be replaced, not highlighted")
	}
	if _, err := os.Stat(filepath.Join(dir, ".mdssg", "plugins")); err != nil {
		t.Errorf("plugin cache directory missing: %v", err)
	}
}

func TestPluginTextAndSVG(t *testing.T) {
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "icon.svg")
	writeTestFile(t, svgPath, `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	writeTestFile(t, filepath.Join(dir, "content", "text.md"), "---\ntitle: Text\n---\n\n```echo\nhello plugin\n```\n")
	writeTestFile(t, filepath.Join(dir, "content", "svg.md"), "---\ntitle: SVG\n---\n\n```svg\nignored\n```\n")
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{
  "title": "Plugin",
  "baseURL": "",
  "pdf": false,
  "plugins": {
    "echo": {"command": "/bin/cat", "format": "text"},
    "svg": {"command": "/bin/cat", "args": ["`+svgPath+`"], "format": "svg"}
  }
}`)

	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "text", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), `<pre class="plugin-output plugin-text"><code>hello plugin`) {
		t.Errorf("text plugin output missing: %s", text)
	}
	svg, err := os.ReadFile(filepath.Join(cfg.OutputPath(), "posts", "svg", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "data:image/svg+xml;base64,") {
		t.Errorf("svg plugin output missing: %s", svg)
	}
}

func TestPluginErrors(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "content", "bad.md"), "---\ntitle: Bad\n---\n\n```qrcode\nhello\n```\n")
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{"title":"Plugin","baseURL":"","plugins":{"qrcode":{"command":"./missing","format":"png"}}}`)
	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildSite(cfg, BuildOptions{})
	if err == nil || !strings.Contains(err.Error(), `plugin "qrcode"`) {
		t.Fatalf("missing plugin binary should fail the build with its name, got %v", err)
	}

	writeTestFile(t, siteJSON, `{"title":"Plugin","baseURL":"","plugins":{"qrcode":{"command":"/bin/cat","format":"nope"}}}`)
	if _, err := LoadConfig(siteJSON); err == nil || !strings.Contains(err.Error(), "format must be") {
		t.Fatalf("invalid format should fail config validation, got %v", err)
	}
}

func TestPluginSVGFailsPDF(t *testing.T) {
	font := "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
	if _, err := os.Stat(font); err != nil {
		t.Skip("DejaVu test font not available")
	}
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "icon.svg")
	writeTestFile(t, svgPath, `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	writeTestFile(t, filepath.Join(dir, "content", "qr.md"), "---\ntitle: QR\n---\n\n```qrcode\nhello\n```\n")
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{
  "title": "Plugin",
  "baseURL": "",
  "pdfFont": "`+font+`",
  "plugins": {"qrcode": {"command": "/bin/cat", "args": ["`+svgPath+`"], "format": "svg"}}
}`)
	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildSite(cfg, BuildOptions{})
	if err == nil || !strings.Contains(err.Error(), "cannot be embedded in PDF") {
		t.Fatalf("SVG must produce a clear PDF error, got %v", err)
	}
}

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestPluginCacheReusesOutput(t *testing.T) {
	dir := t.TempDir()
	counter := filepath.Join(dir, "count")
	script := filepath.Join(dir, "count.sh")
	writeExecutable(t, script, `#!/bin/sh
cat >/dev/null
echo x >> "`+counter+`"
printf '<svg xmlns="http://www.w3.org/2000/svg"></svg>'
`)
	siteJSON := filepath.Join(dir, "site.json")
	writeTestFile(t, siteJSON, `{
  "title": "Plugin",
  "baseURL": "",
  "pdf": false,
  "plugins": {"qr": {"command": "./count.sh", "format": "svg"}}
}`)
	writeTestFile(t, filepath.Join(dir, "content", "qr.md"), "---\ntitle: QR\n---\n\n```qr\nhello\n```\n")
	cfg, err := LoadConfig(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := BuildSite(cfg, BuildOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(counter)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(data), "x"); got != 1 {
		t.Fatalf("plugin ran %d times, want 1 with cache", got)
	}
}

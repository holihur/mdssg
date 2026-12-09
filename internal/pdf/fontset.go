package pdf

import (
	"fmt"
	"os"
)

// fontSet picks the best font per character: a Latin sans for body text, a
// CJK font for Chinese/Japanese/Korean glyphs, and a monospace font for code.
// The font passed to NewExporter is always kept as the CJK fallback, so custom
// fonts continue to work even when the optional Latin fonts are absent.
type fontSet struct {
	body  *Font
	cjk   *Font
	mono  *Font
	all   []*Font
	name  map[*Font]string
	files []string
}

var latinFontCandidates = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
	"/System/Library/Fonts/Helvetica.ttc",
	`C:\Windows\Fonts\segoeui.ttf`,
	`C:\Windows\Fonts\arial.ttf`,
}

var monoFontCandidates = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
	"/System/Library/Fonts/Menlo.ttc",
	`C:\Windows\Fonts\consola.ttf`,
}

var cjkFontCandidates = []string{
	"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
	"/System/Library/Fonts/PingFang.ttc",
	`C:\Windows\Fonts\msyh.ttc`,
}

func loadFirstFont(paths []string, skip string) (*Font, string) {
	for _, path := range paths {
		if path == skip {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		if font, err := LoadFont(path); err == nil {
			return font, path
		}
	}
	return nil, ""
}

func hasCJK(f *Font) bool {
	return f != nil && (f.HasRune('中') || f.HasRune('日') || f.HasRune('한'))
}

func newFontSet(primary *Font, primaryPath string) *fontSet {
	fs := &fontSet{name: make(map[*Font]string)}
	latin, latinPath := loadFirstFont(latinFontCandidates, primaryPath)
	mono, monoPath := loadFirstFont(monoFontCandidates, primaryPath)
	cjkPath := primaryPath

	switch {
	case hasCJK(primary) && latin != nil:
		fs.body = latin
		fs.cjk = primary
	case hasCJK(primary):
		fs.body = primary
		fs.cjk = primary
	default:
		fs.body = primary
		fs.cjk = primary
		if fallback, path := loadFirstFont(cjkFontCandidates, primaryPath); fallback != nil {
			fs.cjk = fallback
			cjkPath = path
		}
	}
	fs.mono = mono
	if fs.mono == nil {
		fs.mono = fs.body
	}

	seenPath := make(map[string]bool)
	addPath := func(path string) {
		if path == "" || seenPath[path] {
			return
		}
		seenPath[path] = true
		fs.files = append(fs.files, path)
	}
	addPath(primaryPath)
	if latin != nil {
		addPath(latinPath)
	}
	if mono != nil {
		addPath(monoPath)
	}
	addPath(cjkPath)

	return fs
}

// nameFor assigns the next PDF font resource name (F1, F2, ...) the first time
// a font is used. Unused fonts are never embedded.
func (fs *fontSet) nameFor(f *Font) string {
	if name, ok := fs.name[f]; ok {
		return name
	}
	name := fmt.Sprintf("F%d", len(fs.all)+1)
	fs.name[f] = name
	fs.all = append(fs.all, f)
	return name
}

// pick returns the font that should render r. Latin text prefers the body
// sans, CJK text falls back to the CJK font, and code prefers monospace.
func (fs *fontSet) pick(r rune, mono bool) *Font {
	if mono && fs.mono != nil && fs.mono.HasRune(r) {
		return fs.mono
	}
	if fs.body != nil && fs.body.HasRune(r) {
		return fs.body
	}
	if fs.cjk != nil && fs.cjk.HasRune(r) {
		return fs.cjk
	}
	if fs.body != nil {
		return fs.body
	}
	return fs.cjk
}

// files returns every source font path used by the set, for cache fingerprints.
func (fs *fontSet) filesUsed() []string { return fs.files }

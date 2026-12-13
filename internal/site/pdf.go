package site

import (
	"fmt"
	"os"

	"mdssg/internal/markdown"
	"mdssg/internal/pdf"
)

// Common system fonts with broad Unicode coverage. The first one that can be
// parsed as TrueType wins. Users can override this with pdfFont.
var pdfFontCandidates = []string{
	"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/truetype/arphic/uming.ttc",
	"/System/Library/Fonts/PingFang.ttc",
	"/System/Library/Fonts/Hiragino Sans GB.ttc",
	`C:\Windows\Fonts\msyh.ttc`,
	`C:\Windows\Fonts\simhei.ttf`,
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
}

func newPDFExporter(cfg *Config) (*pdf.Exporter, bool, error) {
	opts := pdf.Options{Site: cfg.Title, Author: cfg.Author, Mermaid: cfg.MermaidEnabled()}
	if cfg.PDFFont != "" {
		path := cfg.PDFFontPath()
		exporter, err := pdf.NewExporter(path, opts)
		if err != nil {
			return nil, true, fmt.Errorf("pdfFont %s: %w", path, err)
		}
		return exporter, true, nil
	}
	for _, path := range pdfFontCandidates {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		exporter, err := pdf.NewExporter(path, opts)
		if err == nil {
			return exporter, false, nil
		}
	}
	return nil, false, nil
}

func pdfFingerprint(cfg *Config, exporter *pdf.Exporter) string {
	parts := []string{"pdf", cacheVersionString(), pluginFingerprint(cfg), cfg.Title, cfg.Author}
	for _, path := range exporter.FontPaths() {
		parts = append(parts, path)
		if info, err := os.Stat(path); err == nil {
			parts = append(parts, fmt.Sprintf("%d|%d", info.Size(), info.ModTime().UnixNano()))
		}
	}
	return hashStrings(parts...)
}

// exportPDFs renders the PDFs that are missing or out of date and sets the
// download URL on every exported post.
func (b *builder) exportPDFs(exporter *pdf.Exporter, posts []*Post, changelog *Post, hasChangelog bool) error {
	base := pdfFingerprint(b.cfg, exporter)
	export := func(post *Post, rel string) error {
		key := hashStrings(base, post.Title, post.Description, post.Markdown)
		generated, err := b.assetWith(rel, key, func() ([]byte, error) {
			doc := post.doc
			if doc == nil {
				doc = markdown.Parse(post.Markdown)
				if err := resolvePlugins(b.cfg, doc); err != nil {
					return nil, err
				}
			}
			return exporter.Render(doc, post.Title, post.Description)
		})
		if err != nil {
			return err
		}
		if generated {
			b.pdfCount++
		}
		post.PDFURL = "/" + rel
		return nil
	}

	for _, post := range posts {
		if err := export(post, "pdf/"+post.Slug+".pdf"); err != nil {
			return fmt.Errorf("render PDF for %s: %w", post.SourcePath, err)
		}
	}
	if hasChangelog && changelog != nil {
		if err := export(changelog, "pdf/changelog.pdf"); err != nil {
			return fmt.Errorf("render changelog PDF: %w", err)
		}
	}
	return nil
}

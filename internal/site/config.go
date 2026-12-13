package site

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config describes a site. Relative paths are resolved against the directory
// that contains the configuration file.
type Config struct {
	Title         string                  `json:"title"`
	Description   string                  `json:"description"`
	BaseURL       string                  `json:"baseURL"`
	Author        string                  `json:"author"`
	Language      string                  `json:"language"`
	ContentDir    string                  `json:"contentDir"`
	OutputDir     string                  `json:"outputDir"`
	StaticDir     string                  `json:"staticDir"`
	Theme         string                  `json:"theme"`
	ThemesDir     string                  `json:"themesDir"`
	ThemeDir      string                  `json:"themeDir"`
	PerPage       int                     `json:"perPage"`
	TimeZone      string                  `json:"timezone"`
	Mermaid       *bool                   `json:"mermaid"`
	ChangelogFile string                  `json:"changelogFile"`
	HeaderFile    string                  `json:"headerFile"`
	FooterFile    string                  `json:"footerFile"`
	SideFile      string                  `json:"sideFile"`
	PDF           *bool                   `json:"pdf"`
	PDFFont       string                  `json:"pdfFont"`
	Markdown      *bool                   `json:"markdown"`
	Plugins       map[string]PluginConfig `json:"plugins"`
	Hooks         HooksConfig             `json:"hooks"`
	Extra         map[string]any          `json:"extra"`

	path    string
	rootDir string
	loc     *time.Location
}

// LoadConfig reads and validates a site configuration file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read site config: %w (run `mdssg init` to create one)", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cfg.path = abs
	cfg.rootDir = filepath.Dir(abs)
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.ContentDir == "" {
		c.ContentDir = "content"
	}
	if c.OutputDir == "" {
		c.OutputDir = "public"
	}
	if c.StaticDir == "" {
		c.StaticDir = "static"
	}
	if c.ThemesDir == "" {
		c.ThemesDir = "themes"
	}
	if c.Language == "" {
		c.Language = "en"
	}
	if c.PerPage <= 0 {
		c.PerPage = 10
	}
	if c.Mermaid == nil {
		enabled := true
		c.Mermaid = &enabled
	}
	if c.ChangelogFile == "" {
		c.ChangelogFile = "CHANGELOG.md"
	}
	if c.HeaderFile == "" {
		c.HeaderFile = "header.md"
	}
	if c.FooterFile == "" {
		c.FooterFile = "footer.md"
	}
	if c.SideFile == "" {
		c.SideFile = "side.md"
	}
	if c.PDF == nil {
		enabled := true
		c.PDF = &enabled
	}
	if c.Markdown == nil {
		enabled := true
		c.Markdown = &enabled
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")

	c.loc = time.Local
	if c.TimeZone != "" {
		if loc, err := time.LoadLocation(c.TimeZone); err == nil {
			c.loc = loc
		}
	}
}

func (c *Config) validate() error {
	name := strings.TrimSpace(c.Theme)
	if name != "" && !isEmbeddedTheme(name) {
		if name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
			return fmt.Errorf("theme must be a directory name, got %q", c.Theme)
		}
	}
	if name != "" && !isEmbeddedTheme(name) && c.ThemeDir != "" {
		return errors.New("use either theme or themeDir, not both")
	}
	for name, plugin := range c.Plugins {
		if err := plugin.validate(name); err != nil {
			return err
		}
	}
	if err := c.validateHooks(); err != nil {
		return err
	}
	out := filepath.Clean(c.OutputPath())
	root := filepath.Clean(c.rootDir)
	switch {
	case out == root:
		return errors.New("outputDir must not be the project root")
	case out == filepath.Clean(c.ContentPath()):
		return errors.New("outputDir must not be the content directory")
	case out == string(filepath.Separator):
		return errors.New("outputDir must not be the filesystem root")
	case strings.HasPrefix(root+string(filepath.Separator), out+string(filepath.Separator)):
		return errors.New("outputDir must not contain the project root")
	}
	return nil
}

// Path returns the absolute path of the configuration file.
func (c *Config) Path() string { return c.path }

// Root returns the directory containing the configuration file.
func (c *Config) Root() string { return c.rootDir }

// Location returns the timezone used when parsing dates.
func (c *Config) Location() *time.Location {
	if c.loc == nil {
		return time.Local
	}
	return c.loc
}

// ContentPath returns the absolute content directory.
func (c *Config) ContentPath() string { return c.resolve(c.ContentDir) }

// OutputPath returns the absolute output directory.
func (c *Config) OutputPath() string { return c.resolve(c.OutputDir) }

// StaticPath returns the absolute static assets directory.
func (c *Config) StaticPath() string { return c.resolve(c.StaticDir) }

// ThemesPath returns the absolute directory containing named themes.
func (c *Config) ThemesPath() string { return c.resolve(c.ThemesDir) }

// ThemePath returns the absolute theme directory, or "" when the embedded
// theme is used. themeDir is the explicit legacy override; theme selects a
// directory under themesDir.
func (c *Config) ThemePath() string {
	if c.ThemeDir != "" {
		return c.resolve(c.ThemeDir)
	}
	name := strings.TrimSpace(c.Theme)
	if name == "" || isEmbeddedTheme(name) {
		return ""
	}
	return filepath.Join(c.ThemesPath(), name)
}

func isEmbeddedTheme(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "default") ||
		strings.EqualFold(strings.TrimSpace(name), "embedded")
}

// PDFEnabled reports whether PDF export is enabled.
func (c *Config) PDFEnabled() bool {
	return c.PDF == nil || *c.PDF
}

// MarkdownEnabled reports whether the raw Markdown source is published next
// to each rendered page for agents and other machine readers.
func (c *Config) MarkdownEnabled() bool {
	return c.Markdown == nil || *c.Markdown
}

// PDFFontPath returns the absolute font path, or "" when auto-detection is used.
func (c *Config) PDFFontPath() string {
	if c.PDFFont == "" {
		return ""
	}
	return c.resolve(c.PDFFont)
}

// ChangelogPath returns the absolute changelog path, or "" when disabled.
func (c *Config) ChangelogPath() string {
	return c.optionalPath(c.ChangelogFile)
}

// HeaderPath returns the absolute site-wide header Markdown path, or "" when
// disabled.
func (c *Config) HeaderPath() string {
	return c.optionalPath(c.HeaderFile)
}

// FooterPath returns the absolute site-wide footer Markdown path, or "" when
// disabled.
func (c *Config) FooterPath() string {
	return c.optionalPath(c.FooterFile)
}

// SidePath returns the absolute sidebar Markdown path, or "" when disabled.
// When the file does not exist the tree is generated from the content layout.
func (c *Config) SidePath() string {
	return c.optionalPath(c.SideFile)
}

func (c *Config) optionalPath(name string) string {
	if name == "-" || strings.EqualFold(name, "none") {
		return ""
	}
	return c.resolve(name)
}

// MermaidEnabled reports whether Mermaid diagrams are rendered to SVG/PDF.
func (c *Config) MermaidEnabled() bool {
	return c.Mermaid == nil || *c.Mermaid
}

// BaseURLPath joins the configured base URL and an absolute site path.
func (c *Config) BaseURLPath(p string) string {
	if c.BaseURL == "" {
		return p
	}
	return c.BaseURL + p
}

func (c *Config) resolve(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Clean(filepath.Join(c.rootDir, p))
}

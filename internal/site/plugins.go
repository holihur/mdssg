package site

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"mdssg/internal/markdown"
)

// PluginConfig describes a build-time command that turns a fenced code block
// into media. Plugins are intentionally configured in site.json, never in
// content, because they execute arbitrary local programs with the build user's
// privileges.
type PluginConfig struct {
	Command   string   `json:"command"`
	Args      []string `json:"args"`
	Input     string   `json:"input"`  // stdin (default) or arg
	Format    string   `json:"format"` // png, jpeg, svg or text
	Timeout   string   `json:"timeout"`
	MaxOutput int      `json:"maxOutput"`
	Width     int      `json:"width"`
	Cache     *bool    `json:"cache"`
}

const (
	defaultPluginTimeout   = 10 * time.Second
	defaultPluginMaxOutput = 4 << 20
	maxPluginStderr        = 64 << 10
	pluginCacheVersion     = "1"
)

func (p PluginConfig) validate(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("plugin name must not be empty")
	}
	if strings.TrimSpace(p.Command) == "" {
		return fmt.Errorf("plugin %q: command is required", name)
	}
	switch p.inputMode() {
	case "stdin", "arg":
	default:
		return fmt.Errorf("plugin %q: input must be stdin or arg", name)
	}
	if _, err := p.outputFormat(); err != nil {
		return fmt.Errorf("plugin %q: %w", name, err)
	}
	if p.Timeout != "" {
		d, err := time.ParseDuration(p.Timeout)
		if err != nil || d <= 0 {
			return fmt.Errorf("plugin %q: timeout must be a positive duration such as 5s", name)
		}
	}
	if p.MaxOutput < 0 {
		return fmt.Errorf("plugin %q: maxOutput must not be negative", name)
	}
	if p.Width < 0 {
		return fmt.Errorf("plugin %q: width must not be negative", name)
	}
	return nil
}

func (p PluginConfig) inputMode() string {
	if strings.EqualFold(strings.TrimSpace(p.Input), "arg") {
		return "arg"
	}
	return "stdin"
}

func (p PluginConfig) outputFormat() (string, error) {
	switch strings.ToLower(strings.TrimSpace(p.Format)) {
	case "", "png":
		return "png", nil
	case "jpg", "jpeg":
		return "jpeg", nil
	case "svg":
		return "svg", nil
	case "text", "txt":
		return "text", nil
	default:
		return "", fmt.Errorf("format must be png, jpeg, svg or text")
	}
}

func (p PluginConfig) timeout() time.Duration {
	if p.Timeout == "" {
		return defaultPluginTimeout
	}
	d, err := time.ParseDuration(p.Timeout)
	if err != nil || d <= 0 {
		return defaultPluginTimeout
	}
	return d
}

func (p PluginConfig) maxOutput() int {
	if p.MaxOutput <= 0 {
		return defaultPluginMaxOutput
	}
	return p.MaxOutput
}

func (p PluginConfig) cacheEnabled() bool {
	return p.Cache == nil || *p.Cache
}

// resolvePlugins walks a Markdown AST and replaces configured plugin code
// blocks with media nodes. It runs once per document; the result is shared by
// the HTML renderer and the PDF exporter.
func resolvePlugins(cfg *Config, doc *markdown.Node) error {
	if len(cfg.Plugins) == 0 || doc == nil {
		return nil
	}
	names := make([]string, 0, len(cfg.Plugins))
	for name := range cfg.Plugins {
		names = append(names, name)
	}
	sort.Strings(names)

	var walk func(*markdown.Node) error
	walk = func(n *markdown.Node) error {
		if n.Kind == markdown.CodeBlock {
			lang := firstInfoField(n.Info)
			if spec, ok := cfg.Plugins[lang]; ok {
				payload := n.Literal
				data, format, err := runPlugin(cfg, lang, spec, payload)
				if err != nil {
					return err
				}
				alt := pluginAlt(lang, payload)
				*n = markdown.Node{
					Kind:   markdown.Media,
					Format: format,
					Data:   data,
					Alt:    alt,
					Width:  spec.Width,
				}
				if format == "text" {
					n.Literal = string(data)
					n.Data = nil
				}
				return nil
			}
		}
		for _, child := range n.Children {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(doc)
}

func firstInfoField(info string) string {
	fields := strings.Fields(info)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func pluginAlt(name, payload string) string {
	line := strings.TrimSpace(payload)
	if i := strings.IndexAny(line, "\r\n"); i >= 0 {
		line = line[:i]
	}
	if line == "" {
		return name
	}
	const max = 96
	if utf8.RuneCountInString(line) > max {
		runes := []rune(line)
		line = string(runes[:max]) + "…"
	}
	return name + ": " + line
}

func runPlugin(cfg *Config, name string, spec PluginConfig, payload string) ([]byte, string, error) {
	format, err := spec.outputFormat()
	if err != nil {
		return nil, "", err
	}
	command := spec.Command
	if strings.ContainsAny(command, `/\`) && !filepath.IsAbs(command) {
		command = cfg.resolve(command)
	}

	cachePath := ""
	if spec.cacheEnabled() {
		cachePath = filepath.Join(cfg.Root(), ".mdssg", "plugins",
			pluginCacheKey(command, spec, format, payload)+"."+pluginExtension(format))
		if info, err := os.Stat(cachePath); err == nil && info.Size() > 0 &&
			info.Size() <= int64(spec.maxOutput()) {
			if data, err := os.ReadFile(cachePath); err == nil {
				if err := validatePluginOutput(data, format); err == nil {
					return data, format, nil
				}
			}
			_ = os.Remove(cachePath)
		}
	}

	args := append([]string(nil), spec.Args...)
	useStdin := spec.inputMode() == "stdin"
	if !useStdin {
		args = append(args, payload)
	}

	ctx, cancel := context.WithTimeout(context.Background(), spec.timeout())
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = cfg.Root()
	if useStdin {
		cmd.Stdin = strings.NewReader(payload)
	}
	stdout := &limitedBuffer{max: spec.maxOutput()}
	stderr := &limitedBuffer{max: maxPluginStderr}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	runErr := cmd.Run()
	if stdout.exceeded {
		return nil, "", fmt.Errorf("plugin %q produced more than %d bytes", name, spec.maxOutput())
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, "", fmt.Errorf("plugin %q timed out after %s", name, spec.timeout())
	}
	if runErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = runErr.Error()
		}
		return nil, "", fmt.Errorf("plugin %q failed: %s", name, msg)
	}
	if err := validatePluginOutput(stdout.Bytes(), format); err != nil {
		return nil, "", fmt.Errorf("plugin %q: %w", name, err)
	}
	data := append([]byte(nil), stdout.Bytes()...)
	if cachePath != "" {
		if err := writePluginCache(cachePath, data); err != nil {
			// Caching is an optimization; a read-only checkout must still build.
		}
	}
	return data, format, nil
}

func pluginExtension(format string) string {
	switch format {
	case "jpeg":
		return "jpg"
	case "svg":
		return "svg"
	case "text":
		return "txt"
	default:
		return "png"
	}
}

func validatePluginOutput(data []byte, format string) error {
	if len(data) == 0 {
		return errors.New("produced no output")
	}
	switch format {
	case "png":
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
			return fmt.Errorf("output is not a valid PNG: %w", err)
		}
	case "jpeg":
		if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err != nil {
			return fmt.Errorf("output is not a valid JPEG: %w", err)
		}
	case "svg":
		trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
		lower := strings.ToLower(string(trimmed))
		if !strings.HasPrefix(lower, "<svg") && !strings.Contains(lower[:min(len(lower), 512)], "<svg") {
			return errors.New("output is not an SVG document")
		}
	case "text":
		if !utf8.Valid(data) {
			return errors.New("text output is not valid UTF-8")
		}
	}
	return nil
}

func writePluginCache(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func pluginCacheKey(command string, spec PluginConfig, format, payload string) string {
	parts := []string{
		pluginCacheVersion,
		command,
		format,
		spec.inputMode(),
		strings.Join(spec.Args, "\x1f"),
		fmt.Sprintf("%d", spec.maxOutput()),
		payload,
	}
	if resolved, err := exec.LookPath(command); err == nil {
		parts = append(parts, resolved)
		if info, err := os.Stat(resolved); err == nil {
			parts = append(parts, fmt.Sprintf("%d|%d", info.Size(), info.ModTime().UnixNano()))
		}
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// pluginFingerprint invalidates parsed posts and PDFs when plugin
// configuration or the executable changes.
func pluginFingerprint(cfg *Config) string {
	if len(cfg.Plugins) == 0 {
		return ""
	}
	raw, _ := json.Marshal(cfg.Plugins)
	parts := []string{"plugins", pluginCacheVersion, string(raw)}
	names := make([]string, 0, len(cfg.Plugins))
	for name := range cfg.Plugins {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		command := cfg.Plugins[name].Command
		if strings.ContainsAny(command, `/\`) && !filepath.IsAbs(command) {
			command = cfg.resolve(command)
		}
		if resolved, err := exec.LookPath(command); err == nil {
			parts = append(parts, name, resolved)
			if info, err := os.Stat(resolved); err == nil {
				parts = append(parts, fmt.Sprintf("%d|%d", info.Size(), info.ModTime().UnixNano()))
			}
		}
	}
	return hashStrings(parts...)
}

type limitedBuffer struct {
	buf      bytes.Buffer
	max      int
	exceeded bool
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.max > 0 && w.buf.Len()+len(p) > w.max {
		w.exceeded = true
		return 0, io.ErrShortWrite
	}
	return w.buf.Write(p)
}

func (w *limitedBuffer) Bytes() []byte  { return w.buf.Bytes() }
func (w *limitedBuffer) String() string { return w.buf.String() }

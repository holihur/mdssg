package site

import (
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// ServeOptions controls the development server.
type ServeOptions struct {
	Addr   string
	Drafts bool
}

// Serve builds the site, serves the output directory and rebuilds whenever a
// source file changes. HTML responses get a small live-reload script injected.
func Serve(configPath string, opts ServeOptions) error {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return err
	}
	parseCache := make(map[string]*Post)
	res, err := BuildSite(cfg, BuildOptions{Drafts: opts.Drafts, Incremental: true, parseCache: parseCache})
	if err != nil {
		return err
	}
	log.Printf("built %d post(s) in %s", res.Posts, res.Duration.Round(time.Millisecond))

	var version atomic.Int64
	version.Store(1)

	ln, err := net.Listen("tcp", opts.Addr)
	if err != nil {
		return err
	}

	root := cfg.OutputPath()
	srv := &http.Server{
		Handler:           &devHandler{root: root, version: &version, files: http.FileServer(http.Dir(root))},
		ReadHeaderTimeout: 5 * time.Second,
	}

	display := opts.Addr
	if strings.HasPrefix(display, ":") {
		display = "localhost" + display
	}
	log.Printf("serving http://%s (watch mode, Ctrl+C to stop)", display)

	go watch(configPath, watchOptions{
		drafts: opts.Drafts,
		onChange: func(res *Result) {
			if res.Written > 0 || res.Removed > 0 {
				version.Add(1)
			}
		},
	}, siteSignature(cfg), parseCache)
	return srv.Serve(ln)
}

// WatchOptions controls a rebuild-only watcher.
type WatchOptions struct {
	Drafts    bool
	Jobs      int
	OutputDir string
}

// Watch builds the site and then rebuilds it whenever source files change. It
// does not start an HTTP server; stop it with Ctrl+C.
func Watch(configPath string, opts WatchOptions) error {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return err
	}
	if opts.OutputDir != "" {
		cfg.OutputDir = opts.OutputDir
	}
	parseCache := make(map[string]*Post)
	res, err := BuildSite(cfg, BuildOptions{
		Drafts:      opts.Drafts,
		Incremental: true,
		Jobs:        opts.Jobs,
		parseCache:  parseCache,
	})
	if err != nil {
		return err
	}
	log.Printf("built %d post(s), %d page(s) -> %s", res.Posts, res.Pages, res.OutputDir)
	log.Printf("watching %s (Ctrl+C to stop)", cfg.ContentPath())

	watch(configPath, watchOptions{
		drafts:    opts.Drafts,
		jobs:      opts.Jobs,
		outputDir: opts.OutputDir,
	}, siteSignature(cfg), parseCache)
	return nil
}

type watchOptions struct {
	drafts    bool
	jobs      int
	outputDir string
	onChange  func(*Result)
}

func watch(configPath string, opts watchOptions, last string, parseCache map[string]*Post) {
	for {
		time.Sleep(600 * time.Millisecond)
		cfg, err := LoadConfig(configPath)
		if err != nil {
			continue
		}
		if opts.outputDir != "" {
			cfg.OutputDir = opts.outputDir
		}
		sig := siteSignature(cfg)
		if sig == last {
			continue
		}
		last = sig
		start := time.Now()
		res, err := BuildSite(cfg, BuildOptions{
			Drafts:      opts.drafts,
			Incremental: true,
			Jobs:        opts.jobs,
			parseCache:  parseCache,
		})
		if err != nil {
			log.Printf("build failed: %v", err)
			continue
		}
		if opts.onChange != nil {
			opts.onChange(res)
		}
		log.Printf("rebuilt %d post(s), %d page(s), %d written in %s", res.Posts, res.Pages, res.Written, time.Since(start).Round(time.Millisecond))
	}
}

func siteSignature(cfg *Config) string {
	var entries []string
	addFile := func(path string) {
		if path == "" {
			return
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			entries = append(entries, fmt.Sprintf("%s|%d|%d", path, info.ModTime().UnixNano(), info.Size()))
		}
	}
	add := func(root string) {
		if root == "" {
			return
		}
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			entries = append(entries, fmt.Sprintf("%s|%d|%d", p, info.ModTime().UnixNano(), info.Size()))
			return nil
		})
	}
	add(cfg.ContentPath())
	add(cfg.StaticPath())
	add(cfg.ThemePath())
	if changelog := cfg.ChangelogPath(); changelog != "" {
		addFile(changelog)
	}
	addFile(cfg.HeaderPath())
	addFile(cfg.FooterPath())
	addFile(cfg.SidePath())
	if info, err := os.Stat(cfg.Path()); err == nil {
		entries = append(entries, fmt.Sprintf("%s|%d|%d", cfg.Path(), info.ModTime().UnixNano(), info.Size()))
	}
	entries = append(entries, pluginFingerprint(cfg))
	sort.Strings(entries)
	h := fnv.New64a()
	for _, e := range entries {
		io.WriteString(h, e)
		io.WriteString(h, "\n")
	}
	return fmt.Sprintf("%x", h.Sum64())
}

type devHandler struct {
	root    string
	version *atomic.Int64
	files   http.Handler
}

func (h *devHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/__reload" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, "%d", h.version.Load())
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	clean := path.Clean("/" + r.URL.Path)
	file := filepath.Join(h.root, filepath.FromSlash(clean))
	if info, err := os.Stat(file); err == nil && info.IsDir() {
		file = filepath.Join(file, "index.html")
	}
	if strings.HasSuffix(file, ".html") {
		if data, err := os.ReadFile(file); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(injectReload(data))
			return
		}
	}
	if wantsHTML(clean) {
		if data, err := os.ReadFile(filepath.Join(h.root, "404.html")); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(injectReload(data))
			return
		}
	}
	h.files.ServeHTTP(w, r)
}

const reloadScript = `<script>(function(){var v=null;function poll(){fetch('/__reload',{cache:'no-store'}).then(function(r){return r.text()}).then(function(n){if(v===null){v=n}else if(v!==n){location.reload()}}).catch(function(){}).then(function(){setTimeout(poll,700)})}poll()})();</script>`

// wantsHTML reports whether a request path looks like a page rather than an
// asset, so missing pages can be served the generated 404 template.
func wantsHTML(clean string) bool {
	ext := path.Ext(clean)
	return ext == "" || ext == ".html"
}

func injectReload(data []byte) []byte {
	const closing = "</body>"
	s := string(data)
	idx := strings.LastIndex(s, closing)
	if idx < 0 {
		return append(data, reloadScript...)
	}
	out := make([]byte, 0, len(data)+len(reloadScript))
	out = append(out, s[:idx]...)
	out = append(out, reloadScript...)
	out = append(out, s[idx:]...)
	return out
}

// Command mdssg is a dependency-free Markdown static site generator.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"mdssg/internal/site"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "build":
		err = cmdBuild(os.Args[2:])
	case "serve":
		err = cmdServe(os.Args[2:])
	case "watch":
		err = cmdWatch(os.Args[2:])
	case "new":
		err = cmdNew(os.Args[2:])
	case "init":
		err = cmdInit(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("Mdssg %s\n", version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `Mdssg — Markdown static site generator (pure Go, no dependencies)

Usage:
  mdssg <command> [flags]

Commands:
  build     Render content into the output directory
  serve     Build, serve and rebuild on changes (live reload)
  watch     Build and rebuild on changes without serving
  new       Create a new draft post
  init      Scaffold a new site in the current directory
  version   Print the version

Common flags:
  -c, -config <path>   Site configuration file (default "site.json")
  -drafts              Include posts with "draft: true"

Build flags:
  -incremental         Reuse unchanged outputs and remove stale ones
  -keep                Keep the existing output directory
  -jobs <n>            Parallel page renderers (default: GOMAXPROCS, capped at 8)
  -o <dir>             Override the output directory

Watch flags:
  -drafts              Include drafts while rebuilding
  -jobs <n>            Parallel page renderers
  -o <dir>             Override the output directory

Examples:
  mdssg init
  mdssg new "Hello from Go"
  mdssg build -drafts
  mdssg build -incremental
  mdssg serve -addr localhost:8080
	mdssg watch
	mdssg watch -drafts -jobs 2
`)
}

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	config := fs.String("config", "site.json", "site configuration file")
	fs.StringVar(config, "c", "site.json", "alias for -config")
	drafts := fs.Bool("drafts", false, "include draft posts")
	keep := fs.Bool("keep", false, "keep the existing output directory")
	incremental := fs.Bool("incremental", false, "reuse unchanged outputs and remove stale ones (implies -keep)")
	out := fs.String("o", "", "override the output directory")
	jobs := fs.Int("jobs", 0, "parallel page renderers (0 = GOMAXPROCS, capped at 8)")
	_ = fs.Parse(args)

	cfg, err := site.LoadConfig(*config)
	if err != nil {
		return err
	}
	if *out != "" {
		cfg.OutputDir = *out
	}
	res, err := site.BuildSite(cfg, site.BuildOptions{Drafts: *drafts, Keep: *keep, Incremental: *incremental, Jobs: *jobs})
	if err != nil {
		return err
	}

	stats := fmt.Sprintf("%d post(s), %d page(s)", res.Posts, res.Pages)
	if res.PDFs > 0 {
		stats += fmt.Sprintf(", %d PDF(s)", res.PDFs)
	}
	if res.Markdowns > 0 {
		stats += fmt.Sprintf(", %d Markdown file(s)", res.Markdowns)
	}
	if res.Cached > 0 {
		stats += fmt.Sprintf(", %d cached", res.Cached)
	}
	if res.Removed > 0 {
		stats += fmt.Sprintf(", %d removed", res.Removed)
	}
	fmt.Printf("built %s in %s -> %s\n", stats, res.Duration.Round(time.Millisecond), res.OutputDir)
	return nil
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	config := fs.String("config", "site.json", "site configuration file")
	fs.StringVar(config, "c", "site.json", "alias for -config")
	drafts := fs.Bool("drafts", false, "include draft posts")
	addr := fs.String("addr", "localhost:8080", "listen address")
	_ = fs.Parse(args)

	return site.Serve(*config, site.ServeOptions{Addr: *addr, Drafts: *drafts})
}

func cmdWatch(args []string) error {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	config := fs.String("config", "site.json", "site configuration file")
	fs.StringVar(config, "c", "site.json", "alias for -config")
	drafts := fs.Bool("drafts", false, "include draft posts")
	jobs := fs.Int("jobs", 0, "parallel page renderers (0 = GOMAXPROCS, capped at 8)")
	out := fs.String("o", "", "override the output directory")
	_ = fs.Parse(args)

	return site.Watch(*config, site.WatchOptions{
		Drafts:    *drafts,
		Jobs:      *jobs,
		OutputDir: *out,
	})
}

func cmdNew(args []string) error {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	config := fs.String("config", "site.json", "site configuration file")
	fs.StringVar(config, "c", "site.json", "alias for -config")
	_ = fs.Parse(args)

	title := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if title == "" {
		return fmt.Errorf(`usage: mdssg new "Post title"`)
	}
	cfg, err := site.LoadConfig(*config)
	if err != nil {
		return err
	}
	path, err := site.NewPost(cfg, title)
	if err != nil {
		return err
	}
	fmt.Printf("created %s\n", path)
	return nil
}

func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	force := fs.Bool("force", false, "overwrite existing files")
	_ = fs.Parse(args)

	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	written, err := site.Init(dir, *force)
	if err != nil {
		return err
	}
	if len(written) == 0 {
		fmt.Println("nothing to do: site files already exist (use -force to overwrite)")
		return nil
	}
	for _, path := range written {
		fmt.Printf("created %s\n", path)
	}
	fmt.Println("\nnext: mdssg serve (or mdssg build)")
	return nil
}

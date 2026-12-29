// Command blog builds this site: it validates Markdown content, generates the
// static output directory (HTML, RSS, sitemap, assets), and can serve a local
// preview. It never runs in production; hosting serves the generated files.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"moh4mmad.dev/internal/build"
)

const usageText = `blog is the static site generator for moh4mmad.dev.

Usage:
  blog <command> [flags]

Commands:
  build      Validate content and generate the site into the output directory
  validate   Validate content and the generated output without writing public/
  serve      Build a local preview and serve it on 127.0.0.1:8080

Run "blog <command> -h" for the flags of a command.

Configuration:
  site.yml in the current project root is used unless -config is given.
  BLOG_BASE_URL overrides base_url; -base-url overrides both.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	default:
		fmt.Fprintf(stderr, "blog: unknown command %q\n\n%s", args[0], usageText)
		return 2
	}
}

type commonFlags struct {
	config  string
	out     string
	baseURL string
}

func addCommonFlags(fs *flag.FlagSet, cf *commonFlags) {
	fs.StringVar(&cf.config, "config", "", "path to site.yml (default: ./site.yml)")
	fs.StringVar(&cf.out, "out", "", "override output_dir (relative to the project root)")
	fs.StringVar(&cf.baseURL, "base-url", "", "override base_url (absolute http(s) URL)")
}

func (cf commonFlags) options() build.Options {
	return build.Options{
		ConfigPath: cf.config,
		OutputDir:  cf.out,
		BaseURL:    cf.baseURL,
	}
}

func runBuild(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var cf commonFlags
	addCommonFlags(fs, &cf)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: blog build [flags]")
		fmt.Fprintln(stderr, "\nValidates content, generates the site, verifies the output, and atomically replaces the output directory.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "blog build: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	res, err := build.Run(cf.options())
	if err != nil {
		fmt.Fprintf(stderr, "blog build: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Built %d pages (%d published posts, %d drafts excluded, %d projects) into %s\n",
		res.Pages, res.Published, res.Drafts, res.Projects, res.OutputDir)
	return 0
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var cf commonFlags
	addCommonFlags(fs, &cf)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: blog validate [flags]")
		fmt.Fprintln(stderr, "\nValidates content and the fully rendered output in a temporary directory. The configured output directory is not modified.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "blog validate: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	if err := build.Validate(cf.options()); err != nil {
		fmt.Fprintf(stderr, "blog validate: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "OK: content, generated pages, feeds, internal links, and draft exclusion are valid.")
	return 0
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var cf commonFlags
	addr := ""
	addCommonFlags(fs, &cf)
	fs.StringVar(&addr, "addr", "127.0.0.1:8080", "address to listen on for local preview")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: blog serve [flags]")
		fmt.Fprintln(stderr, "\nBuilds the site for a local base URL in a temporary directory and serves it. Drafts stay excluded. Press Ctrl+C to stop.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "blog serve: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	_ = stdout
	opts := build.PreviewOptions{Options: cf.options(), Addr: addr}
	if err := build.Serve(opts); err != nil {
		fmt.Fprintf(stderr, "blog serve: %v\n", err)
		return 1
	}
	return 0
}

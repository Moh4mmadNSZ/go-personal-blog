// Package build turns validated Markdown content and embedded templates into
// the static public site. It renders every page, feed, and asset into a
// staging directory, verifies the result, and only then replaces the previous
// output directory.
package build

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"moh4mmad.dev/internal/config"
	"moh4mmad.dev/internal/content"
	"moh4mmad.dev/internal/render"
	"moh4mmad.dev/static"
	"moh4mmad.dev/templates"
)

// Options configures a build or validation run.
type Options struct {
	// Root is the project root directory. Empty means the current directory.
	Root string
	// ConfigPath is the site configuration file. Empty means site.yml inside
	// Root; relative paths are resolved against Root.
	ConfigPath string
	// OutputDir overrides output_dir from the configuration. It must be a
	// relative directory inside the project root and not a reserved path.
	OutputDir string
	// BaseURL overrides base_url (and the BLOG_BASE_URL environment variable)
	// for this run, e.g. for local preview or a pull-request build.
	BaseURL string
}

// Result summarises a successful build.
type Result struct {
	OutputDir string
	Published int
	Drafts    int
	Projects  int
	Pages     int
}

// siteData is the fully loaded, validated input to a single build.
type siteData struct {
	cfg        *config.Site
	root       string
	outAbs     string
	posts      []*content.Post
	draftSlugs []string
	projects   []*content.Project
	about      *content.Page
	year       int

	// pagesRendered counts HTML pages written by the most recent renderAll.
	pagesRendered int
}

// reservedOutput lists top-level project entries a build must never replace.
var reservedOutput = map[string]bool{
	".git":         true,
	".github":      true,
	"cmd":          true,
	"content":      true,
	"docs":         true,
	"internal":     true,
	"node_modules": true,
	"static":       true,
	"templates":    true,
	"go.mod":       true,
	"go.sum":       true,
	"site.yml":     true,
	"README.md":    true,
	"LICENSE":      true,
}

func absDir(p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		return filepath.Abs(wd)
	}
	return filepath.Abs(p)
}

// resolveOutputDir validates the output directory and returns its absolute
// path. Output must be a clean relative path strictly inside root, must not
// overlap the content directory, and must not be a reserved project path.
func resolveOutputDir(rootAbs, cfgOut, override string) (string, error) {
	rel := cfgOut
	if override != "" {
		v := strings.TrimSpace(override)
		if v == "" || strings.ContainsRune(v, '\x00') {
			return "", fmt.Errorf("build: output directory %q is not valid", override)
		}
		if filepath.IsAbs(v) || strings.HasPrefix(v, "/") || strings.HasPrefix(v, "\\") {
			return "", fmt.Errorf("build: output directory %q must be relative to the project root", override)
		}
		clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(v)))
		if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
			return "", fmt.Errorf("build: output directory %q is not a safe relative directory", override)
		}
		if strings.Contains(v, "\\") {
			return "", fmt.Errorf("build: output directory %q must use forward slashes", override)
		}
		rel = clean
	}
	rel = filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || strings.HasPrefix(rel, "/") {
		return "", fmt.Errorf("build: output directory %q is not a safe relative directory", rel)
	}
	top := strings.SplitN(rel, "/", 2)[0]
	if reservedOutput[top] || strings.HasPrefix(top, ".") {
		return "", fmt.Errorf("build: output directory %q collides with a reserved project path", rel)
	}
	outAbs := filepath.Join(rootAbs, filepath.FromSlash(rel))
	if outAbs == rootAbs {
		return "", fmt.Errorf("build: output directory must not be the project root")
	}
	inside, err := filepath.Rel(rootAbs, outAbs)
	if err != nil || inside == "." || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("build: output directory %q must stay inside the project root", rel)
	}
	if info, err := os.Lstat(outAbs); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("build: output directory %q must not be a symlink", rel)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("build: output path %q exists and is not a directory", rel)
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("build: inspect output directory %q: %w", rel, err)
	}
	return outAbs, nil
}

func overlaps(a, b string) bool {
	a = strings.Trim(filepath.ToSlash(a), "/")
	b = strings.Trim(filepath.ToSlash(b), "/")
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

// loadSite reads configuration and content, validates everything (including
// drafts), and resolves the output path.
func loadSite(opts Options) (*siteData, error) {
	rootAbs, err := absDir(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("build: resolve root: %w", err)
	}
	info, err := os.Stat(rootAbs)
	if err != nil {
		return nil, fmt.Errorf("build: project root %q: %w", rootAbs, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("build: project root %q is not a directory", rootAbs)
	}

	cfgPath := strings.TrimSpace(opts.ConfigPath)
	if cfgPath == "" {
		cfgPath = filepath.Join(rootAbs, "site.yml")
	} else if !filepath.IsAbs(cfgPath) {
		cfgPath = filepath.Join(rootAbs, cfgPath)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(opts.BaseURL) != "" {
		cfg.BaseURL = strings.TrimSpace(opts.BaseURL)
		if err := cfg.Validate(); err != nil {
			return nil, err
		}
	}

	if overlaps(cfg.OutputDir, cfg.ContentDir) {
		return nil, fmt.Errorf("build: output directory %q must not overlap content directory %q", cfg.OutputDir, cfg.ContentDir)
	}
	// The output override is resolved like a relative config value; it is
	// additionally checked against the configured content directory.
	if opts.OutputDir != "" {
		cleanOverride := filepath.ToSlash(filepath.Clean(filepath.FromSlash(strings.TrimSpace(opts.OutputDir))))
		if overlaps(cleanOverride, cfg.ContentDir) {
			return nil, fmt.Errorf("build: output directory %q must not overlap content directory %q", cleanOverride, cfg.ContentDir)
		}
	}
	outAbs, err := resolveOutputDir(rootAbs, cfg.OutputDir, opts.OutputDir)
	if err != nil {
		return nil, err
	}

	contentRoot := filepath.Join(rootAbs, filepath.FromSlash(cfg.ContentDir))
	allPosts, _, err := content.LoadAllPosts(filepath.Join(contentRoot, "posts"), true)
	if err != nil {
		return nil, err
	}
	projects, err := content.LoadAllProjects(filepath.Join(contentRoot, "projects"))
	if err != nil {
		return nil, err
	}
	about, err := content.LoadPage(filepath.Join(contentRoot, "pages", "about.md"))
	if err != nil {
		return nil, err
	}

	s := &siteData{
		cfg:      cfg,
		root:     rootAbs,
		outAbs:   outAbs,
		projects: projects,
		about:    about,
		year:     buildTime().Year(),
	}
	for _, p := range allPosts {
		if p.Draft {
			s.draftSlugs = append(s.draftSlugs, p.Slug)
			continue
		}
		s.posts = append(s.posts, p)
	}
	if err := validateLocalCovers(s); err != nil {
		return nil, err
	}
	return s, nil
}

// validateLocalCovers ensures every site-relative cover in frontmatter points
// at an asset that will actually be copied into the output.
func validateLocalCovers(s *siteData) error {
	check := func(kind, name, cover string) error {
		local := content.NormalizedCover(cover)
		if local == "" {
			return nil
		}
		info, err := fs.Stat(static.FS, local)
		if err != nil || info.IsDir() {
			return fmt.Errorf("%s %s: cover %q does not exist in static/ (use assets/... paths)", kind, name, cover)
		}
		return nil
	}
	for _, p := range s.posts {
		if err := check("post", p.Slug, p.Cover); err != nil {
			return err
		}
	}
	for _, pr := range s.projects {
		if err := check("project", pr.Slug, pr.Cover); err != nil {
			return err
		}
	}
	return nil
}

func parseTemplates() (*template.Template, error) {
	t, err := template.New("site").Option("missingkey=error").ParseFS(templates.FS, "*.html")
	if err != nil {
		return nil, fmt.Errorf("build: parse templates: %w", err)
	}
	return t, nil
}

func writeOut(dir, rel string, data []byte, perm os.FileMode) error {
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, perm)
}

// copyStaticAssets writes the embedded static/assets tree into the output.
func copyStaticAssets(dir string) error {
	return fs.WalkDir(static.FS, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := static.FS.ReadFile(p)
		if err != nil {
			return err
		}
		return writeOut(dir, p, data, 0o644)
	})
}

// renderAll writes every generated page, feed, and asset into dir.
func (s *siteData) renderAll(views *siteViews, tmpl *template.Template, dir string) error {
	pages := 0
	execute := func(name, out string, data any) error {
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
			return fmt.Errorf("build: render %s: %w", name, err)
		}
		if err := writeOut(dir, out, buf.Bytes(), 0o644); err != nil {
			return fmt.Errorf("build: write %s: %w", out, err)
		}
		pages++
		return nil
	}

	if err := execute("home.html", "index.html", views.home); err != nil {
		return err
	}
	for i, bp := range views.blog {
		out := "blog/index.html"
		if i > 0 {
			out = fmt.Sprintf("blog/page/%d/index.html", i+1)
		}
		if err := execute("blog.html", out, bp); err != nil {
			return err
		}
	}
	for _, ap := range views.articles {
		slug := strings.TrimSuffix(strings.TrimPrefix(ap.Canonical, s.cfg.AbsURL("blog/")), "/")
		if slug == "" || strings.Contains(slug, "/") {
			return fmt.Errorf("build: cannot derive slug from canonical URL %q", ap.Canonical)
		}
		if err := execute("article.html", "blog/"+slug+"/index.html", ap); err != nil {
			return err
		}
	}
	if err := execute("projects.html", "projects/index.html", views.projects); err != nil {
		return err
	}
	if err := execute("about.html", "about/index.html", views.about); err != nil {
		return err
	}
	if err := execute("notfound.html", "404.html", views.notFound); err != nil {
		return err
	}

	if err := copyStaticAssets(dir); err != nil {
		return fmt.Errorf("build: copy static assets: %w", err)
	}
	var chroma bytes.Buffer
	if err := render.WriteChromaCSS(&chroma); err != nil {
		return fmt.Errorf("build: generate chroma.css: %w", err)
	}
	if err := writeOut(dir, "assets/chroma.css", chroma.Bytes(), 0o644); err != nil {
		return fmt.Errorf("build: write assets/chroma.css: %w", err)
	}

	rss, err := s.rssXML()
	if err != nil {
		return fmt.Errorf("build: generate rss.xml: %w", err)
	}
	if err := writeOut(dir, "rss.xml", rss, 0o644); err != nil {
		return err
	}
	sitemap, err := s.sitemapXML()
	if err != nil {
		return fmt.Errorf("build: generate sitemap.xml: %w", err)
	}
	if err := writeOut(dir, "sitemap.xml", sitemap, 0o644); err != nil {
		return err
	}
	if err := writeOut(dir, "robots.txt", s.robotsTxt(), 0o644); err != nil {
		return err
	}
	if err := writeOut(dir, "_headers", headersFile(), 0o644); err != nil {
		return err
	}
	s.pagesRendered = pages
	return nil
}

// publishDir swaps staging into place. The previous output is moved aside
// first and restored if the final rename fails, so a failed publish never
// leaves a partially written output directory.
func publishDir(staging, out string) error {
	backup := staging + ".previous"
	hadOld := false
	if _, err := os.Lstat(out); err == nil {
		if err := os.Rename(out, backup); err != nil {
			return fmt.Errorf("build: move previous output aside: %w", err)
		}
		hadOld = true
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("build: inspect previous output: %w", err)
	}
	if err := os.Rename(staging, out); err != nil {
		if hadOld {
			_ = os.Rename(backup, out)
		}
		return fmt.Errorf("build: publish output: %w", err)
	}
	if hadOld {
		if err := os.RemoveAll(backup); err != nil {
			return fmt.Errorf("build: published, but could not remove previous output backup %q: %w", backup, err)
		}
	}
	return nil
}

// Run builds the site, verifies the staged output, and atomically publishes it
// to the configured output directory.
func Run(opts Options) (*Result, error) {
	s, err := loadSite(opts)
	if err != nil {
		return nil, err
	}
	views, err := s.buildViews()
	if err != nil {
		return nil, err
	}
	tmpl, err := parseTemplates()
	if err != nil {
		return nil, err
	}

	parent := filepath.Dir(s.outAbs)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, fmt.Errorf("build: create output parent: %w", err)
	}
	staging, err := os.MkdirTemp(parent, "."+filepath.Base(s.outAbs)+".build-*")
	if err != nil {
		return nil, fmt.Errorf("build: create staging directory: %w", err)
	}
	// MkdirTemp uses 0700; the published directory should be world-readable
	// like any normal static site root.
	if err := os.Chmod(staging, 0o755); err != nil {
		_ = os.RemoveAll(staging)
		return nil, fmt.Errorf("build: set staging permissions: %w", err)
	}
	defer func() {
		if staging != "" {
			_ = os.RemoveAll(staging)
		}
	}()

	if err := s.renderAll(views, tmpl, staging); err != nil {
		return nil, err
	}
	if err := VerifyOutput(staging, s.cfg, s.draftSlugs); err != nil {
		return nil, fmt.Errorf("build: output verification failed: %w", err)
	}
	if err := publishDir(staging, s.outAbs); err != nil {
		return nil, err
	}
	staging = ""

	return &Result{
		OutputDir: s.outAbs,
		Published: len(s.posts),
		Drafts:    len(s.draftSlugs),
		Projects:  len(s.projects),
		Pages:     s.pagesRendered,
	}, nil
}

// Validate performs everything Run does except publishing: it loads and
// validates content, renders the full site into a throwaway directory, and
// runs VerifyOutput. The configured output directory is never touched.
func Validate(opts Options) error {
	s, err := loadSite(opts)
	if err != nil {
		return err
	}
	views, err := s.buildViews()
	if err != nil {
		return err
	}
	tmpl, err := parseTemplates()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "moh4mmad-dev-validate-*")
	if err != nil {
		return fmt.Errorf("build: create temp directory: %w", err)
	}
	defer os.RemoveAll(tmp)
	if err := s.renderAll(views, tmpl, tmp); err != nil {
		return err
	}
	if err := VerifyOutput(tmp, s.cfg, s.draftSlugs); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return nil
}

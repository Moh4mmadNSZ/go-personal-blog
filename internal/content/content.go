// Package content loads Markdown files with YAML frontmatter from the content
// directory, validates their metadata, and exposes typed Post, Project, and
// Page values for rendering. It contains no HTML rendering itself.
package content

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Post is a validated blog article.
type Post struct {
	File        string   `yaml:"-"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	DateStr     string   `yaml:"date"`
	UpdatedStr  string   `yaml:"updated"`
	Slug        string   `yaml:"slug"`
	Tags        []string `yaml:"tags"`
	Draft       bool     `yaml:"draft"`
	Cover       string   `yaml:"cover"`
	Author      string   `yaml:"author"`
	Body        string   `yaml:"-"`
}

// Project is a validated portfolio entry.
type Project struct {
	File        string   `yaml:"-"`
	Slug        string   `yaml:"-"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Category    string   `yaml:"category"`
	Stack       []string `yaml:"stack"`
	Repo        string   `yaml:"repo"`
	Demo        string   `yaml:"demo"`
	Cover       string   `yaml:"cover"`
	CoverAlt    string   `yaml:"cover_alt"`
	Featured    bool     `yaml:"featured"`
	Sample      bool     `yaml:"sample"`
	Order       int      `yaml:"order"`
	Body        string   `yaml:"-"`
}

// Page is a standalone Markdown page such as the About page.
type Page struct {
	File        string `yaml:"-"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	UpdatedStr  string `yaml:"updated"`
	Body        string `yaml:"-"`
}

var (
	frontmatterDelim = regexp.MustCompile(`(?s)\A---[ \t]*\r?\n(.*?)(?:\r?\n)?---[ \t]*(?:\r?\n|\z)`)
	slugRe           = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	dateRe           = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	headingRe        = regexp.MustCompile(`(?m)^ {0,3}#{1,6}(?:[ \t]+|$)`)
	h1Re             = regexp.MustCompile(`(?m)^ {0,3}#(?:[ \t]+|$)`)
	setextH1Re       = regexp.MustCompile(`(?m)^ {0,3}=+[ \t]*$`)
	wordRe           = regexp.MustCompile(`[\p{L}\p{N}']+`)
	inlineStripRe    = regexp.MustCompile("[*_`>#\\[\\]]")
)

// ErrNoFrontmatter indicates a file missing its leading --- block.
var ErrNoFrontmatter = errors.New("missing YAML frontmatter delimited by ---")

// SplitFrontmatter separates a Markdown document into its raw YAML
// frontmatter and body. The frontmatter block must appear at the very start.
func SplitFrontmatter(src string) (fm string, body string, err error) {
	src = strings.TrimPrefix(src, "\ufeff")
	m := frontmatterDelim.FindStringSubmatchIndex(src)
	if m == nil {
		return "", "", ErrNoFrontmatter
	}
	return src[m[2]:m[3]], src[m[1]:], nil
}

// ParseDate parses an ISO-8601 calendar date (YYYY-MM-DD) in UTC and returns
// the validated time value. All publication dates use UTC to keep ordering,
// feeds, and sitemaps deterministic across build machines.
func ParseDate(s string) (time.Time, error) {
	if !dateRe.MatchString(s) {
		return time.Time{}, fmt.Errorf("date %q must be YYYY-MM-DD", s)
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("date %q: %v", s, err)
	}
	return t, nil
}

// Slugify converts arbitrary text to a lowercase hyphenated URL slug.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := true // collapse leading separators
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func decodeFrontmatter(path, fm string, target interface{}) error {
	dec := yaml.NewDecoder(strings.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s: empty frontmatter", path)
		}
		return fmt.Errorf("%s: bad frontmatter: %v", path, err)
	}
	return nil
}

// LoadPost parses and validates one post file.
func LoadPost(path string) (*Post, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	fm, body, err := SplitFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	p := &Post{File: path, Body: body}
	if err := decodeFrontmatter(path, fm, p); err != nil {
		return nil, err
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return p, nil
}

// Validate enforces required fields, formats, and defaults on a post.
func (p *Post) Validate() error {
	name := filepath.Base(p.File)
	if name == "" {
		name = "post"
	}
	check := func(format string, args ...interface{}) error {
		return fmt.Errorf("post %s: %s", name, fmt.Sprintf(format, args...))
	}
	p.Title = strings.TrimSpace(p.Title)
	p.Description = strings.TrimSpace(p.Description)
	p.Author = strings.TrimSpace(p.Author)
	p.Slug = strings.TrimSpace(p.Slug)
	p.Cover = strings.TrimSpace(p.Cover)
	if p.Title == "" {
		return check("title is required")
	}
	if utf8.RuneCountInString(p.Title) > 120 {
		return check("title longer than 120 characters")
	}
	if p.DateStr == "" {
		return check("date is required")
	}
	if _, err := ParseDate(p.DateStr); err != nil {
		return check("%v", err)
	}
	if p.UpdatedStr != "" {
		if _, err := ParseDate(p.UpdatedStr); err != nil {
			return check("updated: %v", err)
		}
		if p.UpdatedStr < p.DateStr {
			return check("updated (%s) is before date (%s)", p.UpdatedStr, p.DateStr)
		}
	}
	if p.Slug == "" {
		p.Slug = Slugify(p.Title)
	}
	if p.Slug == "" || !slugRe.MatchString(p.Slug) {
		return check("invalid slug %q (must match ^[a-z0-9]+(-[a-z0-9]+)*$)", p.Slug)
	}
	tags, err := normalizeTags(p.Tags)
	if err != nil {
		return check("%v", err)
	}
	p.Tags = tags
	if p.Description == "" {
		p.Description = truncateRunes(firstParagraph(p.Body), 160)
	}
	if p.Description == "" {
		return check("description is required (or add a prose paragraph to derive it from)")
	}
	if err := validateCover("cover", p.Cover); err != nil {
		return check("%v", err)
	}
	if strings.TrimSpace(p.Body) == "" {
		return check("body is empty")
	}
	if err := validateBodyHeadings(p.Body); err != nil {
		return check("%v", err)
	}
	return nil
}

// LoadProject parses and validates one project file.
func LoadProject(filePath string) (*Project, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filePath, err)
	}
	fm, body, err := SplitFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filePath, err)
	}
	pr := &Project{File: filePath, Body: body}
	if err := decodeFrontmatter(filePath, fm, pr); err != nil {
		return nil, err
	}
	if err := pr.validate(); err != nil {
		return nil, err
	}
	return pr, nil
}

func (pr *Project) validate() error {
	name := filepath.Base(pr.File)
	check := func(format string, args ...interface{}) error {
		return fmt.Errorf("project %s: %s", name, fmt.Sprintf(format, args...))
	}
	pr.Title = strings.TrimSpace(pr.Title)
	pr.Description = strings.TrimSpace(pr.Description)
	pr.Category = strings.TrimSpace(pr.Category)
	pr.Repo = strings.TrimSpace(pr.Repo)
	pr.Demo = strings.TrimSpace(pr.Demo)
	pr.Cover = strings.TrimSpace(pr.Cover)
	pr.CoverAlt = strings.TrimSpace(pr.CoverAlt)
	if pr.Title == "" {
		return check("title is required")
	}
	if utf8.RuneCountInString(pr.Title) > 120 {
		return check("title longer than 120 characters")
	}
	if pr.Description == "" {
		return check("description is required")
	}
	if utf8.RuneCountInString(pr.Category) > 60 {
		return check("category longer than 60 characters")
	}
	if strings.ContainsAny(pr.Category, "\r\n") {
		return check("category must be a single line")
	}
	if utf8.RuneCountInString(pr.CoverAlt) > 200 {
		return check("cover_alt longer than 200 characters")
	}
	if strings.ContainsAny(pr.CoverAlt, "\r\n") {
		return check("cover_alt must be a single line")
	}
	stack, err := normalizeTags(pr.Stack)
	if err != nil {
		return check("stack: %v", err)
	}
	if len(stack) == 0 {
		return check("stack must list at least one technology")
	}
	pr.Stack = stack
	if pr.Repo == "" && pr.Demo == "" {
		return check("at least one of repo or demo is required")
	}
	for _, link := range []struct{ field, value string }{{"repo", pr.Repo}, {"demo", pr.Demo}} {
		if link.value != "" && !isAbsoluteHTTPURL(link.value) {
			return check("%s URL %q must be an absolute http(s) URL", link.field, link.value)
		}
	}
	if err := validateCover("cover", pr.Cover); err != nil {
		return check("%v", err)
	}
	base := strings.TrimSuffix(filepath.Base(pr.File), filepath.Ext(pr.File))
	pr.Slug = Slugify(base)
	if pr.Slug == "" {
		return check("filename must produce a non-empty URL slug")
	}
	if err := validateBodyHeadings(pr.Body); err != nil {
		return check("%v", err)
	}
	return nil
}

// LoadPage parses and validates a standalone page file.
func LoadPage(filePath string) (*Page, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filePath, err)
	}
	fm, body, err := SplitFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filePath, err)
	}
	pg := &Page{File: filePath, Body: body}
	if err := decodeFrontmatter(filePath, fm, pg); err != nil {
		return nil, err
	}
	name := filepath.Base(filePath)
	pg.Title = strings.TrimSpace(pg.Title)
	pg.Description = strings.TrimSpace(pg.Description)
	if pg.Title == "" {
		return nil, fmt.Errorf("page %s: title is required", name)
	}
	if utf8.RuneCountInString(pg.Title) > 120 {
		return nil, fmt.Errorf("page %s: title longer than 120 characters", name)
	}
	if pg.UpdatedStr != "" {
		if _, err := ParseDate(pg.UpdatedStr); err != nil {
			return nil, fmt.Errorf("page %s: updated: %v", name, err)
		}
	}
	if pg.Description == "" {
		pg.Description = truncateRunes(firstParagraph(pg.Body), 160)
	}
	if pg.Description == "" {
		return nil, fmt.Errorf("page %s: description is required (or add a prose paragraph to derive it from)", name)
	}
	if strings.TrimSpace(pg.Body) == "" {
		return nil, fmt.Errorf("page %s: body is empty", name)
	}
	if err := validateBodyHeadings(pg.Body); err != nil {
		return nil, fmt.Errorf("page %s: %v", name, err)
	}
	return pg, nil
}

// LoadAllPosts loads and validates every post in dir, detects duplicate slugs
// across all files (including drafts), sorts newest first (date desc, slug
// asc), and returns published posts unless includeDrafts is true. Drafts are
// still validated and checked for slug collisions even when excluded.
func LoadAllPosts(dir string, includeDrafts bool) ([]*Post, map[string]int, error) {
	if err := requireDir("posts", dir); err != nil {
		return nil, nil, err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	var all []*Post
	seen := map[string]string{}
	for _, f := range files {
		p, err := LoadPost(f)
		if err != nil {
			return nil, nil, err
		}
		if prev, ok := seen[p.Slug]; ok {
			return nil, nil, fmt.Errorf("duplicate slug %q in %s and %s", p.Slug, prev, f)
		}
		seen[p.Slug] = f
		all = append(all, p)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].DateStr == all[j].DateStr {
			return all[i].Slug < all[j].Slug
		}
		return all[i].DateStr > all[j].DateStr
	})
	posts := make([]*Post, 0, len(all))
	tagCounts := map[string]int{}
	for _, p := range all {
		if p.Draft && !includeDrafts {
			continue
		}
		posts = append(posts, p)
		for _, t := range p.Tags {
			tagCounts[t]++
		}
	}
	return posts, tagCounts, nil
}

// LoadAllProjects loads and sorts projects (order asc, then title).
func LoadAllProjects(dir string) ([]*Project, error) {
	if err := requireDir("projects", dir); err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var projects []*Project
	seen := map[string]string{}
	for _, f := range files {
		pr, err := LoadProject(f)
		if err != nil {
			return nil, err
		}
		if prev, ok := seen[pr.Slug]; ok {
			return nil, fmt.Errorf("duplicate project slug %q in %s and %s", pr.Slug, prev, f)
		}
		seen[pr.Slug] = f
		projects = append(projects, pr)
	}
	sort.SliceStable(projects, func(i, j int) bool {
		if projects[i].Order != projects[j].Order {
			return projects[i].Order < projects[j].Order
		}
		return projects[i].Title < projects[j].Title
	})
	return projects, nil
}

// WordCount counts prose words in the markdown body. Fenced code blocks are
// excluded so reading time reflects prose reading; URLs and syntax are counted
// conservatively as tokenized words.
func WordCount(body string) int {
	noCode := stripCodeFences(body)
	return len(wordRe.FindAllString(noCode, -1))
}

// ReadingMinutes returns whole minutes, rounding up, minimum 1.
func ReadingMinutes(body string, wordsPerMinute int) int {
	if wordsPerMinute <= 0 {
		wordsPerMinute = 200
	}
	w := WordCount(body)
	mins := (w + wordsPerMinute - 1) / wordsPerMinute
	if mins < 1 {
		mins = 1
	}
	return mins
}

func requireDir(kind, dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("content: %s directory %q: %w", kind, dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("content: %s path %q is not a directory", kind, dir)
	}
	return nil
}

func normalizeTags(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for i, t := range in {
		t = strings.TrimSpace(t)
		if t == "" {
			return nil, fmt.Errorf("empty tag at position %d", i+1)
		}
		key := strings.ToLower(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out, nil
}

func isAbsoluteHTTPURL(raw string) bool {
	if strings.ContainsAny(raw, " \t\r\n") {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

func validateCover(field, raw string) error {
	if raw == "" {
		return nil
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		if !isAbsoluteHTTPURL(raw) {
			return fmt.Errorf("%s URL %q is not a valid absolute http(s) URL", field, raw)
		}
		return nil
	}
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "/") || strings.Contains(raw, "\\") || strings.ContainsAny(raw, " \t\r\n") {
		return fmt.Errorf("%s %q must be an absolute http(s) URL or a site asset path such as assets/images/cover.png", field, raw)
	}
	clean := path.Clean(raw)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("%s %q is not a safe site asset path", field, raw)
	}
	return nil
}

// NormalizedCover returns the site-relative path for a local cover, or "" for
// an external or empty cover.
func NormalizedCover(raw string) string {
	if raw == "" || strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return ""
	}
	return path.Clean(raw)
}

func validateBodyHeadings(body string) error {
	prose := stripCodeFences(body)
	if h1Re.MatchString(prose) || setextH1Re.MatchString(prose) {
		return fmt.Errorf("body must not contain level-1 headings; start at ## so the page keeps one <h1>")
	}
	return nil
}

func stripCodeFences(body string) string {
	var out []string
	inFence := false
	fence := ""
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = true
				fence = trimmed[:3]
				continue
			}
			out = append(out, line)
			continue
		}
		if strings.HasPrefix(trimmed, fence) {
			inFence = false
			fence = ""
		}
	}
	return strings.Join(out, "\n")
}

func firstParagraph(body string) string {
	for _, para := range strings.Split(stripCodeFences(body), "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" || headingRe.MatchString(para) {
			continue
		}
		para = inlineStripRe.ReplaceAllString(para, "")
		para = strings.Join(strings.Fields(para), " ")
		if para != "" {
			return para
		}
	}
	return ""
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

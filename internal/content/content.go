// Package content loads Markdown files with YAML frontmatter from the content
// directory, validates their metadata, and exposes typed Post and Project
// values for rendering. It contains no HTML rendering itself.
package content

import (
	"errors"
	"fmt"
	"os"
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
	File        string            `yaml:"-"`
	Title       string            `yaml:"title"`
	Description string            `yaml:"description"`
	DateStr     string            `yaml:"date"`
	UpdatedStr  string            `yaml:"updated"`
	Slug        string            `yaml:"slug"`
	Tags        []string          `yaml:"tags"`
	Draft       bool              `yaml:"draft"`
	Cover       string            `yaml:"cover"`
	Author      string            `yaml:"author"`
	Body        string            `yaml:"-"`
	Meta        map[string]string `yaml:"-"`
}

// Project is a validated portfolio entry.
type Project struct {
	File        string   `yaml:"-"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Stack       []string `yaml:"stack"`
	Repo        string   `yaml:"repo"`
	Demo        string   `yaml:"demo"`
	Featured    bool     `yaml:"featured"`
	Order       int      `yaml:"order"`
	Body        string   `yaml:"-"`
}

var (
	frontmatterDelim = regexp.MustCompile(`(?s)\A---[ \t]*\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|\z)`)
	slugRe           = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	dateRe           = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	headingRe        = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	wordRe           = regexp.MustCompile(`[\p{L}\p{N}']+`)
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
	return src[m[2]:m[3]], src[m[3]:], nil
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
	dec := yaml.NewDecoder(strings.NewReader(fm))
	dec.KnownFields(true) // reject unknown keys early via error below
	if err := dec.Decode(p); err != nil {
		// Re-decode loosely to surface a clearer message including key names.
		var generic map[string]interface{}
		_ = yaml.Unmarshal([]byte(fm), &generic)
		return nil, fmt.Errorf("%s: bad frontmatter: %v", path, err)
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return p, nil
}

// Validate enforces required fields, formats, and defaults on a post.
func (p *Post) Validate() error {
	name := filepath.Base(p.File)
	check := func(format string, args ...interface{}) error {
		return fmt.Errorf("post %s: %s", name, fmt.Sprintf(format, args...))
	}
	if strings.TrimSpace(p.Title) == "" {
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
	if !slugRe.MatchString(p.Slug) {
		return check("invalid slug %q (must match ^[a-z0-9]+(-[a-z0-9]+)*$)", p.Slug)
	}
	for i, t := range p.Tags {
		t = strings.TrimSpace(t)
		if t == "" {
			return check("empty tag at position %d", i+1)
		}
		p.Tags[i] = t
	}
	if p.Description == "" {
		p.Description = firstParagraph(p.Body)
		if r := []rune(p.Description); len(r) > 160 {
			p.Description = string(r[:157]) + "…"
		}
	}
	if p.Author == "" {
		p.Author = "-" // replaced with site author by the builder
	}
	return nil
}

// LoadProject parses and validates one project file.
func LoadProject(path string) (*Project, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	fm, body, err := SplitFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	pr := &Project{File: path, Body: body}
	dec := yaml.NewDecoder(strings.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(pr); err != nil {
		return nil, fmt.Errorf("%s: bad frontmatter: %v", path, err)
	}
	name := filepath.Base(path)
	if strings.TrimSpace(pr.Title) == "" {
		return nil, fmt.Errorf("project %s: title is required", name)
	}
	if strings.TrimSpace(pr.Description) == "" {
		return nil, fmt.Errorf("project %s: description is required", name)
	}
	if pr.Repo == "" && pr.Demo == "" {
		return nil, fmt.Errorf("project %s: at least one of repo or demo is required", name)
	}
	for u, field := range map[string]string{"repo": pr.Repo, "demo": pr.Demo} {
		if field != "" && !strings.HasPrefix(field, "http://") && !strings.HasPrefix(field, "https://") {
			return nil, fmt.Errorf("project %s: %s URL %q must be absolute", name, u, field)
		}
	}
	return pr, nil
}

// LoadAllPosts loads, validates, sorts (newest first), and dedupes all posts.
// Drafts are excluded unless cfg says otherwise via includeDrafts.
func LoadAllPosts(dir string, includeDrafts bool) ([]*Post, map[string]int, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	var posts []*Post
	tagCounts := map[string]int{}
	seen := map[string]string{}
	for _, f := range files {
		p, err := LoadPost(f)
		if err != nil {
			return nil, nil, err
		}
		if p.Draft && !includeDrafts {
			continue
		}
		if prev, ok := seen[p.Slug]; ok {
			return nil, nil, fmt.Errorf("duplicate slug %q in %s and %s", p.Slug, prev, p.File)
		}
		seen[p.Slug] = p.File
		posts = append(posts, p)
		for _, t := range p.Tags {
			tagCounts[t]++
		}
	}
	sort.SliceStable(posts, func(i, j int) bool {
		if posts[i].DateStr == posts[j].DateStr {
			return posts[i].Slug < posts[j].Slug
		}
		return posts[i].DateStr > posts[j].DateStr
	})
	return posts, tagCounts, nil
}

// LoadAllProjects loads and sorts projects (order asc, then title).
func LoadAllProjects(dir string) ([]*Project, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var projects []*Project
	for _, f := range files {
		pr, err := LoadProject(f)
		if err != nil {
			return nil, err
		}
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

// WordCount counts words in the markdown body (headings, list markers and
// code fences excluded conservatively — we count visible words only).
func WordCount(body string) int {
	// Strip fenced code blocks; reading time covers prose.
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

func stripCodeFences(body string) string {
	var out []string
	inFence := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") || strings.HasPrefix(strings.TrimSpace(line), "~~~") {
			inFence = !inFence
			continue
		}
		if !inFence {
			out = append(out, line)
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
		// Crude inline-markdown removal for summaries.
		para = regexp.MustCompile("[*_`>#]").ReplaceAllString(para, "")
		para = strings.Join(strings.Fields(para), " ")
		if para != "" {
			return para
		}
	}
	return ""
}

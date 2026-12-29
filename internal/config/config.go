// Package config loads and validates site configuration from site.yml and
// environment overrides. All generated URLs are derived from Site.BaseURL,
// which must be a valid absolute URL; its path becomes the base path for
// internal links so the site can be hosted at a domain root or a subpath.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Social is a single profile link shown on the home page, About page, and footer.
type Social struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// Focus is a technical-interest entry shown on the home page.
type Focus struct {
	Title  string   `yaml:"title"`
	Detail string   `yaml:"detail"`
	Tools  []string `yaml:"tools"`
}

// Site holds all site-level configuration. Identity information lives here so
// personal details can be customized in one file.
type Site struct {
	Title          string   `yaml:"title"`
	Description    string   `yaml:"description"`
	BaseURL        string   `yaml:"base_url"`
	Author         string   `yaml:"author"`
	Role           string   `yaml:"role"`
	Tagline        string   `yaml:"tagline"`
	Intro          string   `yaml:"intro"`
	BlogIntro      string   `yaml:"blog_intro"`
	Email          string   `yaml:"email"`
	Organization   string   `yaml:"organization"`
	RepoURL        string   `yaml:"repo_url"`
	TwitterHandle  string   `yaml:"twitter"`
	Language       string   `yaml:"language"`
	Social         []Social `yaml:"social"`
	Focus          []Focus  `yaml:"focus"`
	WordsPerMinute int      `yaml:"words_per_minute"`
	PostsPerPage   int      `yaml:"posts_per_page"`
	HomePosts      int      `yaml:"home_posts"`
	HomeProjects   int      `yaml:"home_projects"`
	ContentDir     string   `yaml:"content_dir"`
	OutputDir      string   `yaml:"output_dir"`

	// basePath is derived from BaseURL by Validate. It always starts and ends
	// with "/" (e.g. "/" or "/go-personal-blog/").
	basePath string
}

var (
	languageRe = regexp.MustCompile(`^[a-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$`)
	twitterRe  = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
	emailRe    = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9](?:[A-Za-z0-9\-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9\-]*[A-Za-z0-9])?)+$`)
)

// defaults returns the built-in configuration; site.yml may override any key.
func defaults() *Site {
	return &Site{
		Title:          "Untitled Blog",
		Description:    "A personal developer blog.",
		BaseURL:        "http://localhost:8080/",
		Author:         "Site Author",
		Role:           "Software Developer",
		Tagline:        "Notes on software engineering.",
		Intro:          "Welcome to my developer blog.",
		BlogIntro:      "Articles on software engineering and building reliable software.",
		Language:       "en",
		WordsPerMinute: 200,
		PostsPerPage:   10,
		HomePosts:      3,
		HomeProjects:   4,
		ContentDir:     "content",
		OutputDir:      "public",
	}
}

// Load reads and validates a YAML config file. An empty path yields the
// defaults. A non-empty path that does not exist is an error. Environment
// overrides (BLOG_BASE_URL) are applied before validation.
func Load(path string) (*Site, error) {
	s := defaults()
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("config: read %s: %w", path, err)
		}
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(s); err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("config: parse %s: %w", path, err)
		}
		// Reject trailing YAML documents so configuration cannot silently
		// contain a second, ignored block.
		var extra yaml.Node
		if err := dec.Decode(&extra); err == nil {
			return nil, fmt.Errorf("config: parse %s: multiple YAML documents are not allowed", path)
		} else if !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("config: parse %s: %w", path, err)
		}
	}
	if v := strings.TrimSpace(os.Getenv("BLOG_BASE_URL")); v != "" {
		s.BaseURL = v
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate checks required fields, normalizes values, and derives the base path.
func (s *Site) Validate() error {
	s.Title = strings.TrimSpace(s.Title)
	s.Description = strings.TrimSpace(s.Description)
	s.Author = strings.TrimSpace(s.Author)
	s.Role = strings.TrimSpace(s.Role)
	s.Tagline = strings.TrimSpace(s.Tagline)
	s.Intro = strings.TrimSpace(s.Intro)
	s.BlogIntro = strings.TrimSpace(s.BlogIntro)
	s.Email = strings.TrimSpace(s.Email)
	s.Organization = strings.TrimSpace(s.Organization)
	s.RepoURL = strings.TrimSpace(s.RepoURL)
	s.TwitterHandle = strings.TrimPrefix(strings.TrimSpace(s.TwitterHandle), "@")

	if s.Title == "" {
		return fmt.Errorf("config: title is required")
	}
	if s.Description == "" {
		return fmt.Errorf("config: description is required")
	}
	if s.Author == "" {
		return fmt.Errorf("config: author is required")
	}
	if s.BlogIntro == "" {
		s.BlogIntro = s.Description
	}
	if err := s.validateBaseURL(); err != nil {
		return err
	}
	if s.Language == "" {
		s.Language = "en"
	}
	s.Language = strings.TrimSpace(s.Language)
	if !languageRe.MatchString(s.Language) {
		return fmt.Errorf("config: language %q must look like a BCP 47 tag such as \"en\" or \"en-US\"", s.Language)
	}
	if s.TwitterHandle != "" && !twitterRe.MatchString(s.TwitterHandle) {
		return fmt.Errorf("config: twitter handle %q is invalid", s.TwitterHandle)
	}
	if s.RepoURL != "" {
		if err := validateHTTPURL("repo_url", s.RepoURL); err != nil {
			return err
		}
	}
	if s.Email != "" && (len(s.Email) > 254 || !emailRe.MatchString(s.Email)) {
		return fmt.Errorf("config: email %q is not a valid email address", s.Email)
	}
	seenSocial := map[string]string{}
	for i := range s.Social {
		s.Social[i].Name = strings.TrimSpace(s.Social[i].Name)
		s.Social[i].URL = strings.TrimSpace(s.Social[i].URL)
		if s.Social[i].Name == "" {
			return fmt.Errorf("config: social[%d].name is required", i)
		}
		if err := validateHTTPURL(fmt.Sprintf("social[%d].url", i), s.Social[i].URL); err != nil {
			return err
		}
		key := strings.ToLower(s.Social[i].URL)
		if prev, ok := seenSocial[key]; ok {
			return fmt.Errorf("config: social URL %q is duplicated (%s and %s)", s.Social[i].URL, prev, s.Social[i].Name)
		}
		seenSocial[key] = s.Social[i].Name
	}
	if s.WordsPerMinute <= 0 {
		return fmt.Errorf("config: words_per_minute must be positive")
	}
	if s.PostsPerPage <= 0 {
		return fmt.Errorf("config: posts_per_page must be positive")
	}
	if s.HomePosts <= 0 {
		return fmt.Errorf("config: home_posts must be positive")
	}
	if s.HomeProjects <= 0 {
		return fmt.Errorf("config: home_projects must be positive")
	}
	seenFocus := map[string]string{}
	for i := range s.Focus {
		s.Focus[i].Title = strings.TrimSpace(s.Focus[i].Title)
		s.Focus[i].Detail = strings.TrimSpace(s.Focus[i].Detail)
		if s.Focus[i].Title == "" {
			return fmt.Errorf("config: focus[%d].title is required", i)
		}
		if s.Focus[i].Detail == "" {
			return fmt.Errorf("config: focus[%d].detail is required", i)
		}
		if len(s.Focus[i].Title) > 80 {
			return fmt.Errorf("config: focus[%d].title is too long", i)
		}
		if len(s.Focus[i].Detail) > 300 {
			return fmt.Errorf("config: focus[%d].detail is too long", i)
		}
		key := strings.ToLower(s.Focus[i].Title)
		if prev, ok := seenFocus[key]; ok {
			return fmt.Errorf("config: focus title %q is duplicated (%s and %d)", s.Focus[i].Title, prev, i)
		}
		seenFocus[key] = s.Focus[i].Title
		seenTools := map[string]bool{}
		tools := make([]string, 0, len(s.Focus[i].Tools))
		for _, tool := range s.Focus[i].Tools {
			tool = strings.TrimSpace(tool)
			if tool == "" {
				return fmt.Errorf("config: focus[%d].tools contains an empty value", i)
			}
			lower := strings.ToLower(tool)
			if seenTools[lower] {
				continue
			}
			seenTools[lower] = true
			tools = append(tools, tool)
		}
		s.Focus[i].Tools = tools
	}
	contentDir, err := cleanRelativeDir("content_dir", s.ContentDir)
	if err != nil {
		return err
	}
	outputDir, err := cleanRelativeDir("output_dir", s.OutputDir)
	if err != nil {
		return err
	}
	if dirsOverlap(contentDir, outputDir) {
		return fmt.Errorf("config: output_dir %q must not overlap content_dir %q", outputDir, contentDir)
	}
	s.ContentDir = contentDir
	s.OutputDir = outputDir
	return nil
}

func (s *Site) validateBaseURL() error {
	raw := strings.TrimSpace(s.BaseURL)
	if raw == "" {
		return fmt.Errorf("config: base_url is required")
	}
	if strings.ContainsAny(raw, " \t\r\n") {
		return fmt.Errorf("config: base_url %q must not contain whitespace", raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("config: base_url %q is invalid: %v", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("config: base_url %q must start with http:// or https://", raw)
	}
	if u.Host == "" {
		return fmt.Errorf("config: base_url %q must include a host", raw)
	}
	if u.User != nil {
		return fmt.Errorf("config: base_url %q must not include credentials", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("config: base_url %q must not include a query or fragment", raw)
	}
	p := u.Path
	if p == "" {
		p = "/"
	}
	p = path.Clean("/" + strings.TrimPrefix(p, "/"))
	if p != "/" {
		p += "/"
	} else {
		p = "/"
	}
	u.Path = p
	u.RawPath = ""
	s.BaseURL = u.String()
	s.basePath = p
	return nil
}

// BasePath returns the URL path prefix for the site, always starting and
// ending with "/" (e.g. "/" or "/go-personal-blog/").
func (s *Site) BasePath() string {
	if s.basePath == "" {
		return "/"
	}
	return s.basePath
}

// AbsURL joins a site-relative path (without a leading slash) onto the
// absolute BaseURL. Callers include the trailing slash for page URLs.
func (s *Site) AbsURL(rel string) string {
	rel = strings.TrimPrefix(strings.TrimSpace(rel), "/")
	return s.BaseURL + rel
}

// RelURL returns a root-relative URL that includes the configured base path.
// It is used for every href/src in generated HTML and for markdown links that
// start with "/".
func (s *Site) RelURL(rel string) string {
	rel = strings.TrimPrefix(strings.TrimSpace(rel), "/")
	bp := s.BasePath()
	if bp == "/" {
		return "/" + rel
	}
	return bp + rel
}

// URL joins path parts onto the absolute BaseURL. Parts are trimmed of
// surrounding slashes; no trailing slash is added. New code should prefer
// AbsURL or RelURL, which make the slash convention explicit.
func (s *Site) URL(parts ...string) string {
	var cleaned []string
	for _, p := range parts {
		p = strings.Trim(p, "/")
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}
	if len(cleaned) == 0 {
		return s.BaseURL
	}
	return s.BaseURL + strings.Join(cleaned, "/")
}

func validateHTTPURL(field, raw string) error {
	if strings.ContainsAny(raw, " \t\r\n") {
		return fmt.Errorf("config: %s %q must not contain whitespace", field, raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("config: %s %q is invalid: %v", field, raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("config: %s %q must be an absolute http(s) URL", field, raw)
	}
	if u.User != nil {
		return fmt.Errorf("config: %s %q must not include credentials", field, raw)
	}
	return nil
}

func cleanRelativeDir(field, raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", fmt.Errorf("config: %s is required", field)
	}
	if strings.ContainsRune(v, '\x00') {
		return "", fmt.Errorf("config: %s contains an invalid character", field)
	}
	if filepath.IsAbs(v) || strings.HasPrefix(v, "/") || strings.HasPrefix(v, "\\") {
		return "", fmt.Errorf("config: %s %q must be a relative path", field, raw)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(v)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("config: %s %q is not a safe relative directory", field, raw)
	}
	return clean, nil
}

func dirsOverlap(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

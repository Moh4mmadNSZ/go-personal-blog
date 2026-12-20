// Package config loads site configuration from site.yml and environment
// overrides. All generated URLs are derived from Site.BaseURL, which must be
// a valid absolute URL ending with a slash.
package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Social is a single profile link shown in the header/footer and About page.
type Social struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// Site holds all site-level configuration.
type Site struct {
	Title          string   `yaml:"title"`
	Description    string   `yaml:"description"`
	BaseURL        string   `yaml:"base_url"`
	Author         string   `yaml:"author"`
	Tagline        string   `yaml:"tagline"`
	Intro          string   `yaml:"intro"`
	TwitterHandle  string   `yaml:"twitter"`
	Social         []Social `yaml:"social"`
	WordsPerMinute int      `yaml:"words_per_minute"`
	PostsPerPage   int      `yaml:"posts_per_page"`
	ContentDir     string   `yaml:"content_dir"`
	OutputDir      string   `yaml:"output_dir"`
}

// defaults returns the built-in configuration; site.yml may override any key.
func defaults() *Site {
	return &Site{
		Title:          "Untitled Blog",
		Description:    "A personal blog.",
		BaseURL:        "http://localhost:8080/",
		WordsPerMinute: 200,
		PostsPerPage:   10,
		ContentDir:     "content",
		OutputDir:      "public",
	}
}

// Load reads a YAML config file. An empty path or a missing file yields the
// defaults (with environment overrides applied). The result is validated.
func Load(path string) (*Site, error) {
	s := defaults()
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("config: read %s: %w", path, err)
		}
		if err == nil {
			if uerr := yaml.Unmarshal(data, s); uerr != nil {
				return nil, fmt.Errorf("config: parse %s: %w", path, uerr)
			}
		}
	}
	// Environment overrides make deployment-specific base URLs configurable
	// without editing committed files.
	if v := os.Getenv("BLOG_BASE_URL"); v != "" {
		s.BaseURL = v
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate checks required fields and normalises BaseURL to end with "/".
func (s *Site) Validate() error {
	if strings.TrimSpace(s.Title) == "" {
		return fmt.Errorf("config: title is required")
	}
	if s.WordsPerMinute <= 0 {
		return fmt.Errorf("config: words_per_minute must be positive")
	}
	if s.PostsPerPage <= 0 {
		return fmt.Errorf("config: posts_per_page must be positive")
	}
	s.BaseURL = strings.TrimSuffix(s.BaseURL, "/") + "/"
	if !strings.HasPrefix(s.BaseURL, "http://") && !strings.HasPrefix(s.BaseURL, "https://") {
		return fmt.Errorf("config: base_url %q must start with http:// or https://", s.BaseURL)
	}
	return nil
}

// URL joins relative paths onto the site base URL.
func (s *Site) URL(parts ...string) string {
	return s.BaseURL + strings.Join(parts, "/")
}

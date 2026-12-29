package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "site.yml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDefaults(t *testing.T) {
	t.Setenv("BLOG_BASE_URL", "")
	s, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if s.Title == "" || s.Author == "" || s.Description == "" {
		t.Fatalf("defaults missing required fields: %+v", s)
	}
	if s.WordsPerMinute != 200 || s.PostsPerPage != 10 || s.HomePosts != 3 || s.HomeProjects != 4 {
		t.Errorf("unexpected defaults: wpm=%d ppp=%d home=%d projects=%d", s.WordsPerMinute, s.PostsPerPage, s.HomePosts, s.HomeProjects)
	}
	if s.BasePath() != "/" || s.BaseURL != "http://localhost:8080/" {
		t.Errorf("unexpected base URL/path: %q %q", s.BaseURL, s.BasePath())
	}
}

func TestLoadOverridesAndStrictness(t *testing.T) {
	p := writeTempConfig(t, `
title: "My Site"
description: "A description"
base_url: "https://example.com/blog"
author: "Jane"
role: "Engineer"
tagline: "Tagline"
intro: "Intro"
blog_intro: "Blog intro"
repo_url: "https://github.com/jane/site"
twitter: "@jane_doe"
language: "en-US"
social:
  - name: "GitHub"
    url: "https://github.com/jane"
focus:
  - title: " Backend "
    detail: " Go services "
    tools: [" Go ", "go", "PostgreSQL"]
words_per_minute: 180
posts_per_page: 5
home_posts: 2
home_projects: 3
content_dir: "content"
output_dir: "dist"
`)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "My Site" || s.Author != "Jane" || s.PostsPerPage != 5 || s.OutputDir != "dist" {
		t.Errorf("config not applied: %+v", s)
	}
	if s.BaseURL != "https://example.com/blog/" || s.BasePath() != "/blog/" {
		t.Errorf("base normalization: %q %q", s.BaseURL, s.BasePath())
	}
	if s.TwitterHandle != "jane_doe" {
		t.Errorf("twitter handle = %q", s.TwitterHandle)
	}
	if s.HomeProjects != 3 {
		t.Errorf("home_projects = %d, want 3", s.HomeProjects)
	}
	if len(s.Focus) != 1 || s.Focus[0].Title != "Backend" || s.Focus[0].Detail != "Go services" {
		t.Errorf("focus not trimmed: %+v", s.Focus)
	}
	if len(s.Focus[0].Tools) != 2 || s.Focus[0].Tools[0] != "Go" || s.Focus[0].Tools[1] != "PostgreSQL" {
		t.Errorf("focus tools not normalized: %#v", s.Focus[0].Tools)
	}

	_, err = Load(writeTempConfig(t, "title: X\nunknown_key: yes\n"))
	if err == nil || !strings.Contains(err.Error(), "unknown_key") {
		t.Errorf("expected unknown field error, got %v", err)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Setenv("BLOG_BASE_URL", "")
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yml")); err == nil {
		t.Fatal("expected error for missing config file")
	}
	_, err := Load(writeTempConfig(t, "title: A\ntitle: B\n"))
	if err == nil || !strings.Contains(err.Error(), "already defined") && !strings.Contains(err.Error(), "parse") {
		t.Fatalf("expected duplicate key parse error, got %v", err)
	}
	// Multiple YAML documents must be rejected.
	_, err = Load(writeTempConfig(t, "title: One\n---\ntitle: Two\n"))
	if err == nil || !strings.Contains(err.Error(), "multiple YAML documents") {
		t.Fatalf("expected multiple documents error, got %v", err)
	}
	// Empty file keeps defaults and is valid.
	if _, err := Load(writeTempConfig(t, "")); err != nil {
		t.Fatalf("empty config should use defaults: %v", err)
	}
}

func TestEnvironmentOverride(t *testing.T) {
	p := writeTempConfig(t, `
title: "Site"
description: "Desc"
author: "Jane"
base_url: "https://example.com/old/"
`)
	t.Setenv("BLOG_BASE_URL", "https://pages.example.org/new-repo")
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.BaseURL != "https://pages.example.org/new-repo/" || s.BasePath() != "/new-repo/" {
		t.Errorf("env override failed: %q %q", s.BaseURL, s.BasePath())
	}
	t.Setenv("BLOG_BASE_URL", "ftp://bad.example/")
	if _, err := Load(p); err == nil {
		t.Error("expected invalid env base URL to fail validation")
	}
}

func TestValidationRules(t *testing.T) {
	base := func() *Site {
		s := defaults()
		s.BaseURL = "https://example.com/"
		return s
	}
	cases := []struct {
		name   string
		mutate func(*Site)
		want   string
	}{
		{"missing title", func(s *Site) { s.Title = " " }, "title is required"},
		{"missing description", func(s *Site) { s.Description = "" }, "description is required"},
		{"missing author", func(s *Site) { s.Author = "" }, "author is required"},
		{"relative base url", func(s *Site) { s.BaseURL = "example.com" }, "must start with http"},
		{"base url credentials", func(s *Site) { s.BaseURL = "https://u:p@example.com/" }, "credentials"},
		{"base url query", func(s *Site) { s.BaseURL = "https://example.com/?a=1" }, "query or fragment"},
		{"base url space", func(s *Site) { s.BaseURL = "https://example.com/a b/" }, "whitespace"},
		{"bad language", func(s *Site) { s.Language = "english" }, "language"},
		{"bad twitter", func(s *Site) { s.TwitterHandle = "bad handle!" }, "twitter"},
		{"bad repo", func(s *Site) { s.RepoURL = "github.com/x/y" }, "repo_url"},
		{"bad email", func(s *Site) { s.Email = "not-an-email" }, "valid email address"},
		{"email with whitespace", func(s *Site) { s.Email = "a b@example.com" }, "valid email address"},
		{"email missing tld", func(s *Site) { s.Email = "user@localhost" }, "valid email address"},
		{"email with mailto prefix", func(s *Site) { s.Email = "mailto:user@example.com" }, "valid email address"},
		{"social missing name", func(s *Site) { s.Social = []Social{{URL: "https://x.test/"}} }, "name is required"},
		{"social relative", func(s *Site) { s.Social = []Social{{Name: "X", URL: "/x"}} }, "absolute http"},
		{"social duplicate", func(s *Site) {
			s.Social = []Social{{Name: "A", URL: "https://x.test/"}, {Name: "B", URL: "https://X.test/"}}
		}, "duplicated"},
		{"zero wpm", func(s *Site) { s.WordsPerMinute = 0 }, "words_per_minute"},
		{"zero posts per page", func(s *Site) { s.PostsPerPage = 0 }, "posts_per_page"},
		{"zero home posts", func(s *Site) { s.HomePosts = 0 }, "home_posts"},
		{"zero home projects", func(s *Site) { s.HomeProjects = 0 }, "home_projects"},
		{"focus missing title", func(s *Site) { s.Focus = []Focus{{Detail: "D"}} }, "focus[0].title"},
		{"focus missing detail", func(s *Site) { s.Focus = []Focus{{Title: "T"}} }, "focus[0].detail"},
		{"focus duplicate title", func(s *Site) {
			s.Focus = []Focus{{Title: "Go", Detail: "A"}, {Title: " go ", Detail: "B"}}
		}, "duplicated"},
		{"focus blank tool", func(s *Site) { s.Focus = []Focus{{Title: "Go", Detail: "A", Tools: []string{" "}}} }, "empty value"},
		{"focus long title", func(s *Site) { s.Focus = []Focus{{Title: strings.Repeat("x", 81), Detail: "A"}} }, "title is too long"},
		{"focus long detail", func(s *Site) { s.Focus = []Focus{{Title: "Go", Detail: strings.Repeat("x", 301)}} }, "detail is too long"},
		{"absolute output", func(s *Site) { s.OutputDir = "/tmp/out" }, "relative path"},
		{"traversal output", func(s *Site) { s.OutputDir = "../out" }, "safe relative"},
		{"root output", func(s *Site) { s.OutputDir = "." }, "safe relative"},
		{"output equals content", func(s *Site) { s.OutputDir = "content" }, "must not overlap"},
		{"output inside content", func(s *Site) { s.OutputDir = "content/public" }, "must not overlap"},
		{"content inside output", func(s *Site) { s.ContentDir = "public/content" }, "must not overlap"},
		{"absolute content", func(s *Site) { s.ContentDir = "/srv/content" }, "relative path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := base()
			tc.mutate(s)
			err := s.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not contain %q", err, tc.want)
			}
		})
	}
}

func TestURLHelpers(t *testing.T) {
	s := defaults()
	s.BaseURL = "https://example.com/blog"
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := s.RelURL(""); got != "/blog/" {
		t.Errorf("RelURL('') = %q", got)
	}
	if got := s.RelURL("assets/style.css"); got != "/blog/assets/style.css" {
		t.Errorf("RelURL asset = %q", got)
	}
	if got := s.RelURL("/blog/post/"); got != "/blog/blog/post/" {
		t.Errorf("RelURL trims only one leading slash: %q", got)
	}
	if got := s.AbsURL("rss.xml"); got != "https://example.com/blog/rss.xml" {
		t.Errorf("AbsURL = %q", got)
	}
	if got := s.AbsURL(""); got != "https://example.com/blog/" {
		t.Errorf("AbsURL root = %q", got)
	}
	if got := s.URL("blog", "/post/"); got != "https://example.com/blog/blog/post" {
		t.Errorf("URL = %q", got)
	}

	root := defaults()
	root.BaseURL = "https://example.com"
	if err := root.Validate(); err != nil {
		t.Fatal(err)
	}
	if root.BasePath() != "/" || root.RelURL("blog/") != "/blog/" {
		t.Errorf("root base path helpers: %q %q", root.BasePath(), root.RelURL("blog/"))
	}
}

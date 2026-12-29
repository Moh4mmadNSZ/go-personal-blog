package content

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSplitFrontmatter(t *testing.T) {
	fm, body, err := SplitFrontmatter("---\ntitle: Hello\n---\nBody here\n")
	if err != nil {
		t.Fatal(err)
	}
	if fm != "title: Hello" || body != "Body here\n" {
		t.Errorf("got fm=%q body=%q", fm, body)
	}

	fm, body, err = SplitFrontmatter("\ufeff---\r\ntitle: CRLF\r\n---\r\nBody\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fm, "title: CRLF") || body != "Body\r\n" {
		t.Errorf("CRLF/BOM: fm=%q body=%q", fm, body)
	}

	fm, body, err = SplitFrontmatter("---\n---\nBody")
	if err != nil || fm != "" || body != "Body" {
		t.Errorf("empty frontmatter: fm=%q body=%q err=%v", fm, body, err)
	}

	if _, _, err := SplitFrontmatter("# No frontmatter\n"); err == nil {
		t.Error("expected ErrNoFrontmatter")
	}
}

func TestParseDate(t *testing.T) {
	d, err := ParseDate("2026-12-18")
	if err != nil || d.Year() != 2026 || d.Month() != 12 || d.Day() != 18 || d.Location().String() != "UTC" {
		t.Fatalf("unexpected parsed date %v err=%v", d, err)
	}
	for _, bad := range []string{"", "2026-1-2", "18-12-2026", "2026-12-18T10:00:00Z", "2026-02-30"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) should fail", bad)
		}
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello, World!":          "hello-world",
		"  Go & Static Sites  ":  "go-static-sites",
		"Already-a_slug":         "already-a-slug",
		"---leading/trailing---": "leading-trailing",
		"Go 1.22 in 2026":        "go-1-22-in-2026",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadPostDefaultsAndNormalization(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "post.md", `---
title: "A Practical Guide to Go"
date: 2026-12-18
tags: [" Go ", "go", "Backend"]
cover: "assets/images/cover.png"
---
Intro paragraph with **bold** and `+"`code`"+`.

## Section

More text.
`)
	post, err := LoadPost(p)
	if err != nil {
		t.Fatal(err)
	}
	if post.Slug != "a-practical-guide-to-go" {
		t.Errorf("slug = %q", post.Slug)
	}
	if post.Description != "Intro paragraph with bold and code." {
		t.Errorf("derived description = %q", post.Description)
	}
	if len(post.Tags) != 2 || post.Tags[0] != "Go" || post.Tags[1] != "Backend" {
		t.Errorf("tags = %#v", post.Tags)
	}
	if post.Author != "" {
		t.Errorf("author should stay empty for builder defaulting, got %q", post.Author)
	}
	if post.Draft {
		t.Error("draft should default to false")
	}
	if NormalizedCover(post.Cover) != "assets/images/cover.png" {
		t.Errorf("cover = %q", post.Cover)
	}
}

func TestLoadPostExplicitFieldsAndLongDescriptionTruncation(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("word ", 60)
	p := writeFile(t, dir, "long.md", "---\ntitle: Long\ndate: \"2026-01-01\"\nslug: custom-slug\ndescription: \"Explicit summary\"\nupdated: \"2026-01-05\"\nauthor: \"Guest\"\ndraft: true\ncover: \"https://cdn.example.com/c.png\"\n---\n"+long+"\n")
	post, err := LoadPost(p)
	if err != nil {
		t.Fatal(err)
	}
	if post.Slug != "custom-slug" || post.Description != "Explicit summary" || post.UpdatedStr != "2026-01-05" || post.Author != "Guest" || !post.Draft {
		t.Errorf("explicit fields not preserved: %+v", post)
	}
	if NormalizedCover(post.Cover) != "" {
		t.Errorf("external cover should not normalize to local path: %q", post.Cover)
	}

	p2 := writeFile(t, dir, "fallback.md", "---\ntitle: Fallback\ndate: 2026-01-01\n---\n"+long+"\n")
	post2, err := LoadPost(p2)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(post2.Description)); n > 160 {
		t.Errorf("derived description has %d runes, want <=160", n)
	}
	if !strings.HasSuffix(post2.Description, "…") {
		t.Errorf("truncated description should end with ellipsis: %q", post2.Description)
	}
}

func TestLoadPostValidationErrors(t *testing.T) {
	base := "---\ntitle: Good\ndate: 2026-01-01\n---\nA real paragraph for the description.\n"
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"missing title", "---\ndate: 2026-01-01\n---\nBody paragraph.\n", "title is required"},
		{"long title", "---\ntitle: " + strings.Repeat("x", 121) + "\ndate: 2026-01-01\n---\nBody paragraph.\n", "longer than 120"},
		{"missing date", "---\ntitle: X\n---\nBody paragraph.\n", "date is required"},
		{"bad date", "---\ntitle: X\ndate: 01/02/2026\n---\nBody paragraph.\n", "YYYY-MM-DD"},
		{"invalid calendar date", "---\ntitle: X\ndate: 2026-02-30\n---\nBody paragraph.\n", "date"},
		{"bad updated", "---\ntitle: X\ndate: 2026-01-01\nupdated: tomorrow\n---\nBody paragraph.\n", "updated"},
		{"updated before date", "---\ntitle: X\ndate: 2026-01-02\nupdated: 2026-01-01\n---\nBody paragraph.\n", "before date"},
		{"bad slug", "---\ntitle: X\ndate: 2026-01-01\nslug: Not A Slug\n---\nBody paragraph.\n", "invalid slug"},
		{"slug leading dash", "---\ntitle: X\ndate: 2026-01-01\nslug: -bad\n---\nBody paragraph.\n", "invalid slug"},
		{"empty tag", "---\ntitle: X\ndate: 2026-01-01\ntags: [go, \"  \"]\n---\nBody paragraph.\n", "empty tag"},
		{"empty body", "---\ntitle: X\ndate: 2026-01-01\ndescription: Desc\n---\n   \n", "body is empty"},
		{"missing description", "---\ntitle: X\ndate: 2026-01-01\n---\n```go\nfmt.Println(\"only code\")\n```\n", "description is required"},
		{"h1 heading", base + "\n# Not allowed\n", "level-1 headings"},
		{"h1 after code block", base + "\n```\n# comment in code\n```\n\n# Real H1\n", "level-1 headings"},
		{"setext h1", base + "\nTitle\n=====\n", "level-1 headings"},
		{"unknown field", "---\ntitle: X\ndate: 2026-01-01\ntypo: value\n---\nBody paragraph.\n", "typo"},
		{"bad yaml", "---\ntitle: [unclosed\n---\nBody.\n", "bad frontmatter"},
		{"duplicate yaml key", "---\ntitle: A\ntitle: B\ndate: 2026-01-01\n---\nBody paragraph.\n", "bad frontmatter"},
		{"no frontmatter", "# Just markdown\n", "missing YAML frontmatter"},
		{"empty frontmatter", "---\n---\nBody paragraph.\n", "empty frontmatter"},
		{"bad cover path", "---\ntitle: X\ndate: 2026-01-01\ncover: \"../secret.png\"\n---\nBody paragraph.\n", "safe site asset path"},
		{"bad cover url", "---\ntitle: X\ndate: 2026-01-01\ncover: \"https://\"\n---\nBody paragraph.\n", "cover"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			p := writeFile(t, dir, "bad.md", tc.raw)
			_, err := LoadPost(p)
			if err == nil {
				t.Fatalf("expected error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not contain %q", err, tc.want)
			}
		})
	}
}

func TestHashHeadingIsNotRejectedAsHeadingMarker(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "ok.md", "---\ntitle: Tags\ndate: 2026-01-01\n---\nUse #hashtags in prose without trouble.\n\n## Allowed heading\n")
	if _, err := LoadPost(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadAllPostsOrderingDraftsAndDuplicates(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.md", "---\ntitle: Alpha\ndate: 2026-01-02\ntags: [go]\n---\nAlpha body paragraph.\n")
	writeFile(t, dir, "b.md", "---\ntitle: Beta\ndate: 2026-01-02\ntags: [go]\n---\nBeta body paragraph.\n")
	writeFile(t, dir, "c.md", "---\ntitle: Gamma\ndate: 2025-12-31\n---\nGamma body paragraph.\n")
	writeFile(t, dir, "draft.md", "---\ntitle: Secret Draft\ndate: 2026-12-31\ndraft: true\ntags: [secret]\n---\nDraft body paragraph.\n")

	published, tags, err := LoadAllPosts(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(published) != 3 {
		t.Fatalf("got %d published posts, want 3", len(published))
	}
	gotSlugs := []string{published[0].Slug, published[1].Slug, published[2].Slug}
	want := []string{"alpha", "beta", "gamma"}
	for i := range want {
		if gotSlugs[i] != want[i] {
			t.Errorf("order = %v, want %v", gotSlugs, want)
			break
		}
	}
	if _, ok := tags["secret"]; ok {
		t.Errorf("draft tag leaked into tag counts: %v", tags)
	}
	if tags["go"] != 2 {
		t.Errorf("tag counts = %v", tags)
	}

	all, allTags, err := LoadAllPosts(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 || all[0].Slug != "secret-draft" {
		t.Errorf("includeDrafts ordering wrong: %d first=%v", len(all), all[0].Slug)
	}
	if allTags["secret"] != 1 {
		t.Errorf("includeDrafts tag counts = %v", allTags)
	}

	// A draft whose slug matches a published post must fail, even when drafts
	// are excluded from output.
	writeFile(t, dir, "draft.md", "---\ntitle: Alpha\ndate: 2026-12-31\ndraft: true\n---\nDraft body paragraph.\n")
	_, _, err = LoadAllPosts(dir, false)
	if err == nil || !strings.Contains(err.Error(), "duplicate slug") {
		t.Fatalf("expected duplicate slug error across draft/published, got %v", err)
	}
}

func TestLoadAllPostsEmptyAndMissingDir(t *testing.T) {
	dir := t.TempDir()
	posts, tags, err := LoadAllPosts(dir, false)
	if err != nil || len(posts) != 0 || len(tags) != 0 {
		t.Fatalf("empty dir: posts=%d tags=%v err=%v", len(posts), tags, err)
	}
	if _, _, err := LoadAllPosts(filepath.Join(dir, "missing"), false); err == nil {
		t.Error("expected error for missing posts directory")
	}
}

func TestLoadAllPostsValidatesDraftsEvenWhenExcluded(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "draft.md", "---\ntitle: Draft\ndate: not-a-date\ndraft: true\n---\nDraft body.\n")
	if _, _, err := LoadAllPosts(dir, false); err == nil {
		t.Error("expected invalid draft metadata to fail validation")
	}
}

func TestProjects(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "second.md", `---
title: "Second Project"
description: "Second description."
category: "Web app"
stack: ["Go", "CSS"]
repo: "https://github.com/example/second"
demo: "https://example.com/demo"
featured: true
sample: true
order: 2
cover: "assets/images/second.png"
cover_alt: "A concept preview of the second project."
---
Body with ## Heading.
`)
	writeFile(t, dir, "first-file.md", `---
title: "First Project"
description: "First description."
stack: ["Go"]
repo: "https://github.com/example/first"
order: 1
---
`)
	projects, err := LoadAllProjects(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects", len(projects))
	}
	if projects[0].Title != "First Project" || projects[0].Slug != "first-file" {
		t.Errorf("first project = %+v", projects[0])
	}
	if projects[1].Slug != "second" || !projects[1].Featured || !projects[1].Sample || projects[1].Demo == "" {
		t.Errorf("second project = %+v", projects[1])
	}
	if projects[1].Category != "Web app" || projects[1].CoverAlt != "A concept preview of the second project." {
		t.Errorf("second project metadata = %+v", projects[1])
	}
	if _, err := LoadAllProjects(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected error for missing projects dir")
	}
}

func TestProjectValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"missing title", "---\ndescription: D\nstack: [Go]\nrepo: https://example.com/r\n---\n", "title is required"},
		{"missing description", "---\ntitle: T\nstack: [Go]\nrepo: https://example.com/r\n---\n", "description is required"},
		{"empty stack", "---\ntitle: T\ndescription: D\nstack: []\nrepo: https://example.com/r\n---\n", "at least one technology"},
		{"blank stack item", "---\ntitle: T\ndescription: D\nstack: [\" \"]\nrepo: https://example.com/r\n---\n", "empty tag"},
		{"missing links", "---\ntitle: T\ndescription: D\nstack: [Go]\n---\n", "at least one of repo or demo"},
		{"bad repo url", "---\ntitle: T\ndescription: D\nstack: [Go]\nrepo: github.com/x/y\n---\n", "absolute http(s)"},
		{"bad cover", "---\ntitle: T\ndescription: D\nstack: [Go]\nrepo: https://example.com/r\ncover: /abs.png\n---\n", "cover"},
		{"long category", "---\ntitle: T\ndescription: D\ncategory: \"" + strings.Repeat("c", 61) + "\"\nstack: [Go]\nrepo: https://example.com/r\n---\n", "category longer"},
		{"multiline category", "---\ntitle: T\ndescription: D\ncategory: \"Line one\\nLine two\"\nstack: [Go]\nrepo: https://example.com/r\n---\n", "single line"},
		{"long cover alt", "---\ntitle: T\ndescription: D\ncover_alt: \"" + strings.Repeat("a", 201) + "\"\nstack: [Go]\nrepo: https://example.com/r\n---\n", "cover_alt longer"},
		{"multiline cover alt", "---\ntitle: T\ndescription: D\ncover_alt: \"Line one\\nLine two\"\nstack: [Go]\nrepo: https://example.com/r\n---\n", "single line"},
		{"h1 body", "---\ntitle: T\ndescription: D\nstack: [Go]\nrepo: https://example.com/r\n---\n# Bad\n", "level-1 headings"},
		{"unknown field", "---\ntitle: T\ndescription: D\nstack: [Go]\nrepo: https://example.com/r\nfoo: bar\n---\n", "foo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			p := writeFile(t, dir, "p.md", tc.raw)
			_, err := LoadProject(p)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestDuplicateProjectSlug(t *testing.T) {
	dir := t.TempDir()
	body := "---\ntitle: T\ndescription: D\nstack: [Go]\nrepo: https://example.com/r\n---\n"
	writeFile(t, dir, "Same.md", body)
	writeFile(t, dir, "same.md", body)
	if _, err := LoadAllProjects(dir); err == nil || !strings.Contains(err.Error(), "duplicate project slug") {
		t.Fatalf("expected duplicate project slug error, got %v", err)
	}
}

func TestLoadPage(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "about.md", "---\ntitle: About\nupdated: 2026-12-20\n---\nFirst paragraph about me.\n\n## Focus\n\nDetails.\n")
	pg, err := LoadPage(p)
	if err != nil {
		t.Fatal(err)
	}
	if pg.Title != "About" || pg.Description != "First paragraph about me." || pg.UpdatedStr != "2026-12-20" {
		t.Errorf("page = %+v", pg)
	}

	bad := []struct {
		name string
		raw  string
		want string
	}{
		{"missing title", "---\ndescription: D\n---\nBody.\n", "title is required"},
		{"missing body", "---\ntitle: About\ndescription: D\n---\n  \n", "body is empty"},
		{"missing description", "---\ntitle: About\n---\n```\ncode only\n```\n", "description is required"},
		{"bad updated", "---\ntitle: About\ndescription: D\nupdated: soon\n---\nBody.\n", "updated"},
		{"h1", "---\ntitle: About\ndescription: D\n---\n# Heading\n", "level-1 headings"},
		{"unknown field", "---\ntitle: About\ndescription: D\nfoo: bar\n---\nBody.\n", "foo"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			p := writeFile(t, t.TempDir(), "about.md", tc.raw)
			_, err := LoadPage(p)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestReadingTime(t *testing.T) {
	words := func(n int) string {
		return strings.TrimSpace(strings.Repeat("word ", n))
	}
	if got := WordCount(words(200)); got != 200 {
		t.Errorf("WordCount = %d", got)
	}
	if got := ReadingMinutes(words(200), 200); got != 1 {
		t.Errorf("200 words at 200wpm = %d min, want 1", got)
	}
	if got := ReadingMinutes(words(201), 200); got != 2 {
		t.Errorf("201 words at 200wpm = %d min, want 2", got)
	}
	if got := ReadingMinutes("", 200); got != 1 {
		t.Errorf("empty body should be minimum 1 min, got %d", got)
	}
	if got := ReadingMinutes(words(400), 0); got != 2 {
		t.Errorf("invalid wpm should fall back to 200, got %d", got)
	}
	body := "Two words\n\n```go\n" + words(500) + "\n```\n\nMore prose here.\n"
	if got := WordCount(body); got != 5 {
		t.Errorf("code fence words should be excluded: got %d, want 5", got)
	}
	if got := WordCount("~~~\n" + words(300) + "\n~~~\n"); got != 0 {
		t.Errorf("tilde fence words should be excluded: got %d", got)
	}
}

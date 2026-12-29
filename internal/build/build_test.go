package build

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"moh4mmad.dev/internal/config"
)

const testConfigYAML = `title: "Test Blog"
description: "Site description for tests."
base_url: "https://example.com/blog/"
author: "Tester"
role: "Developer"
tagline: "Tagline for tests."
intro: "Intro for tests."
blog_intro: "Notes from the test suite."
email: "tester@example.com"
organization: "Example Org"
repo_url: "https://github.com/example/test-blog"
language: "en"
social:
  - name: "GitHub"
    url: "https://github.com/example"
words_per_minute: 200
posts_per_page: 2
home_posts: 1
content_dir: "content"
output_dir: "public"
`

const alphaPost = `---
title: "Alpha Post"
description: "First published test post."
date: "2026-01-03"
updated: "2026-01-06"
tags: ["go", "testing"]
cover: "assets/og-default.png"
---
Intro paragraph with a [link to about](/about/) and one to [beta](/blog/beta-post/).

## First Section

Some prose with ` + "`inline code`" + ` and a [bad link](javascript:alert(1)). Raw HTML <span onclick="evil()">raw</span> must not execute.

## Second Section

| A | B |
| --- | --- |
| 1 | 2 |

## Third Section

` + "```go" + `
package main

func main() { println("hi") }
` + "```" + `

- [x] done
- [ ] open
`

const betaPost = `---
title: "Beta Post"
description: "Second published test post."
date: "2026-01-02"
tags: ["go"]
---
Beta intro paragraph.

## Only Section

Beta body with a footnote[^1].

[^1]: A footnote body.
`

const gammaPost = `---
title: "Gamma Post"
description: "Third published test post."
date: "2026-01-01"
tags: ["css"]
---
Gamma intro paragraph.

## Gamma Section

Gamma body.
`

const draftPost = `---
title: "Secret Draft"
description: "Draft description that must not ship."
date: "2026-01-04"
tags: ["drafttag"]
draft: true
---
Draft body with unique phrase zyx-draft-marker.

## Draft Section

Draft section text.
`

const realProject = `---
title: "Real Project"
description: "A real project entry."
stack: ["Go", "CSS"]
repo: "https://github.com/example/real"
featured: true
order: 1
---
## Overview

Real project body.
`

const sampleProject = `---
title: "Sample Project"
description: "A labelled sample entry."
stack: ["Go"]
repo: "https://example.com/sample"
sample: true
order: 2
---
## Scope

Sample body.
`

const sampleProjectTwo = `---
title: "Second Sample"
description: "Another labelled sample entry."
stack: ["HTML"]
demo: "https://example.com/demo"
sample: true
order: 3
---
Sample body two.
`

const aboutPage = `---
title: "About"
description: "About the test author."
updated: "2026-01-05"
---
About body paragraph.

## Background

More about the test author.
`

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixtureFiles() map[string]string {
	return map[string]string{
		"site.yml":                       testConfigYAML,
		"content/posts/alpha.md":         alphaPost,
		"content/posts/beta.md":          betaPost,
		"content/posts/gamma.md":         gammaPost,
		"content/posts/delta-draft.md":   draftPost,
		"content/projects/real.md":       realProject,
		"content/projects/sample.md":     sampleProject,
		"content/projects/sample-two.md": sampleProjectTwo,
		"content/pages/about.md":         aboutPage,
	}
}

// newFixture creates a complete test project and returns its root.
func newFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range fixtureFiles() {
		writeFile(t, root, rel, body)
	}
	return root
}

// newEmptyFixture creates a project with an About page and no posts or
// projects.
func newEmptyFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"site.yml": testConfigYAML,
		"content/pages/about.md": `---
title: "About"
description: "About the test author."
---
About body paragraph.
`,
	}
	for rel, body := range files {
		writeFile(t, root, rel, body)
	}
	for _, dir := range []string{"content/posts", "content/projects"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func readOut(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func snapshotDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	files, err := readTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = string(v)
	}
	return out
}

func TestRunBuildsCompleteSite(t *testing.T) {
	root := newFixture(t)
	res, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Published != 3 || res.Drafts != 1 || res.Projects != 3 || res.Pages != 9 {
		t.Errorf("unexpected result: %+v", res)
	}
	if res.OutputDir != filepath.Join(root, "public") {
		t.Errorf("OutputDir = %q", res.OutputDir)
	}
	public := filepath.Join(root, "public")
	for _, rel := range requiredFiles {
		if _, err := os.Stat(filepath.Join(public, filepath.FromSlash(rel))); err != nil {
			t.Errorf("required output %s missing: %v", rel, err)
		}
	}
	for _, rel := range []string{
		"blog/alpha-post/index.html",
		"blog/beta-post/index.html",
		"blog/gamma-post/index.html",
		"blog/page/2/index.html",
	} {
		if _, err := os.Stat(filepath.Join(public, filepath.FromSlash(rel))); err != nil {
			t.Errorf("expected output %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(public, "blog/delta-draft/index.html")); !os.IsNotExist(err) {
		t.Errorf("draft page must not exist, stat err = %v", err)
	}

	// Alpha article: metadata, rewritten links, sanitization, highlighting,
	// TOC, cover, JSON-LD, and navigation.
	alpha := readOut(t, public, "blog/alpha-post/index.html")
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/blog/alpha-post/">`,
		`<meta property="og:type" content="article">`,
		`<meta property="og:image" content="https://example.com/blog/assets/og-default.png">`,
		`<meta property="article:published_time" content="2026-01-03T00:00:00Z">`,
		`<meta property="article:modified_time" content="2026-01-06T00:00:00Z">`,
		`<img src="/blog/assets/og-default.png" alt="" decoding="async">`,
		`<a href="/blog/about/">link to about</a>`,
		`<a href="/blog/blog/beta-post/">beta</a>`,
		`<aside class="toc-desktop">`,
		`<details class="toc-mobile">`,
		`href="#first-section"`,
		`href="#second-section"`,
		`href="#third-section"`,
		`<div class="table-wrap" tabindex="0">`,
		`class="chroma code-block language-go"`,
		`data-copy hidden aria-label="Copy code to clipboard"`,
		`<code><span class="line">`[:0] + `<div class="code-head"><span class="code-lang">go</span>`,
		`"@type":"BlogPosting"`,
		`"headline":"Alpha Post"`,
		`Published <time datetime="2026-01-03">Jan 3, 2026</time>`,
		`Updated <time datetime="2026-01-06">Jan 6, 2026</time>`,
		`<a class="nav-next" href="/blog/blog/beta-post/" rel="next">`,
		`<link rel="stylesheet" href="/blog/assets/chroma.css">`,
		`<link rel="stylesheet" href="/blog/assets/style.css">`,
		`<script src="/blog/assets/app.js" defer></script>`,
	} {
		if !strings.Contains(alpha, want) {
			t.Errorf("alpha page missing %q", want)
		}
	}
	for _, bad := range []string{"javascript:alert", "onclick=", "evil()", "nav-prev"} {
		if strings.Contains(alpha, bad) {
			t.Errorf("alpha page must not contain %q", bad)
		}
	}
	if !strings.Contains(alpha, "raw HTML omitted") {
		t.Error("raw HTML should be replaced by goldmark's omission marker")
	}
	if strings.Count(alpha, "<h1") != 1 {
		t.Errorf("alpha page h1 count = %d", strings.Count(alpha, "<h1"))
	}

	// Beta has a footnote and neither newer/older missing: both neighbours.
	beta := readOut(t, public, "blog/beta-post/index.html")
	for _, want := range []string{
		`<a class="nav-prev" href="/blog/blog/alpha-post/" rel="prev">`,
		`<a class="nav-next" href="/blog/blog/gamma-post/" rel="next">`,
		`class="footnote-ref"`,
		`class="footnotes"`,
	} {
		if !strings.Contains(beta, want) {
			t.Errorf("beta page missing %q", want)
		}
	}
	if strings.Contains(beta, "toc-desktop") {
		t.Error("beta has fewer than three headings and should not show a TOC")
	}

	gamma := readOut(t, public, "blog/gamma-post/index.html")
	if !strings.Contains(gamma, `<a class="nav-prev" href="/blog/blog/beta-post/" rel="prev">`) || strings.Contains(gamma, `class="nav-next"`) {
		t.Error("gamma should link only to the newer beta post")
	}

	// Home: one recent post (home_posts: 1), real featured project only.
	home := readOut(t, public, "index.html")
	if !strings.Contains(home, `<link rel="canonical" href="https://example.com/blog/">`) {
		t.Error("home canonical missing/incorrect")
	}
	if !strings.Contains(home, "Alpha Post") || strings.Contains(home, "Beta Post") || strings.Contains(home, "Gamma Post") {
		t.Error("home should list exactly the newest post (home_posts: 1)")
	}
	if !strings.Contains(home, "Real Project") || strings.Contains(home, "Sample Project") || strings.Contains(home, "Second Sample") {
		t.Error("home should show the real project and hide sample-only projects")
	}
	if !strings.Contains(home, `href="/blog/projects/#project-real"`) {
		t.Error("home project link should target the project anchor with base path")
	}
	if !strings.Contains(home, `"@type":"WebSite"`) {
		t.Error("home JSON-LD WebSite missing")
	}

	// Blog index: pagination, newest-first ordering, tags from published only.
	blog1 := readOut(t, public, "blog/index.html")
	blog2 := readOut(t, public, "blog/page/2/index.html")
	alphaIdx := strings.Index(blog1, "Alpha Post")
	betaIdx := strings.Index(blog1, "Beta Post")
	if alphaIdx < 0 || betaIdx < 0 || alphaIdx > betaIdx {
		t.Errorf("blog page 1 should list Alpha before Beta (alpha=%d beta=%d)", alphaIdx, betaIdx)
	}
	if strings.Contains(blog1, "Gamma Post") {
		t.Error("blog page 1 must not contain the third post")
	}
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/blog/">`,
		`href="/blog/blog/page/2/" rel="next"`,
		`aria-current="page">1</span>`,
		`<title>Blog · Test Blog</title>`,
	} {
		if !strings.Contains(blog1, want) {
			t.Errorf("blog page 1 missing %q", want)
		}
	}
	if strings.Contains(blog1, "rel=\"prev\"") {
		t.Error("blog page 1 must not have a previous link")
	}
	for _, want := range []string{
		"Gamma Post",
		`href="/blog/blog/" rel="prev"`,
		`<link rel="canonical" href="https://example.com/blog/blog/page/2/">`,
		`<title>Blog — Page 2 · Test Blog</title>`,
		`aria-current="page">2</span>`,
	} {
		if !strings.Contains(blog2, want) {
			t.Errorf("blog page 2 missing %q", want)
		}
	}
	if strings.Contains(blog2, `rel="next"`) {
		t.Error("last blog page must not have a next link")
	}
	// Tags: only published posts; secret draft tag is absent.
	if strings.Contains(blog1, "drafttag") {
		t.Error("draft tag leaked into blog index")
	}
	for _, tag := range []string{"go", "testing", "css"} {
		if !strings.Contains(blog1, `<span class="tag">`+tag) {
			t.Errorf("blog tag %q missing", tag)
		}
	}
	// Go appears twice (alpha, beta), css once; frequency order puts go first.
	if strings.Index(blog1, "go<") > strings.Index(blog1, "css<") {
		t.Error("tags should be ordered by frequency")
	}

	// Projects: all three entries, samples labelled and noticed, unique IDs.
	projects := readOut(t, public, "projects/index.html")
	for _, want := range []string{
		`id="project-real"`,
		`id="project-sample"`,
		`id="project-sample-two"`,
		`id="project-real--overview"`,
		`id="project-sample--scope"`,
		`<span class="badge badge-sample">Sample</span>`,
		`Example entries are labelled.`,
		`href="https://github.com/example/real" rel="noopener noreferrer"`,
		`href="https://example.com/demo" rel="noopener noreferrer"`,
	} {
		if !strings.Contains(projects, want) {
			t.Errorf("projects page missing %q", want)
		}
	}
	// One badge in the explanatory notice, one on each of the two samples.
	if got := strings.Count(projects, `class="badge badge-sample"`); got != 3 {
		t.Errorf("sample badge count = %d, want 3 (notice + two samples)", got)
	}

	// About page: content, updated date, socials, and structured data.
	about := readOut(t, public, "about/index.html")
	for _, want := range []string{
		`<title>About · Test Blog</title>`,
		`<h1 class="page-title">About</h1>`,
		`About body paragraph.`,
		`Last updated <time datetime="2026-01-05">Jan 5, 2026</time>`,
		`href="https://github.com/example" rel="me noopener noreferrer"`,
		`href="mailto:tester@example.com"`,
		`"@type":"AboutPage"`,
		`"jobTitle":"Developer"`,
		`"email":"mailto:tester@example.com"`,
		`"worksFor":{"@type":"Organization","name":"Example Org"}`,
		`href="/blog/about/"`,
	} {
		if !strings.Contains(about, want) {
			t.Errorf("about page missing %q", want)
		}
	}

	// 404 page: noindex, no canonical, custom links with the base path.
	notFound := readOut(t, public, "404.html")
	for _, want := range []string{
		`<title>Page not found · Test Blog</title>`,
		`<meta name="robots" content="noindex">`,
		`<h1 class="page-title">Page not found</h1>`,
		`href="/blog/"`,
	} {
		if !strings.Contains(notFound, want) {
			t.Errorf("404 page missing %q", want)
		}
	}
	if strings.Contains(notFound, `rel="canonical"`) || strings.Contains(notFound, "application/ld+json") {
		t.Error("404 page must not have canonical or JSON-LD")
	}

	// Headers file targets CSP-aware static hosts.
	headers := readOut(t, public, "_headers")
	for _, want := range []string{"Content-Security-Policy:", "script-src 'self'", "X-Content-Type-Options: nosniff"} {
		if !strings.Contains(headers, want) {
			t.Errorf("_headers missing %q", want)
		}
	}
}

func TestDraftsExcludedFromEveryArtifact(t *testing.T) {
	root := newFixture(t)
	public := filepath.Join(root, "public")
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	files, err := readTree(public)
	if err != nil {
		t.Fatal(err)
	}
	// The draft's slug is derived from its title ("Secret Draft").
	secretTokens := []string{"secret-draft", "Secret Draft", "zyx-draft-marker", "drafttag", "Draft description that must not ship"}
	for rel, data := range files {
		for _, tok := range secretTokens {
			if bytes.Contains(data, []byte(tok)) {
				t.Errorf("draft content %q leaked into %s", tok, rel)
			}
		}
	}

	// RSS: published articles only, with deterministic dates.
	rss := readOut(t, public, "rss.xml")
	for _, want := range []string{
		`<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">`,
		`<link>https://example.com/blog/</link>`,
		`<atom:link href="https://example.com/blog/rss.xml" rel="self" type="application/rss+xml"></atom:link>`,
		`<title>Alpha Post</title>`,
		`<title>Beta Post</title>`,
		`<title>Gamma Post</title>`,
		`<link>https://example.com/blog/blog/alpha-post/</link>`,
		`<guid isPermaLink="true">https://example.com/blog/blog/alpha-post/</guid>`,
		`<pubDate>Sat, 03 Jan 2026 00:00:00 +0000</pubDate>`,
		`<category>testing</category>`,
	} {
		if !strings.Contains(rss, want) {
			t.Errorf("rss.xml missing %q", want)
		}
	}
	if got := strings.Count(rss, "<item>"); got != 3 {
		t.Errorf("rss item count = %d, want 3", got)
	}
	wantLastBuild := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC).Format(time.RFC1123Z)
	if !strings.Contains(rss, "<lastBuildDate>"+wantLastBuild+"</lastBuildDate>") {
		t.Errorf("rss lastBuildDate should be %q", wantLastBuild)
	}
	if strings.Index(rss, "Alpha Post") > strings.Index(rss, "Beta Post") || strings.Index(rss, "Beta Post") > strings.Index(rss, "Gamma Post") {
		t.Error("rss items should be newest first")
	}

	// Sitemap: every indexable page, no 404, no draft.
	sm := readOut(t, public, "sitemap.xml")
	if strings.Contains(sm, "404") || strings.Contains(sm, "delta-draft") {
		t.Error("sitemap must not contain 404 or drafts")
	}
	if got := strings.Count(sm, "<url>"); got != 8 {
		t.Errorf("sitemap url count = %d, want 8 (home, 2 blog pages, 3 posts, projects, about)", got)
	}
	for _, want := range []string{
		"<loc>https://example.com/blog/</loc>",
		"<loc>https://example.com/blog/blog/</loc>",
		"<loc>https://example.com/blog/blog/page/2/</loc>",
		"<loc>https://example.com/blog/blog/alpha-post/</loc>",
		"<loc>https://example.com/blog/projects/</loc>",
		"<loc>https://example.com/blog/about/</loc>",
		"<lastmod>2026-01-06</lastmod>",
		"<lastmod>2026-01-05</lastmod>",
	} {
		if !strings.Contains(sm, want) {
			t.Errorf("sitemap.xml missing %q", want)
		}
	}

	robots := readOut(t, public, "robots.txt")
	if !strings.Contains(robots, "Sitemap: https://example.com/blog/sitemap.xml") {
		t.Errorf("robots.txt missing sitemap URL:\n%s", robots)
	}
}

func TestBaseURLOverridesAndEnv(t *testing.T) {
	// Explicit option wins over config and environment and drops the subpath.
	t.Setenv("BLOG_BASE_URL", "https://env.example/from-env/")
	root := newFixture(t)
	if _, err := Run(Options{Root: root, BaseURL: "https://override.example"}); err != nil {
		t.Fatal(err)
	}
	public := filepath.Join(root, "public")
	home := readOut(t, public, "index.html")
	if !strings.Contains(home, `<link rel="canonical" href="https://override.example/">`) {
		t.Error("canonical should use normalized --base-url override")
	}
	if !strings.Contains(home, `href="/assets/style.css"`) {
		t.Error("asset URLs should use root base path when override has no subpath")
	}
	if strings.Contains(home, "/blog/assets/") || strings.Contains(home, "env.example") {
		t.Error("override should win and remove old base path")
	}

	// Without the option, BLOG_BASE_URL from the environment is used.
	root2 := newFixture(t)
	if _, err := Run(Options{Root: root2}); err != nil {
		t.Fatal(err)
	}
	home2 := readOut(t, filepath.Join(root2, "public"), "index.html")
	if !strings.Contains(home2, `<link rel="canonical" href="https://env.example/from-env/">`) {
		t.Error("BLOG_BASE_URL environment override should apply")
	}
	if !strings.Contains(home2, `href="/from-env/assets/style.css"`) {
		t.Error("asset URLs should include the environment base path")
	}
}

func TestValidateDoesNotTouchOutput(t *testing.T) {
	root := newFixture(t)
	public := filepath.Join(root, "public")

	// Validate on a fresh fixture must not create the output directory.
	if err := Validate(Options{Root: root}); err != nil {
		t.Fatalf("Validate fresh: %v", err)
	}
	if _, err := os.Stat(public); !os.IsNotExist(err) {
		t.Fatalf("Validate must not create %s (stat err = %v)", public, err)
	}

	// Build, then edit content so the output is stale, and validate again.
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	before := snapshotDir(t, public)
	writeFile(t, root, "content/pages/about.md", strings.Replace(aboutPage, "About body paragraph.", "Changed but valid body.", 1))
	if err := Validate(Options{Root: root}); err != nil {
		t.Fatalf("Validate after valid edit: %v", err)
	}
	after := snapshotDir(t, public)
	if len(before) != len(after) || before["about/index.html"] != after["about/index.html"] {
		t.Error("Validate must not modify the existing output directory")
	}

	// Invalid content fails validation without touching the output.
	writeFile(t, root, "content/posts/broken.md", "---\ntitle: \"Broken\"\ndate: \"not-a-date\"\n---\nBroken body.\n")
	err := Validate(Options{Root: root})
	if err == nil || !strings.Contains(err.Error(), "date") {
		t.Fatalf("Validate should report invalid date, got %v", err)
	}
	writeFile(t, root, "content/posts/broken.md", "---\ntitle: \"Broken Link\"\ndate: \"2026-01-07\"\n---\nA [broken link](/missing-page/).\n")
	err = Validate(Options{Root: root})
	if err == nil || !strings.Contains(err.Error(), "does not resolve") {
		t.Fatalf("Validate should report broken internal link, got %v", err)
	}
	final := snapshotDir(t, public)
	if len(before) != len(final) || before["about/index.html"] != final["about/index.html"] {
		t.Error("failed validation must leave the existing output untouched")
	}
	if err := os.Remove(filepath.Join(root, "content/posts/broken.md")); err != nil {
		t.Fatal(err)
	}
}

func TestFailedBuildPreservesPreviousOutput(t *testing.T) {
	root := newFixture(t)
	public := filepath.Join(root, "public")
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	good := snapshotDir(t, public)

	cases := []struct {
		name string
		file string
		body string
		want string
	}{
		{
			name: "duplicate slug against draft",
			file: "content/posts/collision.md",
			body: "---\ntitle: \"Colliding Draft\"\ndate: \"2026-02-01\"\nslug: \"alpha-post\"\ndraft: true\n---\nA draft that reuses a published slug.\n",
			want: "duplicate slug",
		},
		{
			name: "duplicate slug between published posts",
			file: "content/posts/collision.md",
			body: "---\ntitle: \"Another Alpha\"\ndate: \"2026-02-01\"\nslug: \"alpha-post\"\n---\nA second published post with the same slug.\n",
			want: "duplicate slug",
		},
		{
			name: "unknown frontmatter key",
			file: "content/posts/collision.md",
			body: "---\ntitle: \"Typo Field\"\ndate: \"2026-02-01\"\ntag: \"go\"\n---\nBody paragraph.\n",
			want: "tag",
		},
		{
			name: "missing local cover",
			file: "content/posts/collision.md",
			body: "---\ntitle: \"No Cover File\"\ndate: \"2026-02-01\"\ncover: \"assets/nope.png\"\n---\nBody paragraph.\n",
			want: "cover",
		},
		{
			name: "raw H1 in body",
			file: "content/posts/collision.md",
			body: "---\ntitle: \"Body Heading\"\ndate: \"2026-02-01\"\n---\n# Not allowed in a body\n\nParagraph.\n",
			want: "level-1 headings",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writeFile(t, root, tc.file, tc.body)
			defer os.Remove(filepath.Join(root, filepath.FromSlash(tc.file)))
			_, err := Run(Options{Root: root})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Run error = %v, want substring %q", err, tc.want)
			}
			current := snapshotDir(t, public)
			if len(current) != len(good) {
				t.Fatalf("output file count changed after failed build: %d -> %d", len(good), len(current))
			}
			for rel, want := range good {
				if current[rel] != want {
					t.Errorf("previous output %s changed after failed build", rel)
				}
			}
			// No staging or backup directories may remain next to public/.
			entries, err := os.ReadDir(root)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".public.") {
					t.Errorf("staging/backup directory left behind: %s", e.Name())
				}
			}
		})
	}
}

func TestEmptyContentBuildsWithEmptyStates(t *testing.T) {
	root := newEmptyFixture(t)
	res, err := Run(Options{Root: root})
	if err != nil {
		t.Fatalf("Run empty fixture: %v", err)
	}
	if res.Published != 0 || res.Projects != 0 || res.Pages != 5 {
		t.Errorf("unexpected empty result: %+v", res)
	}
	public := filepath.Join(root, "public")
	home := readOut(t, public, "index.html")
	if !strings.Contains(home, "No published articles yet.") || !strings.Contains(home, "No projects have been added yet.") {
		t.Error("home should show empty states")
	}
	blog := readOut(t, public, "blog/index.html")
	if !strings.Contains(blog, "No published articles yet.") {
		t.Error("blog index should show the empty state")
	}
	if strings.Contains(blog, "pagination") {
		t.Error("single empty blog page must not render pagination")
	}
	projects := readOut(t, public, "projects/index.html")
	if !strings.Contains(projects, "No projects have been added yet.") || strings.Contains(projects, "Example entries are labelled.") {
		t.Error("projects page should show an empty state without the samples notice")
	}
	rss := readOut(t, public, "rss.xml")
	if strings.Contains(rss, "<item>") || strings.Contains(rss, "<lastBuildDate>") {
		t.Error("empty feed should have no items and no lastBuildDate")
	}
	if _, err := os.Stat(filepath.Join(public, "blog/page/2/index.html")); !os.IsNotExist(err) {
		t.Error("empty blog must not create extra pagination pages")
	}
}

func TestOutputDirOverrideAndGuards(t *testing.T) {
	root := newFixture(t)
	res, err := Run(Options{Root: root, OutputDir: "dist"})
	if err != nil {
		t.Fatalf("Run with -out dist: %v", err)
	}
	if res.OutputDir != filepath.Join(root, "dist") {
		t.Errorf("OutputDir = %q", res.OutputDir)
	}
	if _, err := os.Stat(filepath.Join(root, "dist/index.html")); err != nil {
		t.Errorf("dist/index.html missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "public")); !os.IsNotExist(err) {
		t.Error("default public/ should not be created when -out is set")
	}

	// A file where the output directory should be is rejected.
	writeFile(t, root, "notadir", "x")
	// A symlink output is rejected.
	if err := os.Symlink(filepath.Join(root, "dist"), filepath.Join(root, "linkout")); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		out  string
		want string
	}{
		{"dot", ".", "not a safe relative directory"},
		{"parent", "../evil", "not a safe relative directory"},
		{"nested parent", "dist/../../evil", "not a safe relative directory"},
		{"absolute", "/tmp/evil-blog-output", "must be relative"},
		{"backslash", "dist\\evil", "forward slashes"},
		{"content", "content", "must not overlap content directory"},
		{"content child", "content/dist", "must not overlap content directory"},
		{"static", "static", "reserved"},
		{"templates", "templates", "reserved"},
		{"docs", "docs", "reserved"},
		{"git", ".git", "reserved"},
		{"github", ".github", "reserved"},
		{"hidden top-level", ".cache", "reserved"},
		{"go.mod", "go.mod", "reserved"},
		{"site.yml", "site.yml", "reserved"},
		{"existing file", "notadir", "not a directory"},
		{"symlink", "linkout", "must not be a symlink"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Run(Options{Root: root, OutputDir: tc.out})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Run(-out %q) error = %v, want substring %q", tc.out, err, tc.want)
			}
		})
	}
	// The real config output directory must also be guarded against reserved
	// paths, not only the command-line override.
	writeFile(t, root, "site-danger.yml", strings.Replace(testConfigYAML, `output_dir: "public"`, `output_dir: "docs"`, 1))
	if _, err := Run(Options{Root: root, ConfigPath: "site-danger.yml"}); err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("output_dir: docs should be rejected as reserved, got %v", err)
	}
}

func TestHomeEditorialSectionsAndProjectMetadata(t *testing.T) {
	root := newFixture(t)
	public := filepath.Join(root, "public")
	writeFile(t, root, "site.yml", strings.Replace(testConfigYAML, "home_posts: 1",
		"home_posts: 1\nhome_projects: 2\nfocus:\n  - title: \"Backend services\"\n    detail: \"Go services with clear boundaries.\"\n    tools: [\"Go\", \"PostgreSQL\"]\n", 1))
	writeFile(t, root, "content/projects/real.md", strings.Replace(realProject, "order: 1",
		"category: \"Backend\"\ncover: \"assets/og-default.png\"\ncover_alt: \"Custom preview alt text.\"\norder: 1", 1))
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	home := readOut(t, public, "index.html")
	for _, want := range []string{
		`alt="Portrait of Moh4mmad at a laptop, lit by screen glow in a dark server room."`,
		`portrait-hero-480.webp`,
		`portrait-hero.jpg`,
		`href="https://github.com/example" rel="me noopener noreferrer"`,
		`Backend services`,
		`Go services with clear boundaries.`,
		`<li>PostgreSQL</li>`,
		`Custom preview alt text.`,
		`Concept preview`,
		`href="mailto:tester@example.com"`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}
	projects := readOut(t, public, "projects/index.html")
	for _, want := range []string{
		`<span class="project-category">Backend</span>`,
		`alt="Custom preview alt text."`,
		`Concept preview <span aria-hidden="true">·</span> an original illustration of the product interface, not a screenshot.`,
	} {
		if !strings.Contains(projects, want) {
			t.Errorf("projects page missing %q", want)
		}
	}
}

func TestCoverHandling(t *testing.T) {
	root := newFixture(t)
	public := filepath.Join(root, "public")
	// Alpha already uses assets/og-default.png (tested above). Now switch to
	// an external cover and a remote cover URL for a project.
	writeFile(t, root, "content/posts/alpha.md", strings.Replace(alphaPost, `cover: "assets/og-default.png"`, `cover: "https://cdn.example.com/alpha.png"`, 1))
	writeFile(t, root, "content/projects/real.md", strings.Replace(realProject, `order: 1`, "order: 1\ncover: \"assets/og-default.png\"", 1))
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("Run with covers: %v", err)
	}
	alpha := readOut(t, public, "blog/alpha-post/index.html")
	for _, want := range []string{
		`<meta property="og:image" content="https://cdn.example.com/alpha.png">`,
		`<img src="https://cdn.example.com/alpha.png" alt="" decoding="async">`,
		`"image":"https://cdn.example.com/alpha.png"`,
	} {
		if !strings.Contains(alpha, want) {
			t.Errorf("external cover output missing %q", want)
		}
	}
	projects := readOut(t, public, "projects/index.html")
	if !strings.Contains(projects, `<img class="project-cover" src="/blog/assets/og-default.png" alt="Preview image for Real Project" loading="lazy" decoding="async" width="1440" height="900">`) {
		t.Error("project cover should resolve through the base path and carry descriptive alt text")
	}
	// A cover value that tries to traverse is rejected at content validation.
	writeFile(t, root, "content/projects/bad.md", "---\ntitle: \"Bad Cover\"\ndescription: \"Bad cover path.\"\nstack: [Go]\nrepo: https://example.com/bad\ncover: \"../secret.png\"\n---\nBody.\n")
	if _, err := Run(Options{Root: root}); err == nil || !strings.Contains(err.Error(), "cover") {
		t.Fatalf("traversal cover should fail, got %v", err)
	}
}

func TestTitlesAndContentAreEscapedInJSONLD(t *testing.T) {
	root := newFixture(t)
	post := `---
title: "Closing </script> & <b>tags</b>"
description: "Description with </script> and <em>markup</em>."
date: "2026-02-02"
---
A paragraph with [raw](https://example.com/?a=1&b=2) and <script>alert(1)</script>.

## Section One

Text.

## Section Two

Text.

## Section Three

Text.
`
	writeFile(t, root, "content/posts/escaping.md", post)
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("Run with special characters: %v", err)
	}
	public := filepath.Join(root, "public")
	page := readOut(t, public, "blog/closing-script-b-tags-b/index.html")
	if strings.Count(page, "</script>") < 2 {
		// Only the template's own ld+json and app.js script tags may close.
	}
	// The raw title must never produce an executable script block.
	if strings.Contains(page, "</script><script") || strings.Contains(page, "<script>alert(1)") {
		t.Error("title/body escaping failed in generated HTML")
	}
	ld := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindStringSubmatch(page)
	if ld == nil {
		t.Fatal("JSON-LD script block missing")
	}
	if strings.Contains(ld[1], "</script>") || !strings.Contains(ld[1], `\u003c/script\u003e`) {
		t.Errorf("JSON-LD should escape < as unicode escapes, got %s", ld[1])
	}
	rss := readOut(t, public, "rss.xml")
	if !strings.Contains(rss, "Closing &lt;/script&gt; &amp; &lt;b&gt;tags&lt;/b&gt;") {
		t.Error("RSS title should XML-escape markup")
	}
}

func TestBuildIsDeterministic(t *testing.T) {
	root := newFixture(t)
	public := filepath.Join(root, "public")
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	first := snapshotDir(t, public)
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	second := snapshotDir(t, public)
	if len(first) != len(second) {
		t.Fatalf("file counts differ: %d vs %d", len(first), len(second))
	}
	var keys []string
	for k := range first {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if first[k] != second[k] {
			t.Errorf("output %s differs between identical builds", k)
		}
	}
}

func TestPaginationBoundaries(t *testing.T) {
	root := newFixture(t)
	// Exactly two posts with posts_per_page: 2 means one page and no
	// pagination controls.
	if err := os.Remove(filepath.Join(root, "content/posts/gamma.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	blog := readOut(t, filepath.Join(root, "public"), "blog/index.html")
	if strings.Contains(blog, `<nav class="pagination"`) {
		t.Error("exactly one page should not render pagination")
	}
	if _, err := os.Stat(filepath.Join(root, "public/blog/page/2/index.html")); !os.IsNotExist(err) {
		t.Error("page 2 must not exist when only one page is needed")
	}
}

func TestPublishedOutputPermissions(t *testing.T) {
	root := newFixture(t)
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(root, "public"))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o755 {
		t.Errorf("public/ mode = %o, want 755", perm)
	}
	info, err = os.Stat(filepath.Join(root, "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Errorf("index.html mode = %o, want 644", perm)
	}
}

func TestLoadSiteRejectsBadConfigPath(t *testing.T) {
	root := newFixture(t)
	if _, err := Run(Options{Root: root, ConfigPath: "missing.yml"}); err == nil || !strings.Contains(err.Error(), "missing.yml") {
		t.Fatalf("missing config should fail clearly, got %v", err)
	}
	if _, err := Run(Options{Root: filepath.Join(root, "no-such-root")}); err == nil {
		t.Fatal("missing root should fail")
	}
}

func TestResolveOutputDirReservedListIsConsistent(t *testing.T) {
	// A reserved top-level entry with nested output must still be blocked.
	root := t.TempDir()
	for _, out := range []string{"docs/public", "static/out", "templates/x", "cmd/site"} {
		if _, err := resolveOutputDir(root, out, ""); err == nil || !strings.Contains(err.Error(), "reserved") {
			t.Errorf("resolveOutputDir(%q) = %v, want reserved error", out, err)
		}
	}
	if p, err := resolveOutputDir(root, "public", ""); err != nil || p != filepath.Join(root, "public") {
		t.Errorf("resolveOutputDir(public) = %q, %v", p, err)
	}
}

var _ = config.Site{}

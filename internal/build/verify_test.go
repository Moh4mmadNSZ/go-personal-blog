package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// builtFixture builds the standard fixture and returns its root, the public
// directory, and the loaded site data used by VerifyOutput.
func builtFixture(t *testing.T) (root, public string, s *siteData) {
	t.Helper()
	root = newFixture(t)
	if _, err := Run(Options{Root: root}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	s, err := loadSite(Options{Root: root})
	if err != nil {
		t.Fatalf("loadSite: %v", err)
	}
	return root, filepath.Join(root, "public"), s
}

func editOutput(t *testing.T, public, rel, old, new string) {
	t.Helper()
	p := filepath.Join(public, filepath.FromSlash(rel))
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s does not contain %q to edit", rel, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func writeOutput(t *testing.T, public, rel, body string) {
	t.Helper()
	p := filepath.Join(public, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyOutputAcceptsCleanBuild(t *testing.T) {
	_, public, s := builtFixture(t)
	if err := VerifyOutput(public, s.cfg, s.draftSlugs); err != nil {
		t.Fatalf("VerifyOutput on a clean build: %v", err)
	}
	if err := VerifyOutput(public, nil, nil); err == nil {
		t.Error("nil config must be rejected")
	}
	if err := VerifyOutput(filepath.Join(public, "does-not-exist"), s.cfg, nil); err == nil {
		t.Error("missing output directory must be rejected")
	}
}

func TestVerifyOutputCatchesDefects(t *testing.T) {
	const alpha = "blog/alpha-post/index.html"

	cases := []struct {
		name   string
		mutate func(t *testing.T, public string, s *siteData)
		want   string
	}{
		{
			name: "missing required file",
			mutate: func(t *testing.T, public string, s *siteData) {
				if err := os.Remove(filepath.Join(public, "about", "index.html")); err != nil {
					t.Fatal(err)
				}
			},
			want: "missing required file about/index.html",
		},
		{
			name: "empty title",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha, "<title>Alpha Post · Test Blog</title>", "<title>  </title>")
			},
			want: "missing or empty <title>",
		},
		{
			name: "duplicate title",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha, "<title>Alpha Post · Test Blog</title>", "<title>Blog · Test Blog</title>")
			},
			want: "duplicate title",
		},
		{
			name: "duplicate meta description",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<meta name="description" content="First published test post.">`,
					`<meta name="description" content="Second published test post.">`)
			},
			want: "duplicate meta description",
		},
		{
			name: "missing meta description",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<meta name="description" content="First published test post.">`, "")
			},
			want: "meta description",
		},
		{
			name: "wrong canonical",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<link rel="canonical" href="https://example.com/blog/blog/alpha-post/">`,
					`<link rel="canonical" href="https://evil.example/alpha-post/">`)
			},
			want: `canonical URL "https://evil.example/alpha-post/"`,
		},
		{
			name: "missing canonical",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<link rel="canonical" href="https://example.com/blog/blog/alpha-post/">`, "")
			},
			want: "missing canonical URL",
		},
		{
			name: "article claims another page's canonical",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<link rel="canonical" href="https://example.com/blog/blog/alpha-post/">`,
					`<link rel="canonical" href="https://example.com/blog/blog/beta-post/">`)
			},
			want: `canonical URL "https://example.com/blog/blog/beta-post/", expected "https://example.com/blog/blog/alpha-post/"`,
		},
		{
			name: "noindex on indexable page",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<link rel="canonical"`,
					`<meta name="robots" content="noindex"><link rel="canonical"`)
			},
			want: "must not be marked noindex",
		},
		{
			name: "404 missing noindex",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "404.html", `<meta name="robots" content="noindex">`, "")
			},
			want: "404 page must include noindex",
		},
		{
			name: "404 declares canonical",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "404.html", `<meta charset="utf-8">`,
					`<meta charset="utf-8"><link rel="canonical" href="https://example.com/blog/404.html">`)
			},
			want: "404 page must not declare a canonical URL",
		},
		{
			name: "two h1 elements",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html",
					`<article class="prose">`, `<article class="prose"><h1>Second heading</h1>`)
			},
			want: "expected exactly one <h1>",
		},
		{
			name: "broken internal link",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<a href="/blog/blog/beta-post/">beta</a>`,
					`<a href="/blog/blog/nope/">beta</a>`)
			},
			want: "does not resolve to a generated file",
		},
		{
			name: "broken fragment",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<li class="toc-h2"><a href="#first-section">`, `<li class="toc-h2"><a href="#missing-section">`)
			},
			want: "targets missing fragment #missing-section",
		},
		{
			name: "fragment on a project anchor",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "index.html", `/blog/projects/#project-real`, `/blog/projects/#project-nope`)
			},
			want: "targets missing fragment #project-nope",
		},
		{
			name: "internal link outside base path",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `href="/blog/blog/"`, `href="/blog-other/"`)
			},
			want: "outside the configured base path",
		},
		{
			name: "duplicate id",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha, `data-article>`, `data-article><div id="first-section"></div>`)
			},
			want: `duplicate id "first-section"`,
		},
		{
			name: "inline event handler",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><span onclick="alert(1)">x</span>`)
			},
			want: "inline event handler",
		},
		{
			name: "inline style attribute",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><span style="color:red">x</span>`)
			},
			want: "inline style attribute",
		},
		{
			name: "image without alt",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><img src="/blog/assets/og-default.png">`)
			},
			want: "missing an alt attribute",
		},
		{
			name: "external link without noopener",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><a href="https://external.example/">x</a>`)
			},
			want: "without rel=\"noopener\"",
		},
		{
			name: "target blank",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><a href="https://external.example/" rel="noopener" target="_blank">x</a>`)
			},
			want: `uses target="_blank"`,
		},
		{
			name: "third-party script",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `</head>`,
					`<script src="https://cdn.example/analytics.js"></script></head>`)
			},
			want: "third-party script",
		},
		{
			name: "javascript scheme",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><a href="javascript:alert(1)">x</a>`)
			},
			want: `disallowed URL scheme "javascript"`,
		},
		{
			name: "iframe element",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<article class="prose">`,
					`<article class="prose"><iframe src="https://example.com"></iframe>`)
			},
			want: "<iframe> elements are not allowed",
		},
		{
			name: "two title elements",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `</head>`, `<title>Second</title></head>`)
			},
			want: "expected exactly one <title>",
		},
		{
			name: "unexpected page not covered by sitemap rules",
			mutate: func(t *testing.T, public string, s *siteData) {
				data, err := os.ReadFile(filepath.Join(public, "about", "index.html"))
				if err != nil {
					t.Fatal(err)
				}
				writeOutput(t, public, "scratch/index.html", string(data))
			},
			want: "unexpected HTML page not covered by sitemap rules",
		},
		{
			name: "draft url leaked into rss",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "rss.xml", "</channel>",
					"<!-- https://example.com/blog/blog/secret-draft/ --></channel>")
			},
			want: `draft URL "blog/secret-draft/" leaked into rss.xml`,
		},
		{
			name: "draft page rendered",
			mutate: func(t *testing.T, public string, s *siteData) {
				data, err := os.ReadFile(filepath.Join(public, "about", "index.html"))
				if err != nil {
					t.Fatal(err)
				}
				writeOutput(t, public, "blog/secret-draft/index.html", string(data))
			},
			want: `draft "secret-draft" was rendered as a page`,
		},
		{
			name: "sitemap missing a page",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "sitemap.xml", "<url>", "<!--x--><url>")
				p := filepath.Join(public, "sitemap.xml")
				data, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				re := regexp.MustCompile(`(?s)<url>\s*<loc>https://example\.com/blog/projects/</loc>\s*</url>`)
				if !re.Match(data) {
					t.Fatal("projects entry not found in sitemap")
				}
				if err := os.WriteFile(p, re.ReplaceAll(data, nil), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: "indexable page projects/index.html is missing from the sitemap",
		},
		{
			name: "sitemap lists the 404 page",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "sitemap.xml", "</urlset>",
					`<url><loc>https://example.com/blog/404.html</loc></url></urlset>`)
			},
			want: "the 404 page must not be listed",
		},
		{
			name: "sitemap is malformed",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "sitemap.xml", "</urlset>", "</urlset")
			},
			want: "sitemap.xml: invalid XML",
		},
		{
			name: "sitemap loc is outside the site",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "sitemap.xml",
					"<loc>https://example.com/blog/projects/</loc>",
					"<loc>https://other.example/projects/</loc>")
			},
			want: "is outside the configured base URL",
		},
		{
			name: "rss missing an item",
			mutate: func(t *testing.T, public string, s *siteData) {
				p := filepath.Join(public, "rss.xml")
				data, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				re := regexp.MustCompile(`(?s)<item>\s*<title>Alpha Post</title>.*?</item>`)
				if !re.Match(data) {
					t.Fatal("alpha item not found in rss")
				}
				if err := os.WriteFile(p, re.ReplaceAll(data, nil), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: "published article blog/alpha-post/index.html is missing from the feed",
		},
		{
			name: "rss item links a draft",
			mutate: func(t *testing.T, public string, s *siteData) {
				item := `<item><title>Draft</title><link>https://example.com/blog/blog/secret-draft/</link>` +
					`<guid isPermaLink="true">https://example.com/blog/blog/secret-draft/</guid>` +
					`<pubDate>Sun, 04 Jan 2026 00:00:00 +0000</pubDate><description>x</description></item>`
				editOutput(t, public, "rss.xml", "</channel>", item+"</channel>")
			},
			want: "is not a published article page",
		},
		{
			name: "rss wrong version",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "rss.xml", `version="2.0"`, `version="0.91"`)
			},
			want: "version must be 2.0",
		},
		{
			name: "rss malformed xml",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "rss.xml", "</channel>", "</channel")
			},
			want: "rss.xml: invalid XML",
		},
		{
			name: "robots.txt missing sitemap",
			mutate: func(t *testing.T, public string, s *siteData) {
				writeOutput(t, public, "robots.txt", "User-agent: *\nAllow: /\n")
			},
			want: "robots.txt: missing",
		},
		{
			name: "headers missing CSP",
			mutate: func(t *testing.T, public string, s *siteData) {
				writeOutput(t, public, "_headers", "/*\n  X-Content-Type-Options: nosniff\n")
			},
			want: "_headers: missing a same-origin Content-Security-Policy",
		},
		{
			name: "wrong JSON-LD type",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha, `"@type":"BlogPosting"`, `"@type":"Article"`)
			},
			want: `JSON-LD: @type "Article", expected "BlogPosting"`,
		},
		{
			name: "malformed JSON-LD",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha, `<script type="application/ld+json">{"@context"`,
					`<script type="application/ld+json">{oops "@context"`)
			},
			want: "JSON-LD: invalid JSON",
		},
		{
			name: "JSON-LD wrong context",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "blog/index.html", `"@context"`, `"wrong-context"`)
			},
			want: "JSON-LD: @context must be https://schema.org",
		},
		{
			name: "og title mismatch",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha, `<meta property="og:title" content="Alpha Post · Test Blog">`,
					`<meta property="og:title" content="Something else">`)
			},
			want: "og:title",
		},
		{
			name: "relative og image",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, alpha,
					`<meta property="og:image" content="https://example.com/blog/assets/og-default.png">`,
					`<meta property="og:image" content="/blog/assets/og-default.png">`)
			},
			want: "og:image",
		},
		{
			name: "missing lang attribute",
			mutate: func(t *testing.T, public string, s *siteData) {
				editOutput(t, public, "about/index.html", `<html lang="en">`, `<html>`)
			},
			want: "<html> is missing a lang attribute",
		},
		{
			name: "symlink in output",
			mutate: func(t *testing.T, public string, s *siteData) {
				if err := os.Symlink(filepath.Join(public, "index.html"), filepath.Join(public, "alias.html")); err != nil {
					t.Fatal(err)
				}
			},
			want: "unexpected non-regular file",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Each subtest gets a pristine build so mutations cannot interact.
			_, public, s := builtFixture(t)
			tc.mutate(t, public, s)
			err := VerifyOutput(public, s.cfg, s.draftSlugs)
			if err == nil {
				t.Fatalf("VerifyOutput accepted the defect; want error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("VerifyOutput error = %v\nwant substring %q", err, tc.want)
			}
		})
	}
}

func TestVerifyOutputCollectsMultipleIssues(t *testing.T) {
	_, public, s := builtFixture(t)
	editOutput(t, public, "about/index.html", `<html lang="en">`, `<html>`)
	editOutput(t, public, "about/index.html", `<article class="prose">`,
		`<article class="prose"><span onclick="x()">y</span>`)
	err := VerifyOutput(public, s.cfg, s.draftSlugs)
	if err == nil {
		t.Fatal("expected verification failure")
	}
	for _, want := range []string{"missing a lang attribute", "inline event handler"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should include %q, got: %v", want, err)
		}
	}
}

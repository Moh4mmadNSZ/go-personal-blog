package render

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderMarkdownFeatures(t *testing.T) {
	src := `# Title

## Hello World & More

Some *emphasis*, **strong**, ~~deleted~~, ` + "`inline code`" + `, and a [link](/blog/other/).

> A quoted paragraph.

- first item
- second item

1. one
2. two

- [x] done task
- [ ] open task

| Column A | Column B |
| --- | --- |
| 1 | 2 |

### Second Heading

#### Fourth Level

##### Fifth Level

` + "```go" + `
package main

func main() {
	fmt.Println("<hi>")
}
` + "```" + `

    indented code

Footnote reference[^1].

[^1]: Footnote body.

Autolink https://example.com/path and email user@example.com.
`
	r, err := Render(src, Options{BasePath: "/"})
	if err != nil {
		t.Fatal(err)
	}
	html := r.HTML
	for _, want := range []string{
		`<h1 id="title">Title<a class="heading-anchor" href="#title"`,
		`<h2 id="hello-world--more">Hello World &amp; More<a class="heading-anchor" href="#hello-world--more"`,
		`<em>emphasis</em>`,
		`<strong>strong</strong>`,
		`<del>deleted</del>`,
		`<code>inline code</code>`,
		`<a href="/blog/other/">link</a>`,
		`<blockquote>`,
		`<ul>`,
		`<ol>`,
		`type="checkbox"`,
		`<div class="table-wrap" tabindex="0">`,
		`<table>`,
		`<th>Column A</th>`,
		`<h3 id="second-heading">`,
		`<h4 id="fourth-level">`,
		`<h5 id="fifth-level">`,
		`<div class="code-wrap"><div class="code-head"><span class="code-lang">go</span>`,
		`class="chroma code-block language-go"`,
		`<span class="kn">package</span>`,
		`&#34;&lt;hi&gt;&#34;`,
		`<span class="code-lang">text</span>`,
		`<a href="https://example.com/path" rel="noopener noreferrer">https://example.com/path</a>`,
		`<a href="mailto:user@example.com">user@example.com</a>`,
		`footnote`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q\n---\n%s", want, html)
		}
	}
	if strings.Contains(html, "<code><code>") {
		t.Error("code block must not contain nested <code> elements")
	}
	if strings.Contains(html, "<pre class=\"chroma\">") {
		t.Error("chroma outer pre wrapper should not be emitted")
	}
	if !strings.Contains(html, "<table>\n<thead>") {
		t.Errorf("table content missing:\n%s", html)
	}
	if strings.Count(html, "<div class=\"table-wrap\" tabindex=\"0\">") != 1 {
		t.Errorf("expected one table wrapper, got %d", strings.Count(html, "<div class=\"table-wrap\" tabindex=\"0\">"))
	}
	if got := strings.Count(html, "<h1 "); got != 1 {
		t.Errorf("h1 count = %d", got)
	}

	// TOC includes h2-h4 only, in order, with matching ids.
	wantTOC := []TOCEntry{
		{ID: "hello-world--more", Text: "Hello World & More", Level: 2},
		{ID: "second-heading", Text: "Second Heading", Level: 3},
		{ID: "fourth-level", Text: "Fourth Level", Level: 4},
	}
	if len(r.TOC) != len(wantTOC) {
		t.Fatalf("TOC = %#v, want %#v", r.TOC, wantTOC)
	}
	for i, w := range wantTOC {
		if r.TOC[i] != w {
			t.Errorf("TOC[%d] = %#v, want %#v", i, r.TOC[i], w)
		}
		if !strings.Contains(html, `id="`+w.ID+`"`) {
			t.Errorf("TOC id %q missing in HTML", w.ID)
		}
		if !strings.Contains(html, `href="#`+w.ID+`"`) {
			t.Errorf("heading anchor for %q missing in HTML", w.ID)
		}
	}
}

func TestRenderRawHTMLIsOmitted(t *testing.T) {
	src := "# Head\n\n<script>alert('xss')</script>\n\n<img src=x onerror=\"alert(1)\">\n\n<div onclick=\"evil()\">block</div>\n\nInline <b>raw</b> markup.\n"
	r, err := Document(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<script", "onerror=", "onclick=", "<img src=x", "<b>raw</b>"} {
		if strings.Contains(strings.ToLower(r.HTML), strings.ToLower(bad)) {
			t.Errorf("raw HTML leaked (%q):\n%s", bad, r.HTML)
		}
	}
	if !strings.Contains(r.HTML, "raw HTML omitted") {
		t.Errorf("expected raw HTML placeholder, got:\n%s", r.HTML)
	}
}

func TestRenderDangerousLinksAndImagesAreNeutralized(t *testing.T) {
	src := strings.Join([]string{
		"[js](javascript:alert(1))",
		"[JS upper](JaVaScRiPt:alert(1))",
		"[vb](vbscript:msgbox(1))",
		"[data](data:text/html;base64,PHNjcmlwdD4=)",
		"[file](file:///etc/passwd)",
		"[encoded](java%09script:alert(1))",
		"![evil image](javascript:alert(1))",
		"![data image](data:image/svg+xml;base64,PHN2Zz4=)",
		"[ok http](http://example.com/a?b=1&c=2)",
		"[ok https](https://example.com/)",
		"[ok mail](mailto:someone@example.com)",
		"[ok tel](tel:+123456)",
		"[ok relative](docs/page.html)",
		"[ok hash](#section)",
	}, "\n\n") + "\n"
	r, err := Document(src)
	if err != nil {
		t.Fatal(err)
	}
	html := r.HTML
	for _, bad := range []string{
		`href="javascript:`,
		`href="JaVaScRiPt:`,
		`href="vbscript:`,
		`href="data:`,
		`href="file:`,
		`href="java%09script:`,
		`src="javascript:`,
		`src="data:`,
		`<img`,
	} {
		lowerHTML := strings.ToLower(html)
		if strings.Contains(lowerHTML, strings.ToLower(bad)) {
			t.Errorf("dangerous destination leaked (%q):\n%s", bad, html)
		}
	}
	// Link text remains readable even when an unsafe anchor is dropped.
	// Unsafe images are dropped entirely because alt text is not visible prose.
	for _, text := range []string{"js", "JS upper", "vb", "data", "file", "encoded"} {
		if !strings.Contains(html, "<p>"+text+"</p>") {
			t.Errorf("blocked link text %q should remain as plain text:\n%s", text, html)
		}
	}
	// Safe destinations still render correctly.
	for _, want := range []string{
		`href="http://example.com/a?b=1&amp;c=2" rel="noopener noreferrer"`,
		`<a href="https://example.com/" rel="noopener noreferrer">ok https</a>`,
		`<a href="mailto:someone@example.com">ok mail</a>`,
		`<a href="tel:+123456">ok tel</a>`,
		`<a href="docs/page.html">ok relative</a>`,
		`<a href="#section">ok hash</a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("safe link missing %q\n---\n%s", want, html)
		}
	}
}

func TestRenderLinkAndImageAttributes(t *testing.T) {
	src := `[titled](https://example.com 'A "quoted" title') and ![a "cat" & dog](/assets/cat.png "Cat photo").`
	r, err := Render(src, Options{BasePath: "/repo/"})
	if err != nil {
		t.Fatal(err)
	}
	html := r.HTML
	for _, want := range []string{
		`<a href="https://example.com" title="A &quot;quoted&quot; title" rel="noopener noreferrer">titled</a>`,
		`<img src="/repo/assets/cat.png" alt="a &quot;cat&quot; &amp; dog" title="Cat photo" loading="lazy" decoding="async" />`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q\n---\n%s", want, html)
		}
	}
}

func TestRootRelativeRewriteForSubpathHosting(t *testing.T) {
	src := `[internal](/blog/post/) ![img](/assets/pic.png) [ext](https://example.com/x) [proto](//cdn.example.com/x) [anchor](#top) [relative](other/) [root](/)
`
	r, err := Render(src, Options{BasePath: "/go-personal-blog/"})
	if err != nil {
		t.Fatal(err)
	}
	html := r.HTML
	for _, want := range []string{
		`<a href="/go-personal-blog/blog/post/">internal</a>`,
		`<img src="/go-personal-blog/assets/pic.png"`,
		`<a href="https://example.com/x" rel="noopener noreferrer">ext</a>`,
		`<a href="//cdn.example.com/x" rel="noopener noreferrer">proto</a>`,
		`<a href="#top">anchor</a>`,
		`<a href="other/">relative</a>`,
		`<a href="/go-personal-blog/">root</a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q\n---\n%s", want, html)
		}
	}

	root, err := Render(src, Options{BasePath: "/"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(root.HTML, `href="/blog/post/"`) || !strings.Contains(root.HTML, `src="/assets/pic.png"`) {
		t.Errorf("root base path should not add a prefix:\n%s", root.HTML)
	}
}

func TestHeadingAnchorsTOCAndUniqueIDs(t *testing.T) {
	src := `# Main title

## Same heading

## Same heading

## Heading with **bold** and ` + "`code`" + `

### Level three with <unsafe>

#### Level four

## A heading with /slashes & symbols?

` + "```" + `
## Not a heading inside code
` + "```" + `
`
	r, err := Document(src)
	if err != nil {
		t.Fatal(err)
	}
	html := r.HTML
	if len(r.TOC) != 6 {
		t.Fatalf("TOC has %d entries, want 6: %#v", len(r.TOC), r.TOC)
	}
	seen := map[string]bool{}
	for _, e := range r.TOC {
		if e.Text == "" {
			t.Errorf("empty TOC text for %q", e.ID)
		}
		if seen[e.ID] {
			t.Errorf("duplicate TOC id %q", e.ID)
		}
		seen[e.ID] = true
		if !strings.Contains(html, `id="`+e.ID+`"`) {
			t.Errorf("heading id %q not found in HTML", e.ID)
		}
		if !strings.Contains(html, `href="#`+e.ID+`"`) {
			t.Errorf("anchor href for %q not found in HTML", e.ID)
		}
	}
	if r.TOC[0].ID == r.TOC[1].ID {
		t.Errorf("duplicate headings must get unique IDs: %#v", r.TOC[:2])
	}
	if r.TOC[2].Text != "Heading with bold and code" {
		t.Errorf("TOC heading text = %q", r.TOC[2].Text)
	}
	if !strings.Contains(html, `aria-label="Link to section: Heading with bold and code"`) {
		t.Errorf("aria-label missing/inaccurate in:\n%s", html)
	}
	if strings.Contains(html, `<unsafe>`) {
		t.Error("raw HTML inside heading must be escaped/omitted")
	}
	if strings.Contains(html, `id="not-a-heading-inside-code"`) {
		t.Error("heading syntax inside a code fence must not become a heading")
	}
}

func TestCodeBlockVariants(t *testing.T) {
	src := "```unknownlang\nhello <world> & stuff\n```\n\n" +
		"```go linenos\npackage main\n```\n\n" +
		"```\"><script>alert(1)</script>\nplain\n```\n\n" +
		"    indented code\n"
	r, err := Document(src)
	if err != nil {
		t.Fatal(err)
	}
	html := r.HTML
	if strings.Contains(html, "<script") {
		t.Errorf("language info string injected markup:\n%s", html)
	}
	if !strings.Contains(html, `<span class="code-lang">unknownlang</span>`) {
		t.Errorf("unknown language label missing:\n%s", html)
	}
	if !strings.Contains(html, `hello &lt;world&gt; &amp; stuff`) {
		t.Errorf("unknown language code should be escaped and readable:\n%s", html)
	}
	if !strings.Contains(html, `<span class="code-lang">go</span>`) {
		t.Errorf("info-string language should use first token:\n%s", html)
	}
	if !strings.Contains(html, `class="chroma code-block language-go"`) {
		t.Errorf("expected sanitized go language class:\n%s", html)
	}
	if !strings.Contains(html, `<span class="code-lang">text</span>`) {
		t.Errorf("indented code block should use text label:\n%s", html)
	}
	if got := strings.Count(html, `class="code-wrap"`); got != 4 {
		t.Errorf("code wrap count = %d, want 4", got)
	}
	if got := strings.Count(html, `data-copy hidden aria-label="Copy code to clipboard"`); got != 4 {
		t.Errorf("copy buttons = %d, want 4", got)
	}
}

func TestHighlightFallbackAndCSS(t *testing.T) {
	out, err := Highlight("plain <tag> & text", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "plain &lt;tag&gt; &amp; text") {
		t.Errorf("fallback highlighting did not escape: %q", out)
	}
	if strings.Contains(out, "<pre") {
		t.Errorf("Highlight should return fragments only: %q", out)
	}

	var css bytes.Buffer
	if err := WriteChromaCSS(&css); err != nil {
		t.Fatal(err)
	}
	s := css.String()
	for _, want := range []string{
		"Generated by internal/render",
		".chroma {",
		".chroma .k { color: #ffb86b }",
		".chroma .s { color: #9ece6a }",
		".chroma .nf { color: #82aaff }",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("generated Chroma CSS missing %q\n%s", want, s[:min(len(s), 600)])
		}
	}
}

func TestInlineAndEmptyDocument(t *testing.T) {
	r, err := Document("")
	if err != nil {
		t.Fatal(err)
	}
	if r.HTML != "" || len(r.TOC) != 0 {
		t.Errorf("empty document rendered as %q toc=%v", r.HTML, r.TOC)
	}
	frag, err := Inline("hello **world**")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(frag, "hello <strong>world</strong>") {
		t.Errorf("Inline = %q", frag)
	}
}

func TestHeadingPrefixKeepsIDsUniqueAcrossBodies(t *testing.T) {
	src := "## Scope\n\nBody one.\n\n### Scope\n\nBody two.\n\n[return to top](#scope)\n"
	a, err := Render(src, Options{HeadingPrefix: "project-alpha-"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Render(src, Options{HeadingPrefix: "project-beta-"})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.TOC) != 2 || len(b.TOC) != 2 {
		t.Fatalf("unexpected TOC sizes: %#v / %#v", a.TOC, b.TOC)
	}
	if a.TOC[0].ID != "project-alpha-scope" || a.TOC[1].ID != "project-alpha-scope-1" {
		t.Errorf("alpha TOC IDs = %#v", a.TOC)
	}
	if b.TOC[0].ID != "project-beta-scope" || b.TOC[1].ID != "project-beta-scope-1" {
		t.Errorf("beta TOC IDs = %#v", b.TOC)
	}
	for _, want := range []string{
		`<h2 id="project-alpha-scope">Scope<a class="heading-anchor" href="#project-alpha-scope"`,
		`<h3 id="project-alpha-scope-1">Scope<a class="heading-anchor" href="#project-alpha-scope-1"`,
	} {
		if !strings.Contains(a.HTML, want) {
			t.Errorf("prefixed heading output missing %q:\n%s", want, a.HTML)
		}
	}
	// Manual in-body anchor fragments are left untouched: prefixing is scoped
	// to generated headings so authors can link to explicit targets.
	if !strings.Contains(a.HTML, `<a href="#scope">return to top</a>`) {
		t.Errorf("explicit in-body fragment should not be rewritten:\n%s", a.HTML)
	}
	// Invalid prefixes are ignored rather than emitted into IDs.
	c, err := Render(src, Options{HeadingPrefix: "Bad Prefix\"><x"})
	if err != nil {
		t.Fatal(err)
	}
	if c.TOC[0].ID != "scope" {
		t.Errorf("invalid prefix should be ignored, TOC = %#v", c.TOC)
	}
}

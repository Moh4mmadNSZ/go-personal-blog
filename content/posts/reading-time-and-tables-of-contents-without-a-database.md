---
title: "Reading Time and Tables of Contents Without a Database"
description: "How a static Go build derives reading time, heading anchors, and a table of contents from Markdown so the browser does no content processing."
date: "2026-11-28"
tags: ["go", "static-sites", "performance"]
cover: ""
---

Two small features make a technical article easier to approach: an honest
estimate of how long it will take to read, and a table of contents that lets a
reader jump to the part they need. On a static site both can be computed once,
at build time, from the same Markdown the reader will see.

There is no reason for the browser to parse headings, count words, or build a
second navigation tree after downloading a JavaScript bundle. The build
already has the document.

## Estimate reading time at build time

The reading-time estimate is intentionally simple: count the words outside
fenced code blocks, divide by a words-per-minute assumption, round up, and
never display less than one minute.

```go
func ReadingMinutes(body string, wordsPerMinute int) int {
	if wordsPerMinute <= 0 {
		wordsPerMinute = 200
	}
	words := WordCount(body) // excludes fenced code blocks
	minutes := (words + wordsPerMinute - 1) / wordsPerMinute
	if minutes < 1 {
		minutes = 1
	}
	return minutes
}
```

The default is 200 words per minute, configured in `site.yml` as
`words_per_minute`. Code blocks are excluded because reading Go or CSS is not
linear prose reading. The result is a rough guide, not a promise. A 1,400-word
article reports seven minutes at 200 words per minute; a 180-word note reports
one minute.

Keeping the formula in one function makes it testable. The test suite checks
exact boundaries: 200 words is one minute, 201 words is two, an empty body is
still one minute, and 300 words inside a tilde-fenced code block are ignored.

## Walk the AST for a table of contents

Goldmark parses Markdown into an AST before rendering it. The renderer assigns
each heading a unique ID through the `parser.WithAutoHeadingID()` option, so
the table of contents can be extracted from the same tree that produces the
HTML.

```go
func collectTOC(doc ast.Node, src []byte) []TOCEntry {
	var entries []TOCEntry
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok || h.Level < 2 || h.Level > 4 {
			return ast.WalkContinue, nil
		}
		text := inlineText(h, src)
		id := headingID(h, src) // from AttributeString("id")
		entries = append(entries, TOCEntry{ID: id, Text: text, Level: h.Level})
		return ast.WalkContinue, nil
	})
	return entries
}
```

Three details matter:

- **The HTML page title is the only `h1`.** Article bodies must start headings
  at `##`, so the table of contents covers `h2` through `h4`. Content
  validation rejects `#` headings before rendering.
- **TOC text comes from the AST, not from a regex over the source.** Inline
  emphasis, inline code, and links contribute their visible text. Headings
  inside fenced code blocks are never seen as headings.
- **IDs are generated once.** The same heading ID appears in the `<h2>` tag,
  its anchor link, and the table of contents entry. There is no second
  slugification algorithm that can drift.

A table of contents is displayed when an article has at least three headings
in the `h2`–`h4` range. Shorter notes do not need a navigation block.

## Anchors that stay accessible

Linking directly to a section is useful in documentation and in discussions
with colleagues. Each Markdown heading is rendered with a keyboard-focusable
permalink:

```html
<h2 id="anchors-that-stay-accessible">
  Anchors that stay accessible
  <a class="heading-anchor" href="#anchors-that-stay-accessible"
     aria-label="Link to section: Anchors that stay accessible">#</a>
</h2>
```

The anchor is visually quiet until hovered or focused, but it remains in the
tab order and has an explicit label. Headings use `scroll-margin-top` so
following an anchor does not hide the heading under the sticky header.

On desktop, the TOC sits in a sticky right rail aligned with the article
content. Below the large-screen breakpoint it becomes a `<details>` element
above the article, so the mobile layout does not push the article text down or
depend on JavaScript to open it.

## Rendering once is the performance feature

In a client-rendered table of contents, the browser would need the full article
body before it could build navigation, and changes to heading semantics would
need to be mirrored in a component. Here the browser receives:

- One static HTML document with headings, IDs, anchor links, and TOC already
  present.
- One small stylesheet for syntax highlighting and one for the site.
- A tiny script that adds copy buttons and updates a native progress element.

That means the table of contents is usable as soon as the HTML arrives, works
with JavaScript disabled, and adds no layout shift. There is nothing to
hydrate and no second source of truth.

## Edge cases worth testing

The happy path is easy; the edge cases are where generated navigation usually
breaks. The renderer tests cover:

- Duplicate heading text, which must receive unique IDs (`same-heading`,
  `same-heading-1`) so both anchors work.
- Headings with emphasis, inline code, and ampersands, whose TOC text must be
  plain readable text and whose IDs must remain URL-safe.
- Heading-like lines inside fenced code blocks, which must not enter the TOC.
- Raw HTML in headings, which is omitted rather than executed.
- Empty documents and documents with no headings, which produce an empty TOC
  and still render cleanly.
- Fenced code blocks with unknown or missing languages, which fall back to
  plain text instead of failing the build.

For how these derived values fit into the rest of the pipeline, see
[Why This Blog Is a Go Static Site Generator](/blog/why-this-blog-is-a-go-static-site-generator/).

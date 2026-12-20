---
title: "Validating Markdown Frontmatter in Go"
description: "A strict, testable frontmatter pipeline in Go: delimiter parsing, strict YAML decoding, UTC dates, slug collisions, and excluding drafts safely."
date: "2026-12-12"
tags: ["go", "markdown", "content-pipeline"]
cover: ""
---

Markdown in Git is a pleasant publishing workflow right up until a malformed
file silently ships. A missing closing delimiter, a date typed as
`12/05/2026`, or a draft that accidentally shares a slug with a published post
are all easy mistakes to make and annoying to find in production. The build is
the right place to catch them.

## Why validation belongs in the build

A static site has no server-side request path where errors can be logged and
ignored. Every content mistake either fails the build or becomes part of the
published artifact. Failing early is much better than rendering a broken page,
so the generator treats content files as structured input rather than loose
text.

Three rules do most of the work:

1. Required metadata must exist and have the right shape.
2. Duplicate slugs are rejected across **all** posts, including drafts.
3. Drafts are validated, then filtered out of every public artifact.

The third rule is subtle. If drafts were skipped before validation, a draft
with a broken date could sit unnoticed until the day it is published. If
duplicate checking ran after filtering drafts, publishing a draft could fail or
overwrite an existing URL. Loading and validating everything first, then
filtering, avoids both problems.

## Splitting frontmatter without surprises

Frontmatter is a YAML block between two `---` lines at the very start of a
file. The parser should handle a UTF-8 byte-order mark and CRLF line endings
without letting either leak into the YAML or the Markdown body.

```go
var frontmatterDelim = regexp.MustCompile(
	`(?s)\A---[ \t]*\r?\n(.*?)(?:\r?\n)?---[ \t]*(?:\r?\n|\z)`,
)

func SplitFrontmatter(src string) (fm, body string, err error) {
	src = strings.TrimPrefix(src, "\ufeff")
	m := frontmatterDelim.FindStringSubmatchIndex(src)
	if m == nil {
		return "", "", ErrNoFrontmatter
	}
	// m[2]:m[3] is the YAML block; m[1] is the end of the full match.
	return src[m[2]:m[3]], src[m[1]:], nil
}
```

One off-by-one detail matters here: the body starts at the end of the whole
match, not the end of the YAML capture group. Using the group's end index
leaves the closing `---` at the top of every rendered article.

## Decode strictly with yaml.v3

By default, YAML decoders ignore keys that do not map to a struct field. That
is convenient for general configuration and a liability for content
frontmatter: a typo like `descripton` quietly produces an empty summary. Go's
`yaml.v3` has `KnownFields(true)` for exactly this case.

```go
type Post struct {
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

func decodeFrontmatter(path, fm string, target any) error {
	dec := yaml.NewDecoder(strings.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("%s: bad frontmatter: %w", path, err)
	}
	return nil
}
```

Decoding into a struct also means booleans like `draft` are real booleans, not
the string `"true"` or `"yes"` that an ad-hoc parser might accept.

## Rules that catch real mistakes

After decoding, validation enforces a small, documented contract:

| Field | Required | Rule |
| --- | --- | --- |
| `title` | yes | Non-empty, at most 120 characters |
| `date` | yes | `YYYY-MM-DD`, parsed as a UTC calendar date |
| `description` | no | Falls back to the first prose paragraph (max 160 characters) |
| `updated` | no | Same date format; cannot be earlier than `date` |
| `slug` | no | Defaults to a slugified title; `^[a-z0-9]+(-[a-z0-9]+)*$` |
| `tags` | no | Trimmed, deduplicated, empty tags rejected |
| `draft` | no | Defaults to `false`; validated even when excluded |
| `cover` | no | Absolute http(s) URL or safe site-asset path |
| `author` | no | Defaults to the site author during the build |

Dates are date-only values. Accepting full timestamps would make ordering and
feed output depend on time zone assumptions, so the format is deliberately
narrow: `2026-12-12` means that calendar date in UTC everywhere.

Tags in YAML flow syntax are easy to write and easy to get wrong:

```yaml
---
title: "A useful title"
date: "2026-12-12"
tags: ["go", "markdown"]
draft: false
---
```

Two more checks are worth calling out. First, body headings must start at
`##`; the page template owns the single `<h1>` for accessibility and SEO.
Second, raw HTML in Markdown is never trusted. Goldmark's default renderer
omits it rather than executing it, and dangerous link schemes such as
`javascript:` are dropped during rendering. Validation and rendering are
separate layers, and both are tested.

## Testing the failure paths

Validation code is only useful if its failures are tested as carefully as its
successes. Table-driven tests with a temporary directory cover the contract
without touching the real content tree:

```go
func TestRejectsUpdatedBeforeDate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "post.md")
	err := os.WriteFile(path, []byte(`---
title: "Example"
date: "2026-12-12"
updated: "2026-12-01"
---
Some body text.
`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := content.LoadPost(path); err == nil {
		t.Fatal("expected updated-before-date to fail validation")
	}
}
```

In the real suite, cases include missing titles, invalid calendar dates,
duplicate YAML keys, unknown fields, empty tags, empty bodies, dangerous cover
paths, duplicate slugs across a draft and a published post, and malformed
Markdown with a level-one heading. The point is not test count for its own
sake; it is that every rule in the table above has an example that fails for
the intended reason.

## What strictness buys

Once validation passes, the rest of the build can assume its inputs make
sense. Reading time can count words, the TOC can rely on unique heading IDs,
the feed can format dates without guessing, and pagination can sort
deterministically by date and slug. When something is wrong, the error names
the file and field before anything is published.

For the broader architecture behind this pipeline, read
[Why This Blog Is a Go Static Site Generator](/blog/why-this-blog-is-a-go-static-site-generator/).

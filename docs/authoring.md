# Authoring guide

Everything published on the site is plain Markdown and YAML kept in this
repository. There is no admin panel and no database. This guide covers the
content layout, frontmatter reference, Markdown rules, and how to preview and
troubleshoot.

## Where content lives

```text
content/
  posts/<file>.md       # blog articles, published or draft
  projects/<file>.md    # portfolio entries
  pages/about.md        # About page metadata and body
site.yml                # site identity, links, and build settings
static/assets/         # CSS, JS, icons, social card, portraits, project previews
```

- Posts and projects are loaded from every `*.md` file directly inside their
  folder (subfolders are not scanned).
- The **About** page title, description, and updated date come from
  `content/pages/about.md`; the page heading is its `title`.
- Identity copy (name, role, tagline, intro, email, organization, repository
  URL, social links) lives in `site.yml`, so the same facts are not repeated
  across pages.
- Content files are the only input. Unknown frontmatter keys are errors, and
  unknown extra top-level `.md` files in the content folders are validated
  just like real ones.

## Frontmatter

Every Markdown file begins with a YAML frontmatter block delimited by `---`:

```markdown
---
title: "My article title"
description: "A one-sentence summary used for cards, meta tags, and feeds."
date: "2026-02-10"
updated: "2026-02-14"
slug: "my-article-title"
tags: ["go", "testing"]
draft: false
cover: "assets/my-cover.png"
author: "Moh4mmad"
---

Body starts here.
```

Rules common to all content files:

- The opening `---` must be the first line (a UTF-8 BOM is tolerated).
- YAML decoding uses strict known fields: a typo such as `tag:` or `drafts:`
  fails validation instead of being silently ignored.
- Dates are calendar dates in UTC, formatted exactly `YYYY-MM-DD`.
- String fields are trimmed of surrounding whitespace.
- Empty files, missing frontmatter, and a body containing only whitespace are
  rejected.

### Posts (`content/posts/*.md`)

| Field | Required | Rules |
| --- | --- | --- |
| `title` | Yes | Non-empty, at most 120 characters. |
| `description` | No (fallback) | Used for meta description, cards, RSS, and listings. If omitted, the first prose paragraph is extracted (Markdown punctuation stripped, capped at 160 characters). Validation fails if neither is available. |
| `date` | Yes | `YYYY-MM-DD`. Controls ordering and RSS publication date (`T00:00:00Z`). |
| `updated` | No | `YYYY-MM-DD`; must not be earlier than `date`. When set, shown on the article, used for `dateModified` in structured data, and used as sitemap `lastmod`. |
| `slug` | No | URL segment for `/blog/<slug>/`. Defaults to a slugified `title`. Must match `^[a-z0-9]+(-[a-z0-9]+)*$` (lowercase letters, digits, single hyphens). Must be unique across **all** post files, including drafts. |
| `tags` | No | YAML list of non-empty strings. Tags are trimmed, de-duplicated case-insensitively (first spelling wins), and shown in listings and meta tags. |
| `draft` | No | Boolean, default `false`. See [Drafts](#drafts). |
| `cover` | No | Absolute `http(s)` URL, or a path to a file inside `static/` such as `assets/images/cover.png`. Local covers are checked at build time and must exist. |
| `author` | No | Defaults to `author` in `site.yml`. Displayed on the article and used in `BlogPosting` structured data. |

Posts are ordered newest first by `date`, then by `slug` ascending for
determinism. The filename is not part of the URL; `slug` is.

Reading time is computed from prose words only (fenced code blocks are
excluded), rounded up, minimum 1 minute, at `words_per_minute` (default 200
in `site.yml`).

### Drafts

`draft: true` keeps an article completely out of the public site:

- No page is generated for it and its URL never appears in any HTML file,
  RSS feed, sitemap, or other output.
- It is excluded from listings, pagination, previous/next links, tag counts,
  and the home page.
- It is still validated (metadata, slug format, body rules) and still counts
  for duplicate-slug detection, so publishing it later cannot collide with an
  existing URL.
- Publishing a draft is just changing `draft` to `false` (or removing the
  line) and committing.

`blog serve` excludes drafts exactly like production. There is no private
draft preview mode; to preview a draft locally, temporarily set
`draft: false` before running `serve` (do not push that edit unless you intend
to publish).

### Projects (`content/projects/*.md`)

| Field | Required | Rules |
| --- | --- | --- |
| `title` | Yes | Non-empty, at most 120 characters. |
| `description` | Yes | Short summary shown in the card/heading area and meta description. |
| `category` | No | Short label (at most 60 characters, single line) shown beside the project number on Home and Projects, e.g. `Backend + web`. |
| `stack` | Yes | Non-empty list of technologies; rendered as tags. |
| `repo` | One of `repo` / `demo` | Absolute `http(s)` URL. |
| `demo` | One of `repo` / `demo` | Absolute `http(s)` URL. |
| `cover` | No | Same path/URL rules as post covers. Displayed on the Home project mosaic and at the top of the Projects entry. |
| `cover_alt` | No | Alt text for the project cover, at most 200 characters and single line. Defaults to `Preview image for <title>` when omitted, so every cover has descriptive alt text. |
| `featured` | No | Boolean. Featured projects are preferred in the Home page mosaic; non-featured entries fill any remaining slots up to `home_projects`. |
| `sample` | No | Boolean. Marks a template placeholder: the card gets a visible **Sample** badge and the Projects page shows a notice. Use it for every example entry. |
| `order` | No | Integer; projects sort by `order` ascending, then `title` ascending. Default `0`. |

The project **slug and anchor come from the filename**, not from a frontmatter
field: `content/projects/my-tool.md` produces the slug `my-tool` and the page
anchor `project-my-tool`. Filenames must slugify to a non-empty lowercase
slug, and duplicate slugs are rejected.

Every project is rendered on the single `/projects/` page as an `<article>`
with its rendered Markdown body. Because several bodies share one HTML
document, each body's heading IDs are prefixed with `project-<slug>--` (for
example `project-my-tool--overview`). **Consequence for in-body links:** a
Markdown link to a heading in the same project body must use the prefixed ID,
e.g. `[Overview](#project-my-tool--overview)`. The verifier rejects fragment
links whose target ID does not exist. Cross-project links should point to the
`/projects/` page plus the project anchor, or to the specific heading ID.

To add a project, create a new Markdown file in `content/projects/` and fill
in the required fields. Real projects do not need a `sample` field; setting
`sample: true` marks a template placeholder and makes the Projects page show
its sample notice until no entries carry the flag. All current entries are
real projects.

### About page (`content/pages/about.md`)

| Field | Required | Rules |
| --- | --- | --- |
| `title` | Yes | Non-empty, at most 120 characters. Used as the page `<h1>`. |
| `description` | No (fallback) | Meta description and structured-data description. Falls back to the first body paragraph (up to 160 characters). |
| `updated` | No | `YYYY-MM-DD`. Displayed as "Last updated …" and used as `dateModified` in `AboutPage` structured data. |

The body is rendered Markdown. It must not contain a level-1 heading (the
template provides the page's single `<h1>`). Identity details (name, role,
tagline, intro, email, organization, social links, repository URL) come from
`site.yml` and appear automatically in the hero, footer, About aside, and
structured data.

## Site configuration (`site.yml`)

All keys are optional in the sense that built-in defaults exist, but a real
site should set at least the identity fields. Unknown keys and trailing YAML
documents are rejected.

| Key | Default | Purpose |
| --- | --- | --- |
| `title` | `Untitled Blog` | Site/brand name. Required to be non-empty. |
| `description` | `A personal developer blog.` | Default site description, used in feeds/structured data. Required. |
| `base_url` | `http://localhost:8080/` | Absolute `http(s)` URL of the deployed site, e.g. `https://user.github.io/repo/`. No credentials, query, fragment, or whitespace. Its path becomes the base path for all internal URLs. |
| `author` | `Site Author` | Site author name; default post author and structured-data name. Required. |
| `role` | `Software Developer` | Shown in the home hero eyebrow and `Person.jobTitle`. |
| `tagline` | `Notes on software engineering.` | Hero tagline under the site name. |
| `intro` | `Welcome to my developer blog.` | First-person intro paragraph on the Home page. |
| `blog_intro` | `Articles on software engineering and building reliable software.` | Lead paragraph on the Blog index. |
| `email` | empty | Optional public email address. Shown as an **Email** `mailto:` link on Home, About, and footer, and in `Person.email`. Must be a valid address. |
| `organization` | empty | Optional organization name; emitted as `Person.worksFor` in About structured data. |
| `repo_url` | empty | Optional absolute `http(s)` URL of the site's source repository, shown as a source link. |
| `twitter` | empty | Optional X/Twitter handle (letters, digits, underscores; up to 15). When set, emitted as `twitter:site`. |
| `language` | `en` | HTML `lang` and structured-data language tag, e.g. `en` or `en-GB`. |
| `social` | empty | List of `{name, url}` profile links (absolute `http(s)` URLs). Shown on Home, About, and footer with `rel="me noopener noreferrer"`. A GitHub URL is used for `Person.url` in structured data. |
| `words_per_minute` | `200` | Reading-speed assumption. Must be positive. |
| `posts_per_page` | `10` | Articles per Blog index page. Must be positive. |
| `home_posts` | `3` | Number of recent articles shown on the Home page. Must be positive. |
| `home_projects` | `4` | Number of project cards shown on the Home page mosaic. Must be positive; extra projects remain listed on `/projects/`. |
| `focus` | empty | Technical Focus list shown on the Home page. Each entry needs a non-empty `title` (≤80 characters) and `detail` (≤300 characters), with optional `tools` list (trimmed, de-duplicated, non-empty strings). Titles must be unique. |
| `content_dir` | `content` | Relative directory containing `posts/`, `projects/`, `pages/`. |
| `output_dir` | `public` | Relative output directory. Must stay inside the project root and not collide with reserved project paths (see below). |

`base_url` can be overridden for a build with the `-base-url` flag or the
`BLOG_BASE_URL` environment variable.

## Markdown support and rules

The renderer uses Goldmark with GitHub-style extensions:

- Headings (`##` through `######`), paragraphs, emphasis, bold, inline code
- Ordered and unordered lists, nested lists, task lists (`- [x] done`)
- Blockquotes, horizontal rules
- Tables (wrapped in a keyboard-focusable scroll container)
- Links and autolinks (`<https://example.com>` or bare URLs)
- Images (`![alt text](path-or-url)`) with lazy loading
- Footnotes (`[^1]` … `[^1]: note`)
- Strikethrough (`~~text~~`)
- Fenced code blocks with a language (` ```go `, ` ```bash `, etc.) and
  indented code blocks. Fenced blocks are syntax-highlighted at build time,
  get a language label, and receive a copy button when JavaScript is enabled.

### Raw HTML is not trusted

Raw HTML in Markdown is **never** passed through as markup. Goldmark's unsafe
mode is not enabled, so tags such as `<script>`, `<iframe>`, `onclick=...`, or
`<div style="...">` in a post, project, or page body appear as inert text (or
are stripped by the Markdown parser) instead of becoming live HTML. Write
Markdown only; use `site.yml` and templates for anything that must change the
page structure.

### Links and URLs

- Allowed link/image schemes: `http`, `https`, `mailto`, `tel`, and relative
  URLs. Anything else (`javascript:`, `data:`, `vbscript:`, `file:`, …) is
  dropped, including obfuscated forms with embedded whitespace.
- External links (http/https) are rendered with
  `rel="noopener noreferrer"`. Generated pages never use `target="_blank"`.
- Root-relative links and images (`/blog/`, `/assets/...`) are rewritten at
  build time with the configured base path, so they work on project-subpath
  hosting. Do not include the repository base path yourself.
- Relative links are resolved by the browser from the current page. Prefer
  root-relative paths for internal links so they do not depend on the page
  depth.
- Every link and fragment in generated HTML is verified: internal targets must
  exist in the output, in-page `#fragment` links must match an existing `id`,
  and external anchors must carry `rel="noopener"` without `target`.
- A plain URL in Markdown is auto-linked; email addresses wrapped in angle
  brackets (`<name@example.com>`) become `mailto:` links.

### Headings, anchors, and table of contents

- **Do not start body headings at level 1.** The template owns the single
  `<h1>` (article title, project title, page title). A Markdown `# Heading`
  or setext `===` heading is rejected with: `body must not contain level-1
  headings; start at ## so the page keeps one <h1>`.
- Start sections at `##`, then `###`, `####`. Every heading gets a stable
  slugified ID and a focusable `#` anchor link with an accessible label.
- Heading IDs are generated from the heading text (lowercase, hyphenated,
  duplicates get numeric suffixes). On the Projects page the IDs are prefixed
  with `project-<slug>--` as explained above.
- On articles, a table of contents is shown from the `##`–`####` headings when
  there are at least three of them: a sticky desktop sidebar and a collapsible
  mobile disclosure. Shorter articles omit it.
- Headings inside fenced code blocks are not counted for reading time or the
  H1 check.

### Tables and wide content

Wrap nothing yourself: Markdown tables are automatically placed in a
horizontally scrollable container with `tabindex="0"`, so keyboard users can
scroll wide tables with the arrow keys. Code blocks are also keyboard
focusable and horizontally scrollable.

## Adding and editing content

### New article

1. Create `content/posts/my-new-article.md` with frontmatter (`title`, `date`
   are the minimum if the body starts with a prose paragraph that can serve as
   the description; setting `description` explicitly is recommended).
2. Write the body starting at `##` headings.
3. Optionally set `slug`, `tags`, `updated`, `cover`, `author`.
4. Run `go run ./cmd/blog validate` (or `serve`) and fix any reported issue.
5. Commit and push to `main`; CI validates, tests, and deploys (once Pages is
   enabled).

### Edit or remove an article

Edit the Markdown file and commit. Changing a published post's `slug` breaks
old URLs; if you need a permanently moved URL, leave the old file in place
with a note pointing to the new one, or add a redirect at your hosting
provider. Removing a post removes its page, feed entry, and sitemap entry on
the next build.

### New project

1. Create `content/projects/acme-cli.md` (the filename determines the anchor
   `project-acme-cli` and heading prefix).
2. Add `title`, `description`, `stack`, and at least one of `repo` / `demo`.
3. Optionally add `category`, `cover: "assets/projects/<file>.webp"`, and
   descriptive `cover_alt`. Use `featured: true` and/or `order` to control
   placement. Omit `sample` (or set `sample: false`) for real work.
4. For in-body heading links, remember the `project-acme-cli--` ID prefix.
5. Keep `sample` unset (or `sample: false`); remove `sample: true` when
   replacing a placeholder with real work.

### Update About or site identity

- `content/pages/about.md` — About page body, description, updated date.
- `site.yml` — name, role, tagline, intro, email, organization, social links,
  repository URL, and build settings. The hero, About aside, footer, meta
  tags, and structured data update together on the next build.

### Covers and assets

Site images (icons, stylesheets, covers, portraits, project previews) live
under `static/`. Files there are copied to `/assets/` in the output; reference
them in frontmatter as `assets/<path>`, for example a file at
`static/assets/projects/minibank.webp` is referenced as
`assets/projects/minibank.webp`.

- **Social card**: `static/assets/og-default.png` is 1200×630 and is used as
  the default Open Graph/Twitter image when a post has no cover.
- **Project covers**: `static/assets/projects/*.webp` are 1440×900 original
  concept-preview illustrations of each product's interface. They are labelled
  "Concept preview" on the Home mosaic and "an original illustration of the
  product interface, not a screenshot" on the Projects page. Keep that label
  accurate if you replace one; if you add a real screenshot, consider updating
  the caption copy in `templates/projects.html` and the badge in
  `templates/home.html`.
- **Portraits**: the Home hero uses
  `static/assets/photos/portrait-hero-{480,720,1040}.webp` with
  `portrait-hero.jpg` fallback; About uses
  `static/assets/photos/portrait-about-{400,640,880}.webp` with
  `portrait-about.jpg` fallback. They are `<picture>` elements with
  `srcset`/`sizes`, explicit width/height, and meaningful alt text in
  `templates/home.html` and `templates/about.html`.
- **Swapping the portraits**: replace the files above while keeping the same
  aspect ratio (4:5) and similar widths, or run your own image pipeline and
  update the filenames in the `HeroPhotoSrc*` / `AboutPhotoSrc*` helpers in
  `internal/build/views.go`. Update the alt text in the templates to describe
  the new photo. The current portraits are the owner-supplied personal images
  (preserved unedited apart from resizing/format conversion and the About
  photo's black-and-white presentation); no generated replacement is used.
- The About structured data references `portrait-about-640.webp`, so keep that
  file present when swapping the About portrait.

## Previewing locally

```sh
go run ./cmd/blog serve            # http://127.0.0.1:8080/
go run ./cmd/blog serve -addr 127.0.0.1:9000
```

`serve` builds into a temporary directory with the local base URL, so nothing
in `public/` is touched and drafts stay excluded. Use
`go run ./cmd/blog build` followed by opening `public/index.html` only if
your base URL is `/`; a project-subpath build expects to be hosted under that
path, which is why `serve` exists.

## Validation and common errors

Run validation before committing:

```sh
go run ./cmd/blog validate     # content + full rendered output + verifier
go run ./cmd/blog build        # validates, then publishes to public/
```

`validate` catches both content errors and generated-output problems. Typical
messages and fixes:

| Message (excerpt) | Cause and fix |
| --- | --- |
| `missing YAML frontmatter delimited by ---` | The file does not start with `---` frontmatter. |
| `bad frontmatter: field xyz not found` | Unknown frontmatter key (strict mode). Fix the spelling or remove the field. |
| `title is required` / `date is required` | Add the missing required field. |
| `date "..." must be YYYY-MM-DD` | Use an exact `YYYY-MM-DD` UTC date. |
| `updated (...) is before date (...)` | `updated` must be on or after `date`. |
| `invalid slug ...` | Use lowercase letters, digits, and single hyphens only. |
| `duplicate slug "..." in ...` | Two post files resolve to the same slug (including drafts). Change `slug` or the title. |
| `description is required (or add a prose paragraph to derive it from)` | Add `description` or ensure the body starts with a prose paragraph. |
| `body is empty` | Add Markdown content after the frontmatter. |
| `body must not contain level-1 headings; start at ## ...` | Replace `# Heading` / `===` with `## Heading`. |
| `cover "..." does not exist in static/` | Local cover paths must point to an existing file under `static/` (reference it as `assets/...`). |
| `category longer than 60 characters` / `cover_alt longer than 200 characters` | Shorten the project `category` or `cover_alt`; `cover_alt` must also be a single line. |
| `config: focus[0].title is required` / `detail is required` | Give every `focus` entry both a `title` and a `detail` in `site.yml`. |
| `config: focus title "..." is duplicated` | Use unique titles in the `focus` list. |
| `at least one of repo or demo is required` | Add an absolute `http(s)` URL for `repo` and/or `demo`. |
| `stack must list at least one technology` | Add at least one item to `stack`. |
| `filename must produce a non-empty URL slug` | Rename a project file to contain letters/digits. |
| `config: email ... is not a valid email address` | Fix `email` in `site.yml` or remove the key. |
| `build: output directory "..." collides with a reserved project path` | Do not point `output_dir` / `-out` at `content`, `templates`, `static`, `.git`, `cmd`, `internal`, `docs`, or other reserved entries. |
| `verify: ...` | The generated output failed a production gate (missing metadata, broken link/fragment, unexpected draft URL, invalid feed/structured data, etc.). Fix the content or template named in the message. |

The full verifier fails the build (and `validate`) if any public HTML page
has missing/duplicate titles or descriptions, missing canonical/OG URLs,
invalid JSON-LD, multiple `<h1>` or `<main>` elements, duplicate IDs, broken
internal links or fragments, external anchors without `rel="noopener"`,
`target` attributes, inline event handlers or `style` attributes, untrusted
`<script>` sources, `<iframe>`/`<object>`/`<embed>`/`<form>`, images without
`alt`, symlinked output files, or any trace of a draft slug.

## Publishing checklist

1. `gofmt -l .` prints nothing.
2. `go vet ./...` and `go test -race ./...` pass.
3. `go run ./cmd/blog validate` passes.
4. `go run ./cmd/blog serve` looks right locally (keyboard, mobile widths,
   draft absent).
5. Commit and push to `main`.
6. First time only: enable GitHub Pages (Settings → Pages → Source:
   **GitHub Actions**), then run or re-run the **Deploy to GitHub Pages**
   workflow. See the README for the `BLOG_BASE_URL` repository variable and
   custom-domain notes.

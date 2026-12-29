# Architecture

This document records the repository audit that preceded the redesign, the
architecture options considered, and the decisions that shape the public site.
It is the reference for maintainers when changing content, rendering, or
deployment behaviour.

## Starting point (audit)

The repository was a small, early-stage Go web project on `main`:

| Area | What existed | Finding |
| --- | --- | --- |
| Runtime server | `cmd/server/main.go`, `internal/router/router.go`, `internal/handler/home.go` | A `net/http` server listening on `:8080` with hardcoded HTML templates and no timeouts or graceful shutdown. Not deployable as a running app on GitHub Pages. |
| Pages | `templates/index.html`, `templates/blog.html`, `templates/about.html` | Static hand-written markup with hardcoded placeholder copy and no shared layout, styling, or real article pages. |
| Content model | `internal/content/content.go` | Loading and validation for posts/projects with YAML frontmatter, but not wired to any page. Drafts were filtered before duplicate-slug detection, so a draft could later collide with a published slug. |
| Configuration | `internal/config/config.go` | YAML defaults plus `BLOG_BASE_URL` environment override, but not used by the server. |
| Markdown rendering | `internal/render/render.go` | Goldmark + Chroma rendering, TOC extraction, and raw-HTML escaping. Chroma output was class-based, but no matching Chroma CSS was generated and no heading anchor links were emitted. |
| Tests | `internal/render/smoke_test.go` one smoke test | Only coverage in the repository. |
| Automation & docs | One-line `README.md`, no `.github/` workflows | No CI, no deployment pipeline, no authoring guide. |

Baseline commands run on the starting commit (`a6e0e70`):

- `go build ./...` — passed
- `go vet ./...` — passed
- `go test ./...` — passed (1 test)

The starting point was a server scaffold plus an unwired content/rendering
snapshot. There was no database, authentication, admin panel, API, or existing
article content to preserve.

## Options considered

| Criterion | A. Go static site generator | B. Go HTTP backend + separate frontend | C. Other SSG (Hugo/Jekyll/Node) |
| --- | --- | --- | --- |
| Free hosting | Any static host, including GitHub Pages | Needs a running Go host or serverless adapter; GitHub Pages cannot run it | Static hosts, including GitHub Pages |
| Markdown in Git | Yes, at build time | Yes, but needs a server or build step to serve it | Yes |
| Runtime / operations | None in production | Always-running service, monitoring, restarts, scaling | None in production |
| Security surface | Build machine + static files only | Public server, HTTP middleware, dependency patching, TLS/ops | Build toolchain only |
| Performance / CWV | Pre-rendered HTML, tiny CSS, ~3 KB JS, no API calls | Warm server or CDN cache required; extra network hops | Pre-rendered HTML |
| SEO / social | Full control at build time (canonical, OG, JSON-LD, RSS, sitemap) | Requires careful SSR/meta handling | Good, with theme constraints |
| Maintainability | One Go toolchain, small dependency set, existing packages reused | Backend + frontend toolchains and API contract | Adds a second ecosystem/toolchain beyond Go |
| Deployment | Build in CI, publish static artifact | Needs a host with Go runtime or container support | Build in CI, publish static artifact |
| Long-term flexibility | Can add a hosted comment/search service or a server later without rewriting content | Ready for dynamic features not currently needed | Flexible, but would discard the existing Go code |

### Decision: Option A — Go static site generator

The public site is fully static. A Go command (`cmd/blog`) reads `site.yml`,
Markdown content from `content/`, and embedded templates/assets, then writes a
complete `public/` directory. Publishing is a Git commit to `main`; CI rebuilds
and deploys the artifact.

Why this fits the requirements:

- The site is read-only public content with no accounts, admin, comments, or
  database. A persistent server would add cost and attack surface with no
  product benefit.
- GitHub Pages (and Cloudflare Pages or Netlify) can host the output for free,
  while a Go HTTP process cannot run on GitHub Pages.
- The existing `internal/config`, `internal/content`, and `internal/render`
  packages are reused and hardened rather than discarded. This is an evolution
  of the repository, not a boilerplate replacement.
- All content-derived work (reading time, TOC, related navigation, feeds,
  sitemap, structured data, link checks) happens once at build time.

Why not a separate modern frontend framework (part of Option B/C):

- The required interactivity is limited to copy-code buttons and a reading
  progress indicator. A framework would add a Node toolchain, hydration, a
  larger JavaScript bundle, and another dependency surface for no measurable
  reader benefit.
- Go `html/template` provides contextual auto-escaping and gives precise
  control over semantic HTML needed for accessibility and SEO. Assets are
  hand-written CSS and a small vanilla JS file with no build step.
- If the project later needs richer interactive features, the Markdown content
  model and URL scheme remain viable inputs for a separate frontend; that
  migration is not blocked.

### Migration from the original server

The initial runtime server (`cmd/server`, `internal/router`,
`internal/handler`, and the placeholder root `templates/*.html`) was replaced by
the generator and its template set. Its only behaviour was serving three
hardcoded pages (`/`, `/blog`, `/about`); all three routes now exist as
pre-rendered static pages with richer content, joined by `/projects/` and
article detail pages. Keeping the server would have duplicated the rendering
path and contradicted the static hosting requirement, so it was removed.

## Architecture overview

```text
site.yml + content/**/*.md + static/** + templates/** (embedded in binary)
                              |
                              v
                  cmd/blog (validate | build | serve)
                              |
             +----------------+-----------------+
             |                                  |
       content.Load*                      render.Render
   (frontmatter validation,        (Goldmark + Chroma, heading
    slugs, ordering, drafts)        anchors, TOC, base-path rewrite)
             |                                  |
             +----------------+-----------------+
                              |
                              v
                         internal/build
      page views, SEO metadata, JSON-LD, RSS, sitemap, robots.txt,
      static assets + generated Chroma CSS, 404 page, _headers
                              |
                              v
                temp dir -> VerifyOutput -> atomic publish to public/
```

### Packages

| Package / path | Responsibility |
| --- | --- |
| `cmd/blog` | CLI with `validate`, `build`, and local `serve` subcommands; flags `-config`, `-out`, `-base-url`, and `-addr` (serve). Exit codes `0` success, `1` failure, `2` usage error. |
| `internal/config` | Load and validate `site.yml` with strict known fields and single-document YAML; normalize and validate identity (`email`, `organization`, socials, `repo_url`, `twitter`), `base_url`, and numeric settings; apply the `BLOG_BASE_URL` environment override; derive absolute and site-relative URL helpers from the base path. |
| `internal/content` | Parse frontmatter, validate metadata, generate/validate slugs, detect duplicate slugs across **all** posts including drafts, exclude drafts, sort posts, compute reading time, count prose words, load projects and pages, reject body H1 headings. |
| `internal/render` | Render Markdown to safe HTML: raw HTML omitted (escaped placeholders), dangerous URLs dropped, heading IDs + anchor links, TOC (h2–h4), class-based Chroma highlighting with copy-button markup, table scroll wrapper, external-link `rel`, root-relative link rewriting for subpath hosting, optional heading-ID prefix for multi-body pages. |
| `internal/build` | Build the in-memory site model, render every page with `html/template`, write feeds and metadata, copy assets, generate Chroma CSS, verify the generated tree, publish atomically, and serve the local preview. |
| `templates/` | Embedded semantic `html/template` pages (`home`, `blog`, `article`, `projects`, `about`, `notfound`) using shared head/skip-link/header/footer partials. |
| `static/assets/` | Embedded CSS, small vanilla JS, SVG/PNG icons, default social card, responsive portrait sets under `photos/`, and original project concept previews under `projects/`. Copied to `/assets/` in output. |
| `content/` | Source of truth for posts, projects, and the About page. |

## Content model

```text
site.yml                       # identity, social links, URLs, pacing
content/
  posts/<file>.md              # published + draft articles (draft: true)
  projects/<file>.md           # portfolio entries (sample: true for examples)
  pages/about.md               # About page body and metadata
```

### Posts

Frontmatter (strict YAML; unknown keys fail the build):

- Required: `title` (≤120 runes), `date` (`YYYY-MM-DD`, interpreted as a UTC
  calendar date).
- Optional: `description` (falls back to the first prose paragraph with inline
  Markdown punctuation stripped, capped at 160 runes), `updated` (`YYYY-MM-DD`,
  must not precede `date`), `slug` (defaults to a slugified title; must match
  `^[a-z0-9]+(-[a-z0-9]+)*$`), `tags` (trimmed, de-duplicated
  case-insensitively), `draft` (default `false`), `cover` (absolute `http(s)`
  URL or a site asset path under `static/` that must exist), `author`
  (defaults to the site author).
- Slug uniqueness is enforced across **all** posts, including drafts, so a
  draft can never collide with a published URL later.
- Drafts are validated (metadata, body rules) but excluded from every public
  artifact: pages, listings, pagination, previous/next links, RSS, sitemap, and
  verification scans for their URLs.
- Posts sort by `date` descending, then `slug` ascending for determinism.
- Dates are date-only calendar values in UTC. RSS uses
  `date T00:00:00Z`; display dates and sitemap `lastmod` use the same UTC date.
- Reading time is computed at build time from words outside fenced code blocks,
  rounded up, minimum 1 minute, at `words_per_minute` (default 200, documented
  assumption). The estimate is intentionally simple and deterministic.

### Projects

- Required: `title` (≤120 runes), `description`, `stack` (non-empty list), and
  at least one of `repo` or `demo` (absolute `http(s)` URLs).
- Optional: `category` (≤60 characters, single line label shown beside the
  project number), `featured` (preferred in the Home page project mosaic;
  non-featured entries fill leftover slots), `order` (ascending, then title),
  `cover` (absolute URL or site asset path), `cover_alt` (≤200 characters,
  single line alt text; defaults to `Preview image for <title>`), `sample`
  (marks example entries visibly as examples and triggers a notice on the
  Projects page).
- The project slug and page anchor come from the filename (`real.md` →
  `project-real`); duplicates are rejected. The project body is rendered
  Markdown; entries are content files with no separate portfolio data store.
- All project bodies render on one `/projects/` page. To keep heading IDs
  unique across bodies, each project body is rendered with heading prefix
  `project-<slug>--` (e.g. `project-real--overview`). The project card itself
  uses `id="project-<slug>"` and `aria-labelledby="project-<slug>-title"`.
  In-body fragment links must use the prefixed ID.

### Pages

`content/pages/about.md` has `title`, optional `description` (same fallback as
posts), optional `updated`, and a Markdown body. The page's H1 is the
frontmatter title. Home identity copy, email, organization, and profile links
live in `site.yml`, keeping personal identity configuration in one place.

## URL scheme and base path

`base_url` in `site.yml` (override with `BLOG_BASE_URL` or `--base-url`) is
normalized to an absolute URL with a trailing slash. Its path becomes the
site's base path, e.g. `https://user.github.io/repo/` → `/repo/`. All internal
links, asset URLs, and rewritten Markdown root-relative links include that base
path, so the same output works at a domain root or a project subpath.

| Page | Output file | Public URL (relative to base) |
| --- | --- | --- |
| Home | `index.html` | `` |
| Blog page 1 | `blog/index.html` | `blog/` |
| Blog page N | `blog/page/N/index.html` | `blog/page/N/` |
| Article | `blog/<slug>/index.html` | `blog/<slug>/` |
| Projects | `projects/index.html` | `projects/` |
| About | `about/index.html` | `about/` |
| Not found | `404.html` | `404.html` |
| RSS 2.0 | `rss.xml` | `rss.xml` |
| Sitemap | `sitemap.xml` | `sitemap.xml` |
| Robots | `robots.txt` | `robots.txt` |
| Assets | `assets/*` (includes generated `assets/chroma.css`) | `assets/*` |
| Host headers | `_headers` (Cloudflare Pages / Netlify convention; not served by GitHub Pages) | — |

Pagination shows `posts_per_page` articles per page (default 10); page 1 is the
canonical blog index. Articles link to newer/older articles based on the same
publication ordering. The Blog page uses an `<ol>` newest-first with a tag
cloud (frequency-ordered) and an empty state with recent-post suggestions when
nothing is published.

## SEO, feeds, and structured data

- Every indexable page has a unique `<title>`, meta description, canonical
  URL, Open Graph metadata (`og:site_name`, `og:type`, `og:title`,
  `og:description`, `og:url`, `og:image`, `og:image:alt`), Twitter card
  metadata, and a `<link rel="alternate" type="application/rss+xml">`.
  Article pages add `article:published_time`, `article:modified_time`, and
  `article:tag`.
- JSON-LD is emitted as a single block per page from `encoding/json` output
  (with HTML-significant characters escaped) and validated by the verifier:
  - Home: `WebSite`
  - Blog index pages: `Blog`
  - Article: `BlogPosting` with headline, description, dates, author,
    publisher, `mainEntityOfPage`, keywords, optional image
  - Projects: `CollectionPage`
  - About: `AboutPage` with a `Person` `mainEntity` (name, job title, email
    when configured, `worksFor` organization when configured, GitHub profile
    URL)
  - 404: none (and `noindex`, no canonical)
- `rss.xml` is RSS 2.0 with channel title, link, description, `lastBuildDate`,
  an `atom:link rel="self"`, and one item per published post (GUID = permalink,
  RFC 1123 pubDate). Drafts never appear.
- `sitemap.xml` lists every indexable generated page with canonical URL and
  `lastmod` (post `updated` or `date`, About `updated`, build date for other
  pages) and never lists 404 or drafts. `robots.txt` carries `User-agent: *`,
  `Allow: /`, and a `Sitemap:` line.

## Markdown rendering and security policy

- Goldmark is used with tables, strikethrough, task lists, linkify, footnotes,
  and automatic heading IDs. Raw HTML in Markdown is **not** trusted:
  `html.WithUnsafe()` is never enabled, so raw HTML is replaced by Goldmark's
  inert `<!-- raw HTML omitted -->` placeholder rather than executed. Authors
  use Markdown syntax only.
- Link and image destinations are checked; only relative references and the
  `http`, `https`, `mailto`, and `tel` schemes are emitted. Everything else
  (`javascript:`, `vbscript:`, `file:`, `data:`, including obfuscated forms
  with embedded whitespace) is dropped.
- External links get `rel="noopener noreferrer"`. Generated pages never use
  `target="_blank"` or any `target` attribute.
- Images render with `loading="lazy" decoding="async"` and the alt text from
  Markdown (`![alt](src)`); the verifier rejects any generated `<img>` without
  an `alt` attribute. Article hero covers use `alt=""` because the title and
  description sit adjacent. Project covers use `cover_alt` (or a generated
  `Preview image for <title>` fallback), and the portrait `<picture>` elements
  use owner-supplied descriptive alt text. Project concept illustrations carry
  a visible "Concept preview" label, not just alt text.
- Every Markdown heading receives a stable ID from Goldmark's auto-heading-ID
  parser plus a focusable `#` anchor link with an accessible label. The TOC is
  collected from the same AST/IDs (h2–h4) and is displayed on articles with at
  least three entries: a sticky desktop sidebar and a collapsible mobile
  disclosure.
- Fenced and indented code blocks are highlighted by Chroma at build time
  using a custom dark style. Class-based CSS is generated into
  `assets/chroma.css` from that same style, so token classes and colors cannot
  drift apart. Each block is wrapped in `.code-wrap` with a language label, a
  copy button (`hidden` until JavaScript reveals it), and a keyboard-focusable
  `<pre tabindex="0">`. Unknown or empty languages fall back to plain text.
- Markdown tables are wrapped in `<div class="table-wrap" tabindex="0">` so
  wide tables scroll horizontally and are reachable by keyboard.
- Root-relative links/images inside Markdown are prefixed with the configured
  base path. Relative and external URLs are left to the browser/link checker.
- Article, project, and page bodies must not contain level-1 headings or
  setext `===` headings; the template owns the single `<h1>` per page. Content
  validation reports a clear error for `# Heading` in bodies.

## Accessibility and progressive enhancement

- Dark theme using deep ink and a warm off-white with a single coral accent
  (`#ff7a4d`); WCAG AA text contrast; local font stacks (Inter, JetBrains
  Mono, Vazirmatn, system fallbacks) with no remote font requests.
  Focus-visible outlines are preserved and the skip link appears immediately
  on keyboard focus (no transition delay). `prefers-reduced-motion` disables
  animations, smooth scrolling, transitions, and scroll reveals.
- Semantic landmarks: one `<header>`, one `<main id="main" tabindex="-1">`, one
  `<footer>`, labelled navigation (`Primary`, `Breadcrumb`, `Table of
  contents`, `More articles`, `Blog pages`), and a single `<h1>` per page.
- The header navigation is a horizontal menu on desktop. The menu button ships
  `hidden`; `app.js` adds a root `js` class, unhides it, and toggles an
  accessible `aria-expanded`/`aria-controls` mobile panel (closing on link
  click, Escape, or resize to desktop). Without JavaScript the navigation
  wraps visibly instead of hiding.
- Portrait images use responsive `<picture>`/`srcset`/`sizes` with WebP
  candidates and JPG fallbacks, explicit dimensions to prevent layout shift,
  and descriptive alt text. Below-the-fold portraits and project previews are
  lazy-loaded; the hero portrait is high priority.
- Articles include a native `<progress class="reading-progress">` inside
  `<main>` (labelled "Reading progress"); the script updates its value on
  scroll.
- Tag lists inside paragraphs use `role="list"` / `role="listitem"` so an
  accessible name is permitted; the Blog tag cloud is a labelled group with
  decorative separators hidden from assistive technology and counts rendered
  as visually hidden "(N articles)" text.
- `static/assets/app.js` is a small deferred progressive-enhancement script:
  it powers the mobile navigation toggle, reveals sections gently via
  IntersectionObserver (skipped when reduced motion is requested or the API is
  unavailable), enables copy buttons (clipboard write with keyboard support
  and a visually hidden `role="status"` live region inside `<main>` that
  announces "Code copied to clipboard." and resets the button label), and
  updates the reading-progress bar. With JavaScript disabled the site remains
  fully readable, copy buttons stay hidden, and code blocks remain selectable.
- No third-party scripts, analytics, trackers, or remote assets are emitted.

## Build, validation, and reliability

- Every `build` runs content validation, renders into a sibling temporary
  staging directory, runs `VerifyOutput`, and only then swaps the result into
  the configured output directory. A failed build leaves the previous output
  intact. The staging directory is created `0755` before the swap and written
  files are `0644`.
- `validate` runs the identical content and full-output verification against a
  temporary directory and never writes or deletes the configured output
  directory.
- Output/configuration path guards: the output directory must be a clean
  relative path strictly inside the project root; absolute paths, `..`, `.`,
  backslashes, reserved top-level names (`cmd`, `content`, `docs`, `internal`,
  `static`, `templates`, `node_modules`, `.git`, `.github`, `go.mod`,
  `go.sum`, `site.yml`, `README.md`, `LICENSE`), and any dot-prefixed
  top-level directory are rejected. It must not overlap `content_dir`,
  contain the project root, or be a symlink/non-directory; existing output
  files that are not regular files are rejected. `content_dir` and
  `output_dir` must be clean relative directories inside the project root;
  `-config` may be relative to the project root or absolute. Local covers
  must exist under `static/`.
- `VerifyOutput` is a production gate, not a formality. It checks:
  - **Required artifacts** exist: pages, `404.html`, `rss.xml`, `sitemap.xml`,
    `robots.txt`, `_headers`, and all assets including generated
    `assets/chroma.css`. Non-regular files (e.g. symlinks) are rejected.
  - **Draft exclusion**: no draft page file exists and no public output file
    contains `blog/<draft-slug>/`.
  - **Per-page metadata and structure**: `lang`, charset, responsive viewport,
    exactly one non-empty `<title>`, unique titles, exactly one non-empty meta
    description, unique descriptions, expected canonical URL, unique
    canonicals, `og:site_name`, `og:type`, `og:url` equal to canonical,
    `og:title` equal to `<title>`, `og:description` equal to the meta
    description, absolute `http(s)` `og:image`, `og:image:alt`, complete
    Twitter card metadata, exactly one `<main>` with `id="main"`, and exactly
    one `<h1>`.
  - **404 page**: must be `noindex`, must not declare a canonical URL, must not
    include JSON-LD, and must not appear in the sitemap. Indexable pages must
    not be `noindex`.
  - **Unique element IDs** within each page.
  - **Structured data**: exactly one JSON-LD block with the expected type per
    page; valid JSON; `@context`, required name/headline and description;
    `BlogPosting` URL/`mainEntityOfPage` equal to canonical, author, RFC 3339
    dates; `AboutPage`/`Blog`/`CollectionPage` checks.
  - **Links and assets**: every `href`/`src` resolves to a generated file,
    directory index, or existing fragment within the base path; no path
    escapes the output; external direct article links resolve to published
    article pages; external http(s) anchors must carry `rel` containing
    `noopener` and no link may have a `target` attribute; third-party
    `<script>` sources are rejected; `javascript:`, `data:` (for links), and
    other disallowed schemes are rejected.
  - **HTML policy**: inline `on*` event handler attributes, `style`
    attributes, empty `id` attributes, `<a>` without `href`, `<img>` without
    `src`/`alt`, and `<iframe>`, `<object>`, `<embed>`, or `<form>` elements
    are rejected.
  - **Feeds**: `rss.xml` is well-formed RSS 2.0 with channel title,
    description, link, valid RFC 1123 `lastBuildDate`, correct
    `atom:link rel="self"`, and every published article present with matching
    link, GUID, and pubDate; `sitemap.xml` is well-formed, every loc is inside
    the configured base URL and corresponds to a generated indexable page,
    every indexable page is listed once, and `lastmod` is `YYYY-MM-DD`;
    `robots.txt` includes `User-agent` and the `Sitemap:` line; `_headers`
    carries a same-origin Content-Security-Policy.
- The local preview server (`blog serve`) binds `127.0.0.1:8080` by default,
  builds into a temp directory using `http://<host>:<port>/` as its base URL,
  and supports only `GET` and `HEAD` (other methods get `405` with
  `Allow: GET, HEAD`). It sets a strict CSP (`default-src 'self'; script-src
  'self'; style-src 'self'; img-src 'self' data: https:; font-src 'self';
  connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'none';
  frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`,
  `Cross-Origin-Opener-Policy`, and `Cache-Control: no-store`. It never lists
  directories, rejects path traversal, redirects extension-less directory URLs
  with `301`, serves the custom 404 page with status `404`, handles range
  requests, enforces read/header timeouts, and shuts down gracefully. It is a
  development convenience, not deployed.

## Testing

- `internal/config/config_test.go` — defaults, YAML strictness, base URL
  normalization/validation, identity/social/e-mail validation, numeric bounds,
  environment override.
- `internal/content/content_test.go` — frontmatter splitting, date/slug/tag/
  cover validation, duplicate detection including drafts, ordering, headings,
  reading time, projects, pages, fallbacks.
- `internal/render/render_test.go` — Markdown features, raw-HTML omission,
  dangerous URL neutralization, heading anchors/TOC, code blocks, tables,
  external links, base-path rewriting, project heading prefix, inline mode.
- `internal/build/build_test.go` — full fixture site across all pages, drafts
  excluded everywhere, base URL overrides, empty states, pagination boundary,
  output-directory guards, local/external/traversal covers, JSON-LD escaping,
  determinism, permissions (`0755`/`0644`), failed-build preservation of prior
  output, `Validate` leaving output untouched.
- `internal/build/verify_test.go` — a clean build passes, and each verifier
  gate is exercised with targeted defect mutations (plus multi-issue
  aggregation).
- `internal/build/serve_test.go` — routes, content types, security headers,
  `HEAD`, redirects, custom 404, no listings/traversal, `405` handling,
  preview base URL derivation, range requests.

### Local verification snapshot (2026-12-21)

Measured before the editorial redesign and project-showcase update (4 projects
at the time), on the development machine (Linux, Go 1.26.8) against
`blog serve` at `http://127.0.0.1:8099/` (preview server with its CSP/security
headers). Kept as a historical baseline.

- `gofmt -l .` empty; `go mod tidy` clean; `go vet ./...` clean;
  `go test -race ./...` all packages passing; `blog validate` passing;
  `blog build` produced 10 pages (5 published posts, 0 drafts, 4 projects).
- Playwright (headless Chrome) across 10 pages × 5 viewport widths (320, 375,
  768, 1024, 1440 px): **0 horizontal-overflow failures** (50 checks).
- axe-core 4.14.1 (WCAG 2.0/2.1/2.2 A/AA + best-practice tags) on 10 pages at
  375 px and 1440 px: **0 violations** (20 runs). The only
  incomplete/manual-review items are non-text separator/arrow glyphs flagged
  by the contrast heuristic.
- Interactions verified on the published Profiling article: skip link visible
  on first Tab and moves focus to `<main id="main">`; keyboard copy changes
  label and announces via live region; TOC links resolve to existing heading
  IDs; reading progress updates from 0 to 100 on scroll; mobile TOC disclosure
  and copy buttons usable; page remains readable with JavaScript disabled;
  `prefers-reduced-motion` yields instant scrolling and effectively zero
  transition duration.
- Lighthouse 13.9.1 (default mobile preset, simulated throttling) on all nine
  indexable pages (Home, Blog, five articles, Projects, About): **Performance
  100, Accessibility 100, Best Practices 100, SEO 100** on every page; LCP
  1.1–1.4 s, FCP 1.1–1.4 s, TBT 0 ms, CLS 0, Speed Index 1.1–1.4 s. These
  localhost scores are a snapshot and vary with hardware/network. The 404 page
  is intentionally excluded (it is `noindex` with no canonical URL).
- These browser/Lighthouse tools were installed only under `/tmp` for
  auditing; they are not project dependencies or part of CI.
- GitHub Actions: the `CI` workflow passed on commit `cf5a1dc` (run
  `50686172377`: formatting, tidy check, vet, race tests, validate, build,
  and generator build). GitHub Pages was enabled with **Source: GitHub
  Actions**, and the `Deploy to GitHub Pages` workflow succeeded (run
  `50752547579`), publishing the live site; spot checks on the deployed site
  returned HTTP 200 for the home page, Blog, RSS feed, and sitemap, and HTTP
  404 for a missing path.

### Editorial redesign (2026-12-29)

The portfolio was redesigned into an editorial developer showcase while keeping
the static generator, content pipeline, SEO, verification, and hosting model:

- **Visual system** — deep ink background (`#0b0d10`) with elevated surfaces,
  warm off-white ink, one coral accent (`#ff7a4d`), oversized tight display
  type, mono metadata labels, restrained borders, and no external fonts or
  assets. The layout is asymmetric rather than a uniform card grid: a
  portrait-led hero, a 12-column project mosaic, a numbered two-column focus
  list, editorial article rows, and a contact panel.
- **Navigation** — sticky header with an `M` mark and `moh4mmad.dev` wordmark,
  Home/Projects/Blog/About/GitHub links, current-page indicators, and an
  accessible mobile menu that enhances progressively. Footer includes contact,
  navigation, and social links.
- **Portfolio showcase** — `go-personal-blog` was removed from
  `content/projects/`; MiniBank, FindIt, UniFlow, Sarmiz, and snaplink remain.
  Projects gained `category` and `cover_alt`; the Home mosaic shows
  `home_projects` (default 4) with featured projects preferred. Project covers
  are original HTML/CSS/SVG concept illustrations rendered to 1440×900 WebP
  and labelled as concept previews.
- **Personal photography** — two owner-supplied portraits are used in the Home
  hero and About page as optimized WebP `srcset` sets with JPG fallbacks,
  explicit dimensions, priority/lazy loading as appropriate, and descriptive
  alt text.
- **Other pages** — Projects uses a case-note layout with stack tags, link
  buttons, cover, and Markdown body; Blog keeps its tag cloud, pagination, and
  empty state in the new visual language; About pairs a sticky portrait/links
  column with the Markdown body; article pages retain breadcrumbs, TOC,
  reading progress, and post navigation; the 404 page uses an outlined
  oversized code treatment.
- **Brand assets** — new coral `M` favicon (SVG + 32px PNG), 180px Apple touch
  icon, and 1200×630 social card.

### Local verification snapshot (2026-12-29)

Measured on the development machine (Linux, Go 1.26.8) after the redesign:

- `gofmt -l .` empty; `go mod tidy` clean; `go vet ./...` clean;
  `go test -race ./...` all packages passing; `blog validate` passing;
  `blog build` produced 10 pages (5 published posts, 0 drafts, 5 projects).
- Headless Chrome (CDP) audit across Home, Projects, Blog, About, two article
  pages (with and without TOC), and 404 at 320, 390, 768, 1024, and 1440 px:
  **0 horizontal-overflow failures, 0 console/JS/network errors, 0 broken
  images** once each lazy image was scrolled into view and allowed to load.
- Mobile navigation verified at 390 px: menu button visible after JS loads,
  closed panel hidden, opens with `aria-expanded="true"`, closes on Escape and
  on link click, and resets on resize; desktop menu toggle hidden at 1440 px.
  With JavaScript disabled, the menu button stays hidden, navigation is
  visible, reveal sections are fully visible, and copy buttons stay hidden.
- `prefers-reduced-motion: reduce` verified: reveal sections report
  `opacity: 1` immediately and `scroll-behavior` is `auto`.
- No axe-core or Lighthouse run was repeated for this redesign pass; the
  2026-12-21 snapshot above reflects the pre-redesign audit.

## Hosting and CI/CD

### Recommended: GitHub Pages via GitHub Actions

- `.github/workflows/ci.yml` runs on pushes to `main`, pull requests, and
  manual dispatch: `gofmt` check, `go mod tidy` cleanliness check (`git diff
  --exit-code -- go.mod go.sum`), `go vet`, `go test -race`, content
  validation, production build, and binary build with `-trimpath`. Workflow
  and job permissions: `contents: read` only; checkout uses
  `persist-credentials: false`.
- `.github/workflows/deploy.yml` runs on pushes to `main` and manual dispatch
  with a `pages` concurrency group and `cancel-in-progress: false`:
  - The `build` job (`contents: read`, `pages: read`) runs `gofmt`, vet, race
    tests, `actions/configure-pages`, validation and build with
    `BLOG_BASE_URL` set to the repository variable when defined or otherwise
    `format('{0}/', steps.pages.outputs.base_url)`, then uploads `public/`
    with `actions/upload-pages-artifact`.
  - The separate `deploy` job (`needs: build`; `pages: write`,
    `id-token: write`; environment `github-pages`) publishes the artifact with
    `actions/deploy-pages` through GitHub's OIDC-based Pages deployment. No
    long-lived credentials are stored.
- All third-party Actions are pinned to full commit SHAs with the release tag
  in a trailing comment: `checkout` v7.0.1, `setup-go` v7.1.0,
  `configure-pages` v6.0.0, `upload-pages-artifact` v5.0.1, `deploy-pages`
  v5.0.1.
- **Manual setup is required once:** in repository Settings → Pages →
  Build and deployment, set the source to **GitHub Actions**. If Pages is not
  enabled, `actions/configure-pages` fails and the deployment is skipped;
  enable it and rerun the workflow. The workflows do not and cannot change
  repository settings themselves.
- The default `base_url` in `site.yml` is the current GitHub Pages project-site
  URL (`https://moh4mmadnsz.github.io/go-personal-blog/`) until the repository
  is renamed or a custom domain is connected. When renaming the repository,
  update `base_url` and `repo_url` in `site.yml` (or set the `BLOG_BASE_URL`
  repository variable, which takes precedence over the `configure-pages`
  output and is normalized to a trailing slash) and configure the custom
  domain in Pages settings if applicable. Steps are also in the README.

### Alternatives (same build output)

- **Cloudflare Pages:** build command `go run ./cmd/blog build`, output
  directory `public`, environment `BLOG_BASE_URL`. Free tier has generous
  static requests/bandwidth; `_headers` from the build is honored.
- **Netlify:** build command `go run ./cmd/blog build`, publish directory
  `public`, environment `BLOG_BASE_URL`; `_headers` is honored.
- Both avoid GitHub Pages' limits (public repository requirement, 1 GB site,
  100 GB/month soft bandwidth, 10 builds/hour soft limit) at the cost of
  provider-specific setup and their own free-tier limits. GitHub Pages remains
  the default because the source already lives on GitHub and needs no extra
  account or secret.

### Notes and limits

- GitHub Pages serves static files only; it does not apply custom response
  headers such as CSP. The generated `_headers` file targets Cloudflare
  Pages/Netlify. No analytics or third-party scripts are included.
- `robots.txt` is generated at the site base, which matches root-domain custom
  domains and user sites; for project-subpath Pages sites, crawlers use the
  sitemap/Google Search Console because `robots.txt` is only read at the
  origin root. This is a hosting constraint, not a generator bug.
- No database, admin panel, authentication, comments, search, or analytics are
  part of the architecture. The content is the Git repository itself.
- Draft preview is intentionally the same as publishing: switch
  `draft: false` temporarily to preview, or add the post and leave it
  published. `blog serve` excludes drafts just like production.
- Deployment through the included workflows succeeded to GitHub Pages after
  Pages was enabled once in the repository settings (Source: GitHub Actions).
  A fork or newly created repository needs that same one-time owner step;
  the workflows never change repository settings themselves.

## Assumptions recorded

- The site is English (`language: en`) and dates are UTC calendar dates.
- Reading time is prose-only at 200 words per minute by default.
- A TOC is shown for articles with at least three h2–h4 headings.
- Identity copy is provided by the site owner: display name **Moh4mmad**,
  role **DevOps Engineer and Junior Backend Developer** at **Tecso-Dev**,
  public email `nasirzadehmohammad180@gmail.com`, and GitHub profile
  `https://github.com/Moh4mmadNSZ`. Repository URL
  `https://github.com/Moh4mmadNSZ/go-personal-blog`. No other personal history
  or location is asserted.
- The five projects (`minibank.md`, `findit.md`, `uniflow.md`, `sarmiz.md`,
  `snaplink.md`) describe real public GitHub repositories, using only details
  verified from those repositories and their documentation. Sarmiz is an
  in-progress Tecso product and its entry states that clearly. MiniBank's demo
  link points to its explicit demo-mode GitHub Pages build. The generator's
  own repository is not listed as a portfolio project. No sample project
  entries remain, so the Projects page sample notice is not rendered.
- Project visuals are original concept illustrations rendered from hand-written
  HTML/CSS/SVG mockups, stored as 1440×900 WebP files under
  `static/assets/projects/`, and labelled as concept previews rather than
  screenshots. The Home and About portraits are the owner-supplied personal
  photographs, resized/encoded into responsive WebP sets with JPG fallbacks;
  no generated replacement or invented personal history is used.
- The site brand is `moh4mmad.dev` and the Go module is `moh4mmad.dev`; the
  live URL and repository URL remain on the existing GitHub repo path until
  the owner renames the remote repository or configures a custom domain.
- All five articles are published and no draft remains;
  `content/posts/profiling-go-http-services.md` was published by setting
  `draft: false`. Draft support is still implemented, documented, and covered
  by tests.
- Builds are deterministic for a given commit, configuration, and base URL;
  only the footer copyright year uses the build year.

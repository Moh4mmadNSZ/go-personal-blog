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
| Performance / CWV | Pre-rendered HTML, tiny CSS, ~2 KB JS, no API calls | Warm server or CDN cache required; extra network hops | Pre-rendered HTML |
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
| `cmd/blog` | CLI with `validate`, `build`, and local `serve` subcommands. |
| `internal/config` | Load and validate `site.yml`; normalize `base_url`; environment override. Derived absolute and site-relative URL helpers. |
| `internal/content` | Parse frontmatter (`KnownFields`), validate metadata, generate/validate slugs, detect duplicates across all posts, exclude drafts, sort posts, compute reading time, load projects and pages. |
| `internal/render` | Render trusted-out Markdown to safe HTML: raw HTML escaped, dangerous URLs neutralized, heading IDs + anchor links, TOC (h2–h4), code highlighting with copy markup, table wrapper, root-relative link rewriting for subpath hosting. |
| `internal/build` | Build the in-memory site model, render every page with `html/template`, write feeds and metadata, copy assets, verify the generated tree, and publish atomically. |
| `templates/` | Embedded semantic HTML templates with a shared head/header/footer. |
| `static/assets/` | Embedded CSS, small vanilla JS, favicon files, and the default social card image. Copied to `/assets/` in output. |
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

- Required: `title`, `date` (`YYYY-MM-DD`, interpreted as a UTC calendar date).
- Optional: `description` (falls back to the first prose paragraph, capped at
  160 characters), `updated` (`YYYY-MM-DD`, must not precede `date`), `slug`
  (defaults to a slugified title; must match `^[a-z0-9]+(-[a-z0-9]+)*$`),
  `tags`, `draft` (default `false`), `cover` (absolute URL or site asset path),
  `author` (defaults to the site author).
- Slug uniqueness is enforced across **all** posts, including drafts, so a
  draft can never collide with a published URL later.
- Drafts are validated (metadata, body rules) but excluded from every public
  artifact: pages, listings, pagination, previous/next links, RSS, sitemap, and
  verification scans for their URLs.
- Posts sort by `date` descending, then `slug` ascending for determinism.
- Dates are date-only calendar values in UTC. RSS uses
  `date T00:00:00Z`; display dates and sitemap `lastmod` use the same UTC date.
- Reading time is computed at build time from prose words excluding fenced or
  indented code, rounded up, minimum 1 minute, at `words_per_minute`
  (default 200, documented assumption). The estimate is intentionally simple
  and deterministic.

### Projects

- Required: `title`, `description`, `stack` (non-empty list), and at least one
  of `repo` or `demo` (absolute `http(s)` URLs).
- Optional: `featured` (used for home selection), `order` (ascending, then
  title), `cover` (absolute URL or site asset path), `sample` (marks example
  entries visibly as examples and triggers a notice on the Projects page).
- The project body is rendered Markdown. Entries are content files; there is
  no separate portfolio data store.

### Pages

`content/pages/about.md` has `title`, optional `description` (same fallback as
posts), optional `updated`, and a Markdown body. Home identity copy lives in
`site.yml`, keeping all personal identity and profile configuration in one
place. There is no second copy of the same facts.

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
| Assets | `assets/*` | `assets/*` |

Pagination shows `posts_per_page` articles per page (default 10); page 1 is the
canonical blog index. Articles link to newer/older articles based on the same
publication ordering.

## Markdown rendering and security policy

- Goldmark is used with tables, strikethrough, task lists, linkify, footnotes,
  and automatic heading IDs. Raw HTML in Markdown is **not** trusted:
  `html.WithUnsafe()` is never enabled, so raw HTML is omitted/escaped rather
  than executed. Authors can use Markdown syntax only.
- Link and image destinations are checked; dangerous URLs
  (`javascript:`, `vbscript:`, `file:`, non-image `data:`) are not emitted as
  attributes. External links get `rel="noopener noreferrer"`; images render
  with `loading="lazy" decoding="async"` and alt text from Markdown.
- Every Markdown heading receives a stable ID and a keyboard-focusable anchor
  link. The TOC is generated from the same AST/IDs (h2–h4), and is displayed
  when an article has at least three such headings.
- Fenced code blocks are highlighted by Chroma at build time using a custom
  dark style. Highlighting CSS is generated into `assets/chroma.css` from that
  same style, so token classes and colors cannot drift apart. Unknown languages
  fall back to plain text.
- Root-relative links/images inside Markdown are prefixed with the configured
  base path. Relative and external URLs are left to the browser/link checker.
- Article, project, and page bodies must not contain level-1 headings; the
  template owns the single `<h1>` per page. Content validation reports a clear
  error for `# Heading` in bodies.

## Build, validation, and reliability

- Every `build` runs content validation, renders into a sibling temporary
  directory, runs `VerifyOutput`, and only then swaps the result into the
  configured output directory. A failed build leaves the previous output
  intact.
- `VerifyOutput` is a production gate, not a formality. It checks required
  files, unique non-empty titles, canonical URLs, meta descriptions, single
  `<h1>`/`<main>` presence, unique element IDs, internal links and fragments
  against the generated files, required structured data, RSS and sitemap
  well-formedness and URL coverage, robots.txt, and the absence of draft URLs
  from every artifact.
- Output/configuration paths are validated as relative paths without `..`; the
  builder refuses to target the project root, the filesystem root, the content
  directory, or a path outside it.
- The local preview server binds `127.0.0.1` by default, supports only `GET`
  and `HEAD`, sends security headers, prevents directory listings, serves a
  custom 404 page, enforces timeouts, and shuts down gracefully. It is a
  development convenience, not deployed.

## Hosting and CI/CD

### Recommended: GitHub Pages via GitHub Actions

- `.github/workflows/ci.yml` runs on pushes and pull requests: `gofmt` check,
  `go vet`, `go test -race`, content validation, production build, and binary
  build. Permissions: `contents: read`.
- `.github/workflows/deploy.yml` runs on pushes to `main` and manual dispatch:
  a build job runs the same checks and builds with the base URL from
  `actions/configure-pages` (overridable with repository variable
  `BLOG_BASE_URL`), uploads the Pages artifact, and a separate deploy job with
  `pages: write` and `id-token: write` publishes it through GitHub's OIDC-based
  Pages deployment. No long-lived credentials are stored.
- **Manual setup is required once:** in repository Settings → Pages, set the
  source to **GitHub Actions**. Custom domains are configured there. If Pages
  is not enabled, `actions/configure-pages` fails; enable it and rerun the
  workflow. The default `base_url` in `site.yml` is the project-site URL for
  the current repository; update it or set the `BLOG_BASE_URL` repository
  variable when renaming the repository or adding a custom domain.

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
- Draft preview is intentionally the same as publishing: remove/switch
  `draft: false` or use `serve`, which builds the local site (drafts stay
  excluded unless edited to be non-draft). There is no separate draft preview
  mode in the initial scope.

## Assumptions recorded

- The site is English (`language: en`) and dates are UTC calendar dates.
- Reading time is prose-only at 200 words per minute by default.
- A TOC is shown for articles with at least three h2–h4 headings.
- Sample projects and articles are clearly labelled; the About page and
  identity copy use only information present in the repository (Computer
  Engineering student, learning Go backend development, GitHub profile) and
  configurable placeholders where facts are not known.
- Builds are deterministic for a given commit, configuration, and base URL;
  only the footer copyright year uses the build year.

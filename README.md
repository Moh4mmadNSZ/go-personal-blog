# moh4mmad.dev

Personal developer portfolio and blog of **Moh4mmad**, built as a small,
purpose-written Go static site generator. Articles, projects, and the About
page are Markdown files in Git; `blog build` turns them into a complete static
site in `public/`. There is no database, no admin panel, no authentication, no
runtime server, and no third-party script, remote font, or analytics request.

Public site (current repository path until the GitHub repository is renamed):
<https://moh4mmadnsz.github.io/go-personal-blog/>

## What is included

- **Pages** — an editorial Home page with a portrait-led hero, selected
  project mosaic, technical focus, recent writing, and contact panel; a
  paginated Blog index; article pages with table of contents, syntax
  highlighting, copy-code buttons, and reading progress; a Projects case-study
  page; About with a second portrait; and a custom 404 page.
- **Content pipeline** — strict YAML frontmatter validation, duplicate-slug
  detection across published posts and drafts, draft exclusion from every
  public artifact, reading-time estimates, and explicit failure on malformed
  input.
- **Safe Markdown** — Goldmark rendering with tables, task lists, footnotes,
  strikethrough, and linkify. Raw HTML is never trusted (it is rendered inert
  as text); unsafe URL schemes are dropped; external links get
  `rel="noopener noreferrer"`.
- **SEO and feeds** — unique titles and descriptions, canonical URLs,
  Open Graph and Twitter card metadata, a generated social card, `BlogPosting`
  and related JSON-LD, RSS 2.0, `sitemap.xml`, and `robots.txt`.
- **Accessibility** — semantic landmarks, visible keyboard focus, a skip link,
  a mobile navigation toggle that stays hidden without JavaScript,
  reduced-motion support, accessible copy-code announcements, responsive
  images with meaningful alt text, and WCAG AA contrast in a dark theme.
- **Performance** — pre-rendered HTML, local font stacks with no remote
  requests, one hand-written stylesheet, generated syntax-highlighting CSS,
  small progressive-enhancement JavaScript (about 6 KB), WebP portraits and
  project concept previews with fallbacks.
- **Verification gate** — every build renders into a temporary directory and
  runs a verifier over the generated HTML, feeds, links, fragments, metadata,
  JSON-LD, and draft exclusion before atomically replacing `public/`.
- **CI/CD** — read-only checks on pushes and pull requests, plus a
  least-privilege GitHub Pages deployment workflow using pinned Actions.
- **Project showcase** — MiniBank (with an explicit demo-mode link), FindIt,
  UniFlow, Sarmiz (in progress), and snaplink. Each has an original concept
  preview illustration labelled as such, not a screenshot. The generator's own
  repository is no longer listed as a portfolio project.

## Requirements

- Go **1.22 or newer** (the module targets `go 1.22`; development and CI use a
  current Go release from `go.mod`).
- No Node.js, npm, or other toolchain is required to build or preview the site.

## Quick start

```sh
# 1. Validate content and a full temporary build without touching public/
go run ./cmd/blog validate

# 2. Generate the site into public/
go run ./cmd/blog build

# 3. Preview locally at http://127.0.0.1:8080/ (rebuilds in a temp directory)
go run ./cmd/blog serve
```

`public/` is git-ignored; it is a build artifact and is never committed.

## CLI reference

```text
go run ./cmd/blog <command> [flags]

Commands:
  build      Validate content and generate the site into the output directory
  validate   Validate content and the generated output without writing public/
  serve      Build a local preview and serve it on 127.0.0.1:8080
```

| Flag | Commands | Meaning |
| --- | --- | --- |
| `-config PATH` | build, validate, serve | Path to `site.yml` (default `./site.yml`). |
| `-out DIR` | build, validate, serve | Override `output_dir`. Must be a clean relative path inside the project root. |
| `-base-url URL` | build, validate, serve | Override `base_url` (absolute `http(s)` URL). Takes precedence over `BLOG_BASE_URL`. |
| `-addr HOST:PORT` | serve | Listen address for the local preview (default `127.0.0.1:8080`). |

Environment variable **`BLOG_BASE_URL`** overrides `base_url` from `site.yml`
when `-base-url` is not given. Flag precedence is
`-base-url` > `BLOG_BASE_URL` > `site.yml`.

Exit codes: `0` success, `1` build/validation/runtime failure, `2` usage
error. Run `go run ./cmd/blog help` or `go run ./cmd/blog <command> -h` for
built-in usage.

`serve` binds to loopback by default, builds into a temporary directory with
`http://<host>:<port>/` as the base URL, supports only `GET` and `HEAD`, sends
security headers (CSP, `nosniff`, frame denial, no-store, and more), returns
redirects for extension-less directory URLs, serves a custom 404 page, and
never lists directories. It is for local preview only and is not deployed.

## Configuration

Site-wide settings live in [`site.yml`](site.yml): title, description,
`base_url`, author, role, tagline, intro copy, email, organization, repository
URL, optional Twitter handle, language, social links, the Technical Focus
list (`focus`), reading speed, pagination, home-page post and project counts,
content directory, and output directory. Unknown keys are rejected. See
[`docs/authoring.md`](docs/authoring.md) for every field and default.

The site is branded **moh4mmad.dev**. `base_url` intentionally remains
`https://moh4mmadnsz.github.io/go-personal-blog/` until the GitHub repository
is actually renamed or a custom domain is connected; every internal link,
asset URL, canonical, and feed URL follows that setting. The Go module is
already `moh4mmad.dev`.

### Renaming the GitHub repository or connecting `moh4mmad.dev`

1. Rename the repository on GitHub (for example to `moh4mmad.dev`), or add the
   custom domain in **Settings → Pages**.
2. Update `base_url` and `repo_url` in `site.yml` to the new public URL, or set
   the **`BLOG_BASE_URL`** repository variable in GitHub Actions so deployments
   override `base_url` without another commit.
3. If using a custom domain, configure DNS as GitHub Pages documents and set
   the custom domain in **Settings → Pages**.
4. Re-run `go run ./cmd/blog validate` and the deploy workflow.

## Writing content

```text
content/
  posts/<file>.md       # articles (draft: true keeps one out of the published site)
  projects/<file>.md    # portfolio entries (sample: true marks template examples)
  pages/about.md        # About page metadata and body
static/assets/
  photos/               # optimized hero and About portraits (WebP srcsets + JPG fallback)
  projects/             # original project concept previews (WebP)
```

Articles and projects need YAML frontmatter; mistakes fail validation with a
message naming the file and field. Drafts are still validated and still take
part in duplicate-slug detection, but they are excluded from pages, listings,
pagination, prev/next links, RSS, the sitemap, and every other public file.

See **[`docs/authoring.md`](docs/authoring.md)** for frontmatter reference,
Markdown support, heading and anchor rules, previewing, and common validation
errors.

## Testing and local checks

```sh
gofmt -l .                 # should print nothing
go vet ./...
go test ./...
go test -race ./...
go run ./cmd/blog validate
go run ./cmd/blog build
```

Test suites cover configuration validation, content loading and frontmatter
rules, Markdown rendering and sanitisation, the full site builder (including
drafts, pagination, base URLs, output-directory guards, and atomic publishing),
the output verifier (every gate exercised with defective mutations), and the
preview HTTP server.

## Hosting

### GitHub Pages (default, automated)

Two workflows are included:

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on pushes to
  `main`, on pull requests, and on manual dispatch: `gofmt` check, `go.mod` /
  `go.sum` tidiness, `go vet`, `go test -race`, content validation,
  production build, and generator binary build. It has `contents: read` only.
- [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml) runs on
  pushes to `main` and manual dispatch. A build job runs the checks and builds
  with the base URL reported by `actions/configure-pages` (overridable with a
  repository variable), uploads the Pages artifact, and a separate deploy job
  with `pages: write` and `id-token: write` publishes it through GitHub's
  OIDC-based Pages deployment. No long-lived secrets are used or stored.

All third-party Actions are pinned to full commit SHAs with the release tag
in a comment. Checkout uses `persist-credentials: false`.

**Pages setup:** GitHub Pages is enabled for this repository with **Source**
set to **GitHub Actions**. Pushes to `main` and manual runs of the **Deploy to
GitHub Pages** workflow build and publish the site. If you fork or recreate the
repository, enable Pages once in **Settings → Pages → Build and deployment**
before the first run; until then the `configure-pages` step fails and the
deployment is skipped. Repository settings are never changed by the workflows
or by this project.

For a custom domain, configure it in **Settings → Pages** and either set
`base_url` in `site.yml` to the custom-domain URL or define a repository
variable named **`BLOG_BASE_URL`** (Settings → Secrets and variables → Actions
→ Variables) with the full site URL, for example
`https://blog.example.com/`. `BLOG_BASE_URL` takes precedence over the URL
reported by `configure-pages` and is normalized to a trailing slash.

### Alternative static hosts

The same `public/` directory works on any static host. Both alternatives
honour the generated `_headers` file, which GitHub Pages ignores:

- **Cloudflare Pages** — build command `go run ./cmd/blog build`, output
  directory `public`, environment variable `BLOG_BASE_URL` set to the site
  URL (for example `https://<project>.pages.dev/`).
- **Netlify** — build command `go run ./cmd/blog build`, publish directory
  `public`, environment variable `BLOG_BASE_URL` set to the site URL.

### Hosting notes

- GitHub Pages serves files from its CDN and does not apply custom response
  headers such as Content-Security-Policy; `_headers` only takes effect on
  hosts that support it (Cloudflare Pages, Netlify). The generated pages do
  not rely on inline scripts or third-party scripts, so CSP adds defence in
  depth on those hosts.
- `robots.txt` is generated at the site base. Crawlers only read `robots.txt`
  at the origin root, so for a project-subpath site such as
  `https://<user>.github.io/<repo>/` submit `sitemap.xml` in Google Search
  Console if you rely on crawler discovery. Root-domain custom domains and
  user sites are unaffected.

## Project structure

```text
cmd/blog/             CLI entry point (validate, build, serve)
internal/config/      site.yml loading, validation, URL helpers
internal/content/     frontmatter parsing, validation, slugs, drafts, reading time
internal/render/      safe Markdown rendering, Chroma highlighting, TOC, headings
internal/build/       page views, templates, feeds, verification, preview server
templates/            embedded html/template pages and partials
static/assets/        CSS, small vanilla JS, icons, social card, portraits, project previews
content/              posts, projects, and the About page (Markdown)
site.yml              site configuration and identity
docs/                 architecture and authoring guides
.github/workflows/    CI and GitHub Pages deployment
public/               generated output (git-ignored)
```

## Architecture and design decisions

[`docs/architecture.md`](docs/architecture.md) records the original repository
audit, the options considered, why this project is a build-time Go static site
generator rather than a running server, the security, SEO, accessibility, and
verification design, and notes on the editorial redesign.

## Known limitations

- **GitHub Pages ignores `_headers`.** Security headers are sent by the local
  preview server and applied on hosts that honour `_headers`; GitHub Pages
  itself serves static files without custom headers.
- **Draft preview is the same as publishing.** `blog serve` excludes drafts
  like production; to preview a draft locally, temporarily set
  `draft: false`, or use the `Build` API in tests. There is no separate
  private draft mode.
- **No built-in search, comments, analytics, or admin UI** — by design. The
  Git repository is the content management system.
- **Dates are UTC calendar dates (`YYYY-MM-DD`).** Publication times are not
  modelled beyond the date.
- **No license file is included.** Add one if you plan to distribute or reuse
  the code.

## Documentation

- [`docs/authoring.md`](docs/authoring.md) — writing posts, projects, and
  pages; frontmatter reference; Markdown and heading rules; troubleshooting.
- [`docs/architecture.md`](docs/architecture.md) — architecture, audit,
  security/verification model, and hosting decisions.

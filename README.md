<div align="center">

# moh4mmad.dev

**Portfolio and field notes of Moh4mmad — DevOps Engineer and Junior Backend Developer.**

Go services, dependable delivery workflows, and local-first software that holds up after the demo.

[Live site](https://moh4mmadnsz.github.io/go-personal-blog/) · [Projects](https://moh4mmadnsz.github.io/go-personal-blog/projects/) · [Blog](https://moh4mmadnsz.github.io/go-personal-blog/blog/) · [About](https://moh4mmadnsz.github.io/go-personal-blog/about/) · [GitHub](https://github.com/Moh4mmadNSZ)

[![CI](https://github.com/Moh4mmadNSZ/go-personal-blog/actions/workflows/ci.yml/badge.svg)](https://github.com/Moh4mmadNSZ/go-personal-blog/actions/workflows/ci.yml)
[![Deploy to GitHub Pages](https://github.com/Moh4mmadNSZ/go-personal-blog/actions/workflows/deploy.yml/badge.svg)](https://github.com/Moh4mmadNSZ/go-personal-blog/actions/workflows/deploy.yml)
![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Static site](https://img.shields.io/badge/static-site-ff7a4d)
![No trackers](https://img.shields.io/badge/trackers-none-0b0d10)

<img src="static/assets/og-default.png" alt="moh4mmad.dev — DevOps Engineer and Junior Backend Developer" width="100%">

</div>

## Overview

This repository contains my personal portfolio and technical blog, built with a
small, purpose-written Go static site generator. Articles, project case notes,
and the About page are Markdown files kept in Git; `blog build` validates the
content, renders every page, verifies links and metadata, and publishes a
fully static site to GitHub Pages.

No database. No admin panel. No runtime server. No third-party scripts,
analytics, remote fonts, or image requests.

- **Live site:** <https://moh4mmadnsz.github.io/go-personal-blog/>
- **Generator module:** `moh4mmad.dev`
- **Source of truth:** Markdown in `content/`, configuration in `site.yml`,
  templates in `templates/`, assets in `static/assets/`

## What is inside

| Area | Details |
| --- | --- |
| **Home** | Editorial hero with portrait, selected project mosaic, Technical Focus list, recent writing, and contact panel. |
| **Projects** | Case-note layout with stack tags, repository/demo links, concept-preview cover, and Markdown body. |
| **Blog** | Paginated newest-first index with tag cloud, reading time, and empty state; article pages include TOC, syntax highlighting, copy-code buttons, post navigation, and reading progress. |
| **About** | Portrait-led profile with structured `AboutPage`/`Person` metadata and Markdown body. |
| **SEO & feeds** | Canonical URLs, Open Graph/Twitter metadata, generated social card, JSON-LD, RSS 2.0, sitemap, and robots.txt. |
| **Accessibility** | Semantic landmarks, skip link, visible keyboard focus, AA contrast, reduced-motion support, and progressive mobile navigation. |
| **Performance** | Pre-rendered HTML, local font stacks, one hand-written stylesheet, generated Chroma CSS, small vanilla JS, and responsive WebP images with JPG fallbacks. |
| **Quality gate** | Every build runs in a temporary directory and passes a strict verifier before replacing `public/`. |

## Featured projects

<table>
  <tr>
    <td width="50%" valign="top">
      <a href="https://moh4mmadnsz.github.io/go-personal-blog/projects/#project-minibank"><img src="static/assets/projects/minibank.webp" alt="Concept preview of the MiniBank dashboard" width="100%"></a>
      <strong>MiniBank</strong> — Full-stack Go ledger API with atomic PostgreSQL transfers and a React dashboard, packaged for Docker, Kubernetes, and Prometheus.<br>
      <a href="https://moh4mmadnsz.github.io/MiniBank/">Live demo (demo mode)</a> · <a href="https://github.com/Moh4mmadNSZ/MiniBank">Repository</a>
    </td>
    <td width="50%" valign="top">
      <a href="https://moh4mmadnsz.github.io/go-personal-blog/projects/#project-findit"><img src="static/assets/projects/findit.webp" alt="Concept preview of FindIt" width="100%"></a>
      <strong>FindIt</strong> — Offline Flutter lost-and-found app with SQLite persistence, Persian/English RTL support, and Material 3 light and dark themes.<br>
      <a href="https://github.com/Moh4mmadNSZ/Findit">Repository</a>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <a href="https://moh4mmadnsz.github.io/go-personal-blog/projects/#project-uniflow"><img src="static/assets/projects/uniflow.webp" alt="Concept preview of UniFlow" width="100%"></a>
      <strong>UniFlow</strong> — Offline Linux/Ubuntu Flutter desktop app for student records stored in a local JSON file, with Persian RTL UI and 69 automated tests.<br>
      <a href="https://github.com/Moh4mmadNSZ/UniFlow">Repository</a>
    </td>
    <td width="50%" valign="top">
      <a href="https://moh4mmadnsz.github.io/go-personal-blog/projects/#project-sarmiz"><img src="static/assets/projects/sarmiz.webp" alt="Concept preview of Sarmiz" width="100%"></a>
      <strong>Sarmiz</strong> — QR menu and table-ordering product for cafes and restaurants, in progress with a three-person Tecso intern team using Go microservices and React.<br>
      <a href="https://github.com/Tecso-Dev/sarmiz">Repository</a>
    </td>
  </tr>
</table>

Also in the portfolio: [snaplink](https://moh4mmadnsz.github.io/go-personal-blog/projects/#project-snaplink),
a Go URL shortener with Redis Lua scripts for atomic click counting and
Docker/Kubernetes/Helm manifests.

> Project cover images are original concept-preview illustrations of each
> product interface, not screenshots. They are labelled as concept previews on
> the site.

## Tech stack

- **Language:** Go 1.22+
- **Generator:** `html/template`, Goldmark, Chroma, `gopkg.in/yaml.v3`
- **Frontend:** hand-written CSS and progressive-enhancement vanilla JavaScript
- **Content:** Markdown + strict YAML frontmatter
- **CI/CD:** GitHub Actions with pinned Actions, `go test -race`, and GitHub Pages OIDC deployment
- **Hosting:** GitHub Pages at <https://moh4mmadnsz.github.io/go-personal-blog/>

## Quick start

Requirements: Go 1.22 or newer. No Node.js, npm, or other toolchain is needed.

```sh
# Validate content and run a full temporary build without touching public/
go run ./cmd/blog validate

# Build the static site into public/
go run ./cmd/blog build

# Preview locally at http://127.0.0.1:8080/
go run ./cmd/blog serve
```

`go run ./cmd/blog help` lists flags and commands. `public/` is generated and
git-ignored.

### CLI reference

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
| `-out DIR` | build, validate, serve | Override `output_dir`; must be a clean relative path inside the project root. |
| `-base-url URL` | build, validate, serve | Override `base_url` (`http(s)` URL). Takes precedence over `BLOG_BASE_URL`. |
| `-addr HOST:PORT` | serve | Listen address for local preview (default `127.0.0.1:8080`). |

Exit codes: `0` success, `1` build/validation/runtime failure, `2` usage
error.

## Repository structure

```text
cmd/blog/              CLI entry point (validate, build, serve)
internal/config/       site.yml loading, validation, URL helpers
internal/content/      frontmatter, validation, slugs, drafts, reading time
internal/render/       safe Markdown, Chroma highlighting, TOC, heading anchors
internal/build/        views, templates, feeds, verifier, preview server
templates/             embedded html/template pages and partials
static/assets/
  photos/              responsive hero and About portraits (WebP + JPG fallback)
  projects/            original project concept previews (WebP)
content/
  posts/               published and draft articles
  projects/            portfolio case notes
  pages/about.md       About page metadata and body
site.yml               site identity, focus list, URLs, and build settings
docs/                  authoring guide and architecture notes
.github/workflows/     CI and GitHub Pages deployment
public/                generated output (git-ignored)
```

## Configuration

Identity, links, Technical Focus entries, and build settings live in
[`site.yml`](site.yml). Unknown keys are rejected.

Key fields include `title`, `description`, `base_url`, `author`, `role`,
`tagline`, `intro`, `email`, `organization`, `repo_url`, `social`, `focus`,
`words_per_minute`, `posts_per_page`, `home_posts`, and `home_projects`.

The live site is configured with:

```yaml
base_url: "https://moh4mmadnsz.github.io/go-personal-blog/"
```

Every internal link, asset URL, canonical URL, feed URL, and sitemap entry is
generated from that setting.

## Writing content

Add Markdown files under `content/`:

- `content/posts/<slug>.md` — blog articles (`draft: true` excludes a post
  from every public artifact while still validating it)
- `content/projects/<slug>.md` — portfolio entries (`category`, `stack`,
  `repo`, `demo`, `cover`, `cover_alt`, `featured`, `order`)
- `content/pages/about.md` — About page metadata and body

Frontmatter is strictly validated: typos, invalid dates, duplicate slugs,
missing covers, unsafe URLs, empty bodies, and body-level H1 headings fail the
build with a clear message. Raw HTML in Markdown is never trusted.

See [`docs/authoring.md`](docs/authoring.md) for the full frontmatter
reference, Markdown rules, heading/anchor conventions, and image workflow.

## Quality gates

```sh
gofmt -l .                 # should print nothing
go vet ./...
go test -race ./...
go run ./cmd/blog validate
go run ./cmd/blog build
```

`validate` and `build` verify generated HTML, feeds, metadata, JSON-LD,
canonical URLs, internal links and fragments, image `src`/`alt`, external link
`rel`, draft exclusion, and output safety. A failed build leaves the previous
`public/` directory untouched.

## Deployment

Pushes to `main` trigger:

- **CI** (`.github/workflows/ci.yml`) — formatting, module tidiness, vet, race
  tests, content validation, production build, and generator build.
- **Deploy to GitHub Pages** (`.github/workflows/deploy.yml`) — validates and
  builds with the GitHub Pages base URL, uploads the artifact, and deploys it
  through GitHub's OIDC-based Pages deployment.

GitHub Pages is configured with **Source: GitHub Actions** and the deployment
environment is restricted to `main`. No long-lived secrets are used.

### Custom domain or repository rename

The site is branded **moh4mmad.dev** while remaining hosted at its GitHub Pages
project URL. To move to `https://moh4mmad.dev/` or a renamed repository:

1. Configure the custom domain in **Settings → Pages**, or rename the
   repository on GitHub.
2. Update `base_url` and `repo_url` in `site.yml`, or set the **`BLOG_BASE_URL`**
   Actions variable to the new public URL (it overrides `base_url` for
   deployments).
3. Update the portrait/asset references only if paths change; all asset URLs
   are derived from the base path automatically.
4. Run `go run ./cmd/blog validate`, push to `main`, and confirm the deployment.

## Documentation

- [`docs/authoring.md`](docs/authoring.md) — writing posts, projects, and
  pages; frontmatter reference; Markdown and asset workflows; troubleshooting.
- [`docs/architecture.md`](docs/architecture.md) — architecture, security and
  verification model, accessibility and performance notes, redesign notes, and
  hosting decisions.

## Notes

- Project visuals are original concept-preview illustrations, not screenshots.
- The Home and About portraits are owner-supplied personal photographs,
  optimized for the web; no generated replacement is used.
- The generator code is available in this repository, but the site itself is
  not listed among the portfolio projects.
- No open-source license file is included yet.

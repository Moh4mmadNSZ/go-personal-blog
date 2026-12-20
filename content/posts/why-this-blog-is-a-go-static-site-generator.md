---
title: "Why This Blog Is a Go Static Site Generator"
description: "Why this site is built at publish time with Go instead of running a permanent server, and which trade-offs that choice makes."
date: "2026-12-18"
updated: "2026-12-20"
tags: ["go", "architecture", "static-sites"]
cover: ""
---

A personal blog has an unusual set of requirements: it should be cheap to run
for years, quick to publish to, pleasant to read on a phone, and boring to
maintain. For this site, that pointed toward a static site generator written in
Go rather than a long-running web server with a database behind it.

This post explains the decision, what the build actually does, and what I
deliberately left out.

## Start with the constraints

The publishing workflow I wanted was simple:

- Articles are Markdown files committed to Git.
- Publishing is a push to `main`.
- The production site needs no database, no admin panel, and no login.
- Hosting should fit on a free static host.
- The public site should be fast without a CDN configuration project.

A traditional Go backend can satisfy some of these, but not the hosting
constraint. GitHub Pages serves static files; it cannot run a Go process. A
static build removes an entire class of operations work: no server to patch,
no disk to back up, no connection pool to tune, and nothing listening for
traffic that is not a file request.

## What the build pipeline does

The generator is a Go command with three subcommands: `validate`, `build`, and
`serve`. A production build reads configuration, loads every Markdown file,
validates metadata, renders HTML, and verifies the output before replacing the
previous `public/` directory.

```text
site.yml + content/**/*.md
        |
        v
content validation  ->  Markdown rendering  ->  HTML templates
        |                      |                       |
        +----------------------+-----------------------+
                               |
                               v
            pages, RSS, sitemap, robots.txt, assets
                               |
                               v
                verify -> atomic publish to public/
```

Two details matter more than they look. First, the build renders into a
temporary directory and only swaps it into place after verification passes. A
typo in frontmatter cannot leave the site half-published. Second, drafts are
validated like any other post but filtered out of every public artifact:
pages, listings, RSS, sitemap, and previous/next links.

The content pipeline is intentionally strict. Unknown frontmatter keys are
errors, dates must be `YYYY-MM-DD` values interpreted as UTC dates, and slugs
must be unique across published posts and drafts. Those rules are covered in
[Validating Markdown Frontmatter in Go](/blog/validating-markdown-frontmatter-in-go/).

## Where Go earns its place

Go is a good fit for the build step because the ecosystem already has the
pieces a publication needs, and they compose without a framework:

| Concern | Choice | Why it fits |
| --- | --- | --- |
| Markdown parsing | Goldmark | CommonMark compliant, extensible AST, safe by default |
| Syntax highlighting | Chroma | Class-based output, many languages, build-time work |
| Templates | `html/template` | Contextual escaping without a client runtime |
| Assets | `embed` | Templates and static files ship inside the binary |
| Feeds | `encoding/xml` | Small, deterministic RSS and sitemap output |

Because templates and static assets are embedded, the generator can run from
any working directory and produces a self-contained output tree. There is no
Node toolchain to install in CI, no hydration step, and no client-side router.
The page a reader downloads is the finished document.

That does not mean every site should be written this way. If I needed
comments, scheduled publishing from a browser, or real-time editing, a server
or a hosted service would make more sense. None of those are requirements for
a read-only publication.

## What I deliberately left out

It is tempting to add a small interactive layer to everything. This site keeps
the client side deliberately small:

- **No JavaScript framework.** The only script adds copy buttons to code
  blocks and updates a native reading-progress element. The pages work without
  it; those conveniences simply stay dormant.
- **No database.** Markdown files are the source of truth. Git history is the
  audit log.
- **No admin panel or authentication.** Publishing is a commit and a push.
- **No analytics or third-party embeds by default.** Every external request is
  a privacy choice and a performance cost.
- **No search.** With a modest number of posts, a chronological index and
  clear headings are easier to maintain than an index that can drift out of
  date.

These are trade-offs, not moral positions. A larger archive would justify
pagination, tag pages, or a client-side search index. The architecture leaves
room for those later because the content format does not depend on the
renderer.

## The publishing loop

Adding an article is a short loop that can be run entirely locally:

```bash
# 1. Create content/posts/my-new-article.md with frontmatter and Markdown.
# 2. Validate metadata and links without writing output.
go run ./cmd/blog validate

# 3. Preview at http://127.0.0.1:8080
go run ./cmd/blog serve

# 4. Build the production artifact.
go run ./cmd/blog build
```

When the article is ready, `draft: true` is removed (or never added), the file
is committed, and the push to `main` runs the same validation, tests, and
build before deployment. The generated site is plain HTML, CSS, one small
JavaScript file, generated syntax-highlighting CSS, SVG icons, and a few
images.

## Reading is the feature

A blog is judged while someone is reading it, usually on a device they did not
choose for the occasion. That is why the site spends its complexity budget on
long-form typography, accessible focus states, responsive code blocks, a table
of contents on longer articles, and metadata that makes shared links useful.
The design notes are in
[Accessible Dark Mode Is More Than Contrast](/blog/accessible-dark-mode-is-more-than-contrast/),
and the build-time reading helpers are covered in
[Reading Time and Tables of Contents Without a Database](/blog/reading-time-and-tables-of-contents-without-a-database/).

If you want to see how the site is assembled, the
[projects page](/projects/) links to the repository and the
[About page](/about/) explains what I am focusing on next.

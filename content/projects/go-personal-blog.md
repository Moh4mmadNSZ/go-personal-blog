---
title: "go-personal-blog"
description: "The Go static site generator behind this site: Markdown in Git, strict frontmatter validation, syntax highlighting, RSS, sitemap, and a responsive dark reading experience."
stack: ["Go", "goldmark", "Chroma", "HTML", "CSS"]
repo: "https://github.com/Moh4mmadNSZ/go-personal-blog"
featured: true
order: 1
---

This repository is both the source of this website and a compact example of a
build-time static site generator written in Go.

## What it does

- Loads Markdown articles, projects, and pages with validated YAML frontmatter.
- Renders safe HTML with Goldmark and highlights fenced code blocks with
  Chroma at build time.
- Generates article pages, a paginated blog index, projects, About, a custom
  404 page, RSS 2.0, sitemap.xml, robots.txt, and a default social card.
- Verifies internal links, fragments, metadata, feeds, and draft exclusion
  before atomically replacing the published output directory.
- Deploys through GitHub Actions to GitHub Pages with no server, database, or
  long-lived credentials.

## How it is built

The codebase is organised around small Go packages: configuration, content
validation, Markdown rendering, and site generation. HTML templates, CSS, and
the small progressive-enhancement script are embedded into the binary.

Read the [architecture notes](https://github.com/Moh4mmadNSZ/go-personal-blog/blob/main/docs/architecture.md)
and the [authoring guide](https://github.com/Moh4mmadNSZ/go-personal-blog/blob/main/docs/authoring.md)
for the design decisions and publishing workflow.

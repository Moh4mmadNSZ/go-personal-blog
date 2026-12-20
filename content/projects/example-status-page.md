---
title: "Example project: dependency-free status page"
description: "Example project entry — replace this file with your own work. A single-binary service that checks configured HTTP endpoints and serves a small static status page."
stack: ["Go", "HTML", "CSS", "JSON"]
repo: "https://example.com/example-projects/status-page"
demo: "https://example.com/example-projects/status-page-demo"
featured: false
sample: true
order: 3
---

> **Example entry.** This is sample content included with the blog template to
> demonstrate a project with both repository and live-demo links. Replace it
> with a real project and remove `sample: true`.

This example describes a tiny status page service. It periodically sends HTTP
requests to endpoints listed in a local JSON configuration file and writes a
static HTML page with the latest results.

## Example scope

- Configure endpoints and timeouts in a single JSON file.
- Store only the latest check results; no database is required.
- Serve a dependency-free HTML page that works on small screens.

The demo and repository links above intentionally point at reserved
`example.com` URLs. Replace them with real links when you adapt this file.

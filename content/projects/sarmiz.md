---
title: "Sarmiz"
description: "A QR menu and table-ordering product for cafes and restaurants, in progress with a three-person Tecso intern team using Go microservices and a React frontend."
category: "Product · in progress"
stack: ["Go", "gRPC", "NATS JetStream", "PostgreSQL", "React", "TypeScript"]
repo: "https://github.com/Tecso-Dev/sarmiz"
cover: "assets/projects/sarmiz.webp"
cover_alt: "Concept preview of Sarmiz showing a Persian phone menu, a live kitchen order screen, a table QR card, and payment options."
featured: true
order: 4
---

Sarmiz (سرمیز) is a QR menu and table-ordering product for cafes and
restaurants, being built by a three-person Tecso intern team over six weeks as
a real product rather than a practice exercise.

## What it is meant to do

A business owner builds their menu and prints a QR code for each table. A
guest scans the code, reads the menu in their own language, places an order,
and pays online or at the counter. The order appears immediately on the
kitchen's live screen.

Release 1 is specified to include:

- Menu categories, items, photos, options, dietary and allergen tags, manual
  badges, and a sold-out toggle.
- Table ordering, call-waiter and request-bill actions, and live order status.
- Online payment through Zarinpal, or payment at the counter.
- A live kitchen screen, a QR designer with the business logo, business
  branding, and a public menu link for Instagram.
- Persian menu content with optional English, Arabic, Sorani Kurdish, and
  Azerbaijani Turkish, plus Persian and English interface text.

## Architecture

Sarmiz is designed as microservices in one repository. The browser talks only
to `gateway` (REST) and `realtime` (WebSocket). The `gateway` calls the Go
`identity`, `catalog`, and `order` services over gRPC, while NATS JetStream
carries events such as `order.created` and `order.paid` to the realtime
service. Each service owns its own PostgreSQL database; Redis handles rate
limiting and caching, and S3-compatible storage holds images. The web app is
React and TypeScript, built RTL-first. A Python AI service is planned for
release 2.

Pricing and money are always handled server-side in integer rials, and every
query is scoped to a `venue_id` so businesses stay isolated from one another.

## Current state

This is an in-progress product repository. It contains the full technical
specification, six-week delivery plan, weekly handoffs, decision records, and
brand assets alongside the start of the implementation: a React/TypeScript web
scaffold and design tokens, proto/OpenAPI tooling, a local environment, and
the initial order data model. The three interns write the product code with
review from their mentor.

Source and documentation:
[github.com/Tecso-Dev/sarmiz](https://github.com/Tecso-Dev/sarmiz).

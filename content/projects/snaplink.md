---
title: "snaplink"
description: "A Go URL shortener with custom codes, atomic click counting in Redis, and deployment manifests for Docker, Kubernetes, and Helm."
category: "Microservice"
stack: ["Go", "Redis", "Docker", "Kubernetes", "Helm"]
repo: "https://github.com/Moh4mmadNSZ/snaplink"
cover: "assets/projects/snaplink.webp"
cover_alt: "Concept preview of snaplink showing a short-link browser window, the POST /api/links JSON response, a Redis Lua counter script, and a click chart."
featured: false
order: 5
---

snaplink is a small URL-shortener service written in Go. It creates short
links with random or custom codes, redirects visitors, and counts clicks
without losing increments under concurrent requests.

## What it does

The API can create a link with an optional custom code and TTL, list links
newest first, fetch or delete a link, and redirect `GET /{code}` with a `302`
while incrementing its click count. A memory store makes the service easy to
run without dependencies, and a Redis store keeps links and counters across
restarts.

## Atomic counters

Click counting is the part worth calling out. Creating a link and recording a
click are implemented as small Redis Lua scripts, so claiming a code and
incrementing a counter are atomic even when many requests arrive at once. The
repository includes a contract test suite that runs against both the memory and
Redis stores, including a concurrent click storm.

## Running it

Locally, `STORE=memory go run ./cmd/snaplink` needs no Redis. Docker Compose
adds Redis with a health check and waits for it before starting the app. The
Kubernetes manifests use a ConfigMap and Secret, separate liveness and
readiness endpoints, and a Helm chart for repeated installs. The production
image is a static binary in a `scratch` image running as an unprivileged user.

Source and design notes:
[github.com/Moh4mmadNSZ/snaplink](https://github.com/Moh4mmadNSZ/snaplink).

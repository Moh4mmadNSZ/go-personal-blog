---
title: "MiniBank"
description: "A Go ledger service with accounts, atomic transfers, and PostgreSQL persistence, shipped with Docker, Kubernetes probes, and Prometheus metrics."
stack: ["Go", "PostgreSQL", "Docker", "Kubernetes", "Prometheus"]
repo: "https://github.com/Moh4mmadNSZ/MiniBank"
featured: true
order: 2
---

MiniBank is a small ledger service written in Go. It supports accounts,
deposits, withdrawals, atomic transfers between accounts, and per-account
transaction history, with PostgreSQL as the durable store.

## What it does

The HTTP API exposes account creation and lookup, deposits, withdrawals,
transfers, and transaction history. Transfers are applied atomically so
concurrent requests cannot lose money, and errors map to clear `400`, `404`,
and `409` responses. A memory store is available for local runs, while the
PostgreSQL store keeps the same behaviour.

## Running it

The repository includes three ways to run the service:

- `STORE=memory go run ./cmd/minibank` for a database-free local run.
- Docker Compose with the app and PostgreSQL, including health checks and a
  named volume for the database.
- Kubernetes manifests with a ConfigMap, Secret, persistent volume for
  PostgreSQL, and startup, liveness, and readiness probes.

The container image is a multi-stage build that compiles a static binary and
runs it from `scratch` as an unprivileged user, keeping the image small.

## What I took from it

The most useful part was learning to separate the three Kubernetes probe
questions: has the process started, is it alive, and can it serve traffic right
now? A startup probe gives the app time to wait for PostgreSQL without the
liveness probe restarting it in a loop, while readiness tracks the database
connection after startup.

Source and design notes:
[github.com/Moh4mmadNSZ/MiniBank](https://github.com/Moh4mmadNSZ/MiniBank).

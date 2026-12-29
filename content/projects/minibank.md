---
title: "MiniBank"
description: "A full-stack banking demo: a Go ledger API with atomic PostgreSQL transfers, paired with a React dashboard and packaged for Docker, Kubernetes, and Prometheus."
category: "Backend + web"
stack: ["Go", "PostgreSQL", "React", "TypeScript", "Docker", "Kubernetes", "Prometheus"]
repo: "https://github.com/Moh4mmadNSZ/MiniBank"
demo: "https://moh4mmadnsz.github.io/MiniBank/"
cover: "assets/projects/minibank.webp"
cover_alt: "Concept preview of the MiniBank dashboard showing a balance summary, cash-flow chart, recent ledger activity, and a transfer form."
featured: true
order: 1
---

MiniBank is a full-stack banking demo. The backend is a Go ledger service with
accounts, deposits, withdrawals, atomic transfers, and per-account history
persisted in PostgreSQL; the frontend is a dark, responsive React dashboard
that reads from that API.

## What it does

The HTTP API exposes account creation and lookup, deposits, withdrawals,
transfers, and transaction history. Transfers run in a single SQL transaction
with row locks taken in ascending id order, so concurrent requests cannot lose
money. Money is stored as `int64` minor units rather than floating point, and
errors map to clear `400`, `404`, and `409` responses. A memory store makes
local runs and tests possible, while the PostgreSQL store keeps the same
behaviour.

The React dashboard shows synthetic accounts, balances, cash-flow and
balance-trend charts, and recent ledger activity. A live demo runs on GitHub
Pages in explicit demo mode with no backend attached. MiniBank has no
authentication and moves no real money; it is a learning and code-review
project.

## Running it

The repository includes several ways to run the stack:

- `STORE=memory go run ./cmd/minibank` for a database-free local run.
- Docker Compose with the app and PostgreSQL, including health checks and a
  named volume for the database.
- Kubernetes manifests and a Helm chart with a ConfigMap, Secret, persistent
  volume for PostgreSQL, and startup, liveness, and readiness probes.
- A Vite/React frontend with its own test and type-check workflow.

The container image is a multi-stage build that compiles a static binary and
runs it from `scratch` as an unprivileged user, keeping the image small.

## What I took from it

The most useful part was learning to separate the three Kubernetes probe
questions: has the process started, is it alive, and can it serve traffic right
now? A startup probe gives the app time to wait for PostgreSQL without the
liveness probe restarting it in a loop, while readiness tracks the database
connection after startup.

Source, demo, and design notes:
[github.com/Moh4mmadNSZ/MiniBank](https://github.com/Moh4mmadNSZ/MiniBank).

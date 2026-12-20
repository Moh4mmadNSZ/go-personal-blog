---
title: "Profiling Go HTTP Services: Field Notes"
description: "Working notes on profiling a Go HTTP service with pprof, tracing slow handlers, and turning measurements into small, verifiable fixes."
date: "2026-12-20"
draft: true
tags: ["go", "performance", "http"]
cover: ""
---

> Draft: these notes are still being edited and are excluded from the
> published site, feeds, and sitemap until `draft` is removed or set to false.

A slow endpoint is rarely slow for the reason it looks like from the outside.
These are working notes on measuring a Go HTTP service before changing it.

## Start with a symptom and a timestamp

Before opening a profiler, write down what is slow, for whom, and when. A
p95 latency number without a request shape is hard to act on.

## Capture a CPU profile under real load

Use `net/http/pprof` behind an internal-only listener or a build tag so it is
not exposed on the public port.

```go
import _ "net/http/pprof"

go func() {
	// Keep pprof on loopback and off the public mux.
	_ = http.ListenAndServe("127.0.0.1:6060", nil)
}()
```

Then collect a 30-second profile while representative traffic is running:

```bash
go tool pprof -http=:8081 http://127.0.0.1:6060/debug/pprof/profile?seconds=30
```

## Look for allocations before tuning algorithms

Allocations in hot handlers show up as GC time in CPU profiles and as latency
spikes in traces. `go tool pprof -alloc_space` and benchmarks with
`-benchmem` are usually the fastest way to find them.

## Change one thing and measure again

Keep a before/after note for every change. If the benchmark does not move, the
change is not a fix yet.

# CHANGELOG

Long-term history. What / Why / How + git hash.

## 2026-12-16 — metricsd why: accumulate, then flush on the minute

**What:** Docs lead with the real metricsd job: one-shot scripts cannot hold a Coda Hale registry. This process accumulates. Forward is a **1m** Prometheus scrape, same period as `ScheduledReporter`.

**Why:** Timeshift alerts are a Grafana trick after points exist. They are not why the daemon exists.

**How:** `docs/architecture/00-why.md`, `CHOICES.md`, `README.md`; `go test ./...`.

**Hash:** `af0e0d13388158ee3f50aea394f819c803c19889`

## 2026-12-16 — First landing: Go UDP/HTTP heartbeat relay

**What:** metricsd-compatible UDP ingest plus JSON `/mark` `/time`, Prometheus `/metrics`, and a Grafana last-seen dashboard.

**Why:** Cron and scripts need Grafana to fire when a named job does not run, without a Scala/Graphite stack.

**How:** `cmd/grafana-relay`; `internal/ingest`; `internal/registry`; `grafana/dashboards/job-heartbeats.json`; `go test ./...`.

**Hash:** `fd583860c63236079926c1c53c03e0c0511d5d09`

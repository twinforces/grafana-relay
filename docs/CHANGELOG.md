# CHANGELOG

Long-term history. What / Why / How + git hash.

## 2026-12-16 — First landing: Go UDP/HTTP heartbeat relay

**What:** metricsd-compatible UDP ingest plus JSON `/mark` `/time`, Prometheus `/metrics`, and a Grafana last-seen dashboard.

**Why:** Cron and scripts need Grafana to fire when a named job does not run, without a Scala/Graphite stack.

**How:** `cmd/grafana-relay`; `internal/ingest`; `internal/registry`; `grafana/dashboards/job-heartbeats.json`; `go test ./...`.

**Hash:** `fd583860c63236079926c1c53c03e0c0511d5d09`

# RECENTGOALS

Living scratchpad of current and recently completed work. Older entries move
into [CHANGELOG.md](CHANGELOG.md). Hashes land here after the first commit
of a slice.

## metricsd why: accumulate, then flush on the minute (active)

**What:** Justification matches Coda Hale: short jobs mark; one process holds meters; report once a minute.

**Why:** A cron exit cannot flush a registry that lived in the JVM.

**How:** 1m scrape; `docs/architecture/00-why.md`.

**Hash:** `af0e0d13388158ee3f50aea394f819c803c19889`

## First landing: Go UDP/HTTP heartbeat relay (active)

**What:** One-language Go rewrite of twinforces/metricsd as a Grafana scrape relay: mark and time commands, last-seen unix gauges, timeshift alerts.

**Why:** Scala + JVM + Graphite is the wrong runtime for cron heartbeats. Prometheus last-seen is the Grafana path.

**How:** UDP `:8125` (`name:1|m`, `name:244|ms`); POST `/mark` `/time`; GET `/health` `/metrics`; name gate `[A-Za-z0-9._-]`; dashboard `time() - grafana_relay_last_unix`.

**Hash:** `fd583860c63236079926c1c53c03e0c0511d5d09`

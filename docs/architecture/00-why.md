# 00 — Why grafana-relay

## Why this exists

Cron, scripts, and one-shot tasks need a heartbeat Grafana can alert on. The old answer was [metricsd](https://github.com/sethfitz/metricsd) (Scala) flushing Coda Hale meters to Graphite. This repo is that job, rewritten as a relay: mark and time a command, scrape last-seen, fire when a named mark is stale.

## Why not Scala

metricsd is a JVM process plus Graphite. Scripts and cron boxes should not boot a JVM to say "I ran." Scala plus Metrics plus Graphite is three moving parts for a boolean that is minutes late. Export failure in a heavy runtime is also a worse failure mode than a small Go daemon that keeps ingesting.

## Why Go

One language for the daemon, the tests, and the HTTP API. Go ships a static binary, listens on UDP without a framework, and has a first-class Prometheus client. No Node, no JVM, no Python sidecar. The protocol is small enough that a second implementation later is possible; the first copy is Go.

## Why Prometheus, not Graphite

Grafana's native scrape path is Prometheus text. Graphite folders (`metrics.meter.<name>....`) were the 2011 destination. Last-seen age is a gauge Grafana already knows how to timeshift:

```
time() - grafana_relay_last_unix
```

`timestamp(grafana_relay_last_unix)` is the scrape clock, not the job clock. It stays fresh while this process is up even if cron died. The gauge **value** is Unix seconds of the last mark/time/counter.

OTLP (`GRAFANA_RELAY_OTLP_URL`) is reserved and ignored. Default is the in-process registry and `GET /metrics`. A failed export or scrape must not crash UDP or `/mark`.

## Why UDP and HTTP

UDP `:8125` is what metricsd and statsd clients already send (`name:1|m`, `name:244|ms`). Cron can `echo ... | nc -u -w1 127.0.0.1 8125` with no library.

HTTP exists so a shell script does not need Scala, a statsd client, or even netcat:

```
POST /mark  {"name":"job.backup"}
POST /time  {"name":"job.backup","duration_ms":123}
```

Newline-separated multi-metrics stay on UDP. Health and Prometheus stay on HTTP.

## Why names are gated

A label per run id explodes cardinality and makes "did backup run?" unanswerable. Allowed: `[A-Za-z0-9._-]`, max 128. Reject `/` and query strings. Put ids in logs, not in metric names.

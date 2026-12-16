# 00 — Why grafana-relay

## Why this exists

A cron job or shell script **runs once and quits**. Coda Hale / Yammer Metrics live in a long-running JVM: meters and timers accumulate in process, and a reporter **flushes once a minute** (the `ScheduledReporter` period; Graphite was the usual destination). A one-shot process has nowhere to accumulate and nothing left alive at the one-minute mark.

[metricsd](https://github.com/sethfitz/metricsd) (Scala) was that long-lived process: UDP `mark` / `time` from scripts, Coda Hale registry in the daemon, flush to Graphite on the minute. This repo is the same relay in Go: ingest into one process, hold the registry, forward to Grafana. Prometheus scrape (default **1m**, same period as the Coda Hale reporter) is the forward path.

Grafana can then timeshift last-seen. That is useful. It is not why the daemon exists. The daemon exists because short jobs cannot be the Metrics process.

## Why not Scala

metricsd is a JVM plus Graphite. Scripts should not boot a JVM to emit one mark. One Go binary holds the registry. Export failure in a heavy runtime is a worse failure mode than a small daemon that keeps ingesting.

## Why Go

One language for the daemon, the tests, and the HTTP API. Go ships a static binary, listens on UDP without a framework, and has a first-class Prometheus client. No Node, no JVM, no Python sidecar. The protocol is small enough that a second implementation later is possible; the first copy is Go.

## Why Prometheus, not Graphite

Grafana's native scrape path is Prometheus text. Graphite folders (`metrics.meter.<name>....`) were the 2011 destination. Scrape interval should be **one minute**, matching Coda Hale's reporter. Between scrapes, this process is the accumulator.

Last-seen age is a gauge Grafana can timeshift after the metrics are in Prometheus:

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

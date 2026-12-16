# grafana-relay

A metricsd/statsd-compatible **accumulator** in **one language (Go)**. Cron and scripts **mark** and **time**, then exit. This process holds the registry and forwards to Grafana.

This is a rewrite of [sethfitz/metricsd](https://github.com/sethfitz/metricsd) (Scala Graphite aggregator; twinforces contributed). Destination is Prometheus `/metrics`, not Graphite. MIT 2026 Pierce / twinforces.

## Why

A one-shot job cannot be a Coda Hale Metrics process. Meters and timers have to accumulate somewhere that stays up. In Coda Hale that somewhere flushed **once a minute** (`ScheduledReporter`). metricsd was the long-lived JVM that took UDP marks from scripts and reported on that minute. grafana-relay is the same role: ingest here, scrape `/metrics` on a **1m** interval (that scrape is the forward).

Timeshift on last-seen is a Grafana trick after the points exist:

```
time() - grafana_relay_last_unix
```

Alert example (1 hour stale):

```
time() - grafana_relay_last_unix > 3600
```

Do **not** use `timestamp(grafana_relay_last_unix)` for job staleness. That is Prometheus scrape time. It stays fresh while this process is up even if cron died. The gauge **value** is the last mark/time/counter.

Why-first notes: [docs/architecture/00-why.md](docs/architecture/00-why.md), [docs/architecture/CHOICES.md](docs/architecture/CHOICES.md).

## Run

```bash
cd /Users/pierce/Development/grafana-relay
go test ./...
go run ./cmd/grafana-relay
```

Flags and env (flags win):

| Flag | Env | Default |
|---|---|---|
| `-udp` | `GRAFANA_RELAY_UDP_ADDR` | `:8125` |
| `-http` | `GRAFANA_RELAY_HTTP_ADDR` | `:8080` |
| | `GRAFANA_RELAY_OTLP_URL` | reserved, ignored |

Binary:

```bash
go build -o grafana-relay ./cmd/grafana-relay
./grafana-relay -udp :8125 -http :8080
```

Point Prometheus at `http://127.0.0.1:8080/metrics` with `scrape_interval: 1m` (Coda Hale reporter period). Import [grafana/dashboards/job-heartbeats.json](grafana/dashboards/job-heartbeats.json).

## UDP (metricsd / statsd)

Newline-separated. Integer values. Default port **8125**.

```bash
echo "job.backup:1|m" | nc -u -w1 127.0.0.1 8125
echo "job.backup:244|ms" | nc -u -w1 127.0.0.1 8125
echo "job.backup:244|h" | nc -u -w1 127.0.0.1 8125
printf 'job.backup:1|m\njob.backup:244|ms\n' | nc -u -w1 127.0.0.1 8125
echo "job.backup:1|c" | nc -u -w1 127.0.0.1 8125   # optional counter
```

| Type | Line | Meaning |
|---|---|---|
| mark (meter) | `name:1\|m` | I ran |
| time | `name:244\|ms` or `name:244\|h` | duration, integer milliseconds |
| counter | `name:1\|c` | optional delta |

## HTTP (scripts, no JVM)

```bash
curl -sS -D- -o /dev/null -X POST http://127.0.0.1:8080/mark \
  -H 'Content-Type: application/json' \
  -d '{"name":"job.backup"}'

curl -sS -D- -o /dev/null -X POST http://127.0.0.1:8080/time \
  -H 'Content-Type: application/json' \
  -d '{"name":"job.backup","duration_ms":123}'

curl -sS http://127.0.0.1:8080/health
curl -sS http://127.0.0.1:8080/metrics
```

`POST` success is **204**. Bad names and JSON are **400**. Export/scrape errors must not fail `/mark` or UDP.

## Names

Allowed: `[A-Za-z0-9._-]`, length 1..128. Reject `/`, query strings, spaces, other punctuation. Use a stable job name (`job.backup`), never a run id.

## Metrics

- `grafana_relay_last_unix{name=}` gauge, Unix seconds of last accepted event
- `grafana_relay_marks_total{name=}`
- `grafana_relay_timer_seconds{name=}` histogram (wire is ms)
- `grafana_relay_counter_total{name=}`
- `grafana_relay_rejected_total{reason=}`

A job that has never marked has no series. Seed a mark at deploy if you need "never ran" as well as "stopped running."

## License

MIT. See [LICENSE](LICENSE).

# Canonical design choices (with why)

If this list and a later commit disagree, the later note plus git history win.

| Choice | Why | Refused |
|---|---|---|
| One language: Go | The accumulator is a static binary and `go test`. | Scala/JVM metricsd; a polyglot sidecar |
| Long-lived in-process registry | Scripts and cron run once and quit. Coda Hale Metrics only lived in a process that stayed up. | Expecting a one-shot job to flush its own meters |
| Prometheus scrape every **1 minute** | Coda Hale `ScheduledReporter` flushed once a minute. This scrape is that forward. | Treating scrape as optional; Graphite carbon as the default path |
| Last-seen **value** is Unix seconds (`grafana_relay_last_unix`) | After metrics land in Grafana, `time() - grafana_relay_last_unix` is job age. | Using `timestamp()` of the series (that is scrape time) |
| UDP `:8125` metricsd/statsd lines | Existing `nc` and statsd clients. Fire and forget from cron. | TCP-only; Graphite plaintext ingest |
| HTTP JSON `/mark` and `/time` | Scripts without a statsd library or JVM. | Wrapping the Scala daemon |
| In-process registry by default | Zero extra process. Scrape this daemon. | Requiring Grafana Agent / OTLP on day one |
| `GRAFANA_RELAY_OTLP_URL` reserved, unused | Keep the door for later without coupling ingest to export. | Crashing ingest when export is unset or fails |
| Separate `/metrics` handler, `ContinueOnError` | A bad gather must not take down `/mark` or UDP. | One handler that panics on export |
| Name charset `[A-Za-z0-9._-]`, max 128, no `/` | Job names, not run ids or URL paths. | Query strings, paths, Unicode, per-id labels |
| Mark, timer (`ms`/`h`), optional counter | metricsd meters and histograms cover "I ran" and "how long." | Gauges, delete commands, telnet management port |
| Integer milliseconds on the wire; histogram in seconds | Protocol stays metricsd; Prometheus convention is `_seconds`. | Float timers; Graphite histogram dump |
| No Kubernetes manifests | This is a laptop/server binary. | Helm, operators, three YAML languages |
| MIT 2026 Pierce / twinforces | Same shop as the metricsd contribution lineage; simple reuse. | Copying the metricsd BSD file as-is |

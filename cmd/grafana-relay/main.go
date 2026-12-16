// grafana-relay is the long-lived Metrics process for one-shot jobs.
// Scripts mark/time over UDP or HTTP and quit. This process accumulates
// and exposes Prometheus /metrics for a 1m scrape (Coda Hale reporter period).
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/twinforces/grafana-relay/internal/ingest"
	"github.com/twinforces/grafana-relay/internal/registry"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	log := slog.Default()
	udpAddr := flag.String("udp", env("GRAFANA_RELAY_UDP_ADDR", ":8125"), "UDP listen address (metricsd/statsd)")
	httpAddr := flag.String("http", env("GRAFANA_RELAY_HTTP_ADDR", ":8080"), "HTTP listen address (/mark /time /health /metrics)")
	flag.Parse()

	if url := os.Getenv("GRAFANA_RELAY_OTLP_URL"); url != "" {
		log.Warn("GRAFANA_RELAY_OTLP_URL is reserved for later; ingest stays in-process /metrics", "url", url)
	}

	prom := prometheus.NewRegistry()
	jobs := registry.New(prom)
	metrics := promhttp.HandlerFor(prom, promhttp.HandlerOpts{
		ErrorHandling: promhttp.ContinueOnError,
		ErrorLog:      slog.NewLogLogger(log.Handler(), slog.LevelError),
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pc, err := net.ListenPacket("udp", *udpAddr)
	if err != nil {
		log.Error("udp listen", "addr", *udpAddr, "err", err)
		os.Exit(1)
	}
	defer pc.Close()
	log.Info("udp listen", "addr", pc.LocalAddr().String())
	go func() {
		if err := ingest.ServePacket(ctx, pc, jobs, log); err != nil {
			log.Error("udp serve", "err", err)
		}
	}()

	srv := &http.Server{
		Addr:              *httpAddr,
		Handler:           ingest.NewMux(jobs, metrics),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Info("http listen", "addr", *httpAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http serve", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}

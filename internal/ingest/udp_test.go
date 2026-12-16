package ingest_test

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/twinforces/grafana-relay/internal/ingest"
	"github.com/twinforces/grafana-relay/internal/registry"
)

func TestUDPMarkAndTime(t *testing.T) {
	prom := prometheus.NewRegistry()
	fixed := time.Unix(1_700_000_000, 0).UTC()
	jobs := registry.NewWithClock(prom, func() time.Time { return fixed })

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = ingest.ServePacket(ctx, pc, jobs, nil) }()

	conn, err := net.Dial("udp", pc.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("job.backup:1|m\njob.backup:244|ms\n")); err != nil {
		t.Fatal(err)
	}

	want := `
# HELP grafana_relay_last_unix Unix time of the last mark, time, or counter for this name. Age in Grafana: time() - grafana_relay_last_unix
# TYPE grafana_relay_last_unix gauge
grafana_relay_last_unix{name="job.backup"} 1700000000
`
	deadline := time.Now().Add(2 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		lastErr = testutil.GatherAndCompare(prom, strings.NewReader(want), "grafana_relay_last_unix")
		if lastErr == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for UDP ingest: %v", lastErr)
}

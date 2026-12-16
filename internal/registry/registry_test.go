package registry

import (
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestValidName(t *testing.T) {
	ok := []string{"job.backup", "cron_nightly", "a", "A-Z.0-9_", strings.Repeat("n", 128)}
	for _, name := range ok {
		if err := ValidName(name); err != nil {
			t.Fatalf("accepted name %q should pass: %v", name, err)
		}
	}
	bads := map[string]error{
		"":                       ErrNameEmpty,
		strings.Repeat("n", 129): ErrNameTooLong,
		"job/backup":             ErrNameSlash,
		"job.backup?id=1":        ErrNameChars,
		"job.backup&x=1":         ErrNameChars,
		"job backup":             ErrNameChars,
		"job:backup":             ErrNameChars,
		"job/backup?foo=bar":     ErrNameSlash,
		"unicode-job-名前":         ErrNameChars,
	}
	for name, want := range bads {
		err := ValidName(name)
		if err == nil {
			t.Fatalf("name %q should fail", name)
		}
		if err != want {
			t.Fatalf("name %q: got %v want %v", name, err, want)
		}
	}
}

func TestMarkSetsLastUnix(t *testing.T) {
	prom := prometheus.NewRegistry()
	fixed := time.Unix(1_700_000_000, 0).UTC()
	r := NewWithClock(prom, func() time.Time { return fixed })
	if err := r.Mark("job.backup"); err != nil {
		t.Fatal(err)
	}
	want := `
# HELP grafana_relay_last_unix Unix time of the last mark, time, or counter for this name. Age in Grafana: time() - grafana_relay_last_unix
# TYPE grafana_relay_last_unix gauge
grafana_relay_last_unix{name="job.backup"} 1700000000
`
	if err := testutil.GatherAndCompare(prom, strings.NewReader(want), "grafana_relay_last_unix"); err != nil {
		t.Fatal(err)
	}
}

func TestTimeObservesSecondsAndTouches(t *testing.T) {
	prom := prometheus.NewRegistry()
	fixed := time.Unix(1_700_000_123, 0).UTC()
	r := NewWithClock(prom, func() time.Time { return fixed })
	if err := r.Time("job.backup", 244); err != nil {
		t.Fatal(err)
	}
	if err := r.Time("job.backup", -1); err != ErrDurationNeg {
		t.Fatalf("got %v", err)
	}
	last := testutil.ToFloat64(mustGauge(t, r.lastUnix, "job.backup"))
	if last != 1_700_000_123 {
		t.Fatalf("last unix %v", last)
	}
}

func TestCountTouchesLastSeen(t *testing.T) {
	prom := prometheus.NewRegistry()
	fixed := time.Unix(42, 0).UTC()
	r := NewWithClock(prom, func() time.Time { return fixed })
	if err := r.Count("job.backup", 3); err != nil {
		t.Fatal(err)
	}
	last := testutil.ToFloat64(mustGauge(t, r.lastUnix, "job.backup"))
	if last != 42 {
		t.Fatalf("last unix %v", last)
	}
	if err := r.Count("job.backup", -1); err != ErrCounterNeg {
		t.Fatalf("got %v", err)
	}
}

func TestRejectDoesNotCreateNameSeries(t *testing.T) {
	prom := prometheus.NewRegistry()
	r := New(prom)
	if err := r.Mark("job/backup?id=99"); err == nil {
		t.Fatal("expected reject")
	}
	if err := r.Mark(""); err == nil {
		t.Fatal("expected reject")
	}
	n, err := testutil.GatherAndCount(prom, "grafana_relay_last_unix")
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("rejected names must not create last_unix series, got %d", n)
	}
}

func mustGauge(t *testing.T, v *prometheus.GaugeVec, name string) prometheus.Gauge {
	t.Helper()
	g, err := v.GetMetricWithLabelValues(name)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

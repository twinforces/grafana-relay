package ingest_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/twinforces/grafana-relay/internal/ingest"
	"github.com/twinforces/grafana-relay/internal/registry"
)

func TestHTTPMarkTimeHealthMetrics(t *testing.T) {
	prom := prometheus.NewRegistry()
	fixed := time.Unix(1_700_000_000, 0).UTC()
	jobs := registry.NewWithClock(prom, func() time.Time { return fixed })
	metrics := promhttp.HandlerFor(prom, promhttp.HandlerOpts{ErrorHandling: promhttp.ContinueOnError})
	h := ingest.NewMux(jobs, metrics)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mark", strings.NewReader(`{"name":"job.backup"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("mark %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/time", strings.NewReader(`{"name":"job.backup","duration_ms":123}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("time %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "ok" {
		t.Fatalf("health %d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	if !strings.Contains(body, `grafana_relay_last_unix{name="job.backup"} 1.7e+09`) &&
		!strings.Contains(body, `grafana_relay_last_unix{name="job.backup"} 1700000000`) {
		t.Fatalf("metrics missing last_unix:\n%s", body)
	}
}

func TestHTTPRejectsQueryStringNames(t *testing.T) {
	prom := prometheus.NewRegistry()
	jobs := registry.New(prom)
	h := ingest.NewMux(jobs, http.NotFoundHandler())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mark", strings.NewReader(`{"name":"job/backup?id=1"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestExportFailureDoesNotBlockMark(t *testing.T) {
	jobs := registry.New(prometheus.NewRegistry())
	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "export boom", http.StatusInternalServerError)
	})
	h := ingest.NewMux(jobs, boom)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("metrics code %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mark", strings.NewReader(`{"name":"job.backup"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("mark after export fail %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health %d", rec.Code)
	}
}

func TestHTTPBadJSON(t *testing.T) {
	jobs := registry.New(prometheus.NewRegistry())
	h := ingest.NewMux(jobs, nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mark", strings.NewReader(`{`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

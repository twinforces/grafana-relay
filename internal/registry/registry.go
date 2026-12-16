// Package registry holds last-seen unix timestamps and Prometheus gauges.
// Names are the only label. Per-run ids do not belong here.
package registry

import (
	"errors"
	"regexp"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

const MaxNameLen = 128

var (
	ErrNameEmpty   = errors.New("name is empty")
	ErrNameTooLong = errors.New("name exceeds 128 characters")
	ErrNameSlash   = errors.New("name must not contain /")
	ErrNameChars   = errors.New("name must match [A-Za-z0-9._-]")
	ErrDurationNeg = errors.New("duration_ms must be >= 0")
	ErrCounterNeg  = errors.New("counter delta must be >= 0")
)

var allowedName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Registry is the in-process meter/timer store Grafana scrapes.
type Registry struct {
	now      func() time.Time
	lastUnix *prometheus.GaugeVec
	marks    *prometheus.CounterVec
	counters *prometheus.CounterVec
	timers   *prometheus.HistogramVec
	rejected *prometheus.CounterVec
}

func New(reg prometheus.Registerer) *Registry {
	return NewWithClock(reg, time.Now)
}

func NewWithClock(reg prometheus.Registerer, now func() time.Time) *Registry {
	if reg == nil {
		reg = prometheus.DefaultRegisterer
	}
	if now == nil {
		now = time.Now
	}
	r := &Registry{
		now: now,
		lastUnix: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "grafana_relay_last_unix",
			Help: "Unix time of the last mark, time, or counter for this name. Age in Grafana: time() - grafana_relay_last_unix",
		}, []string{"name"}),
		marks: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "grafana_relay_marks_total",
			Help: "Count of accepted mark events per name.",
		}, []string{"name"}),
		counters: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "grafana_relay_counter_total",
			Help: "Sum of accepted counter deltas per name.",
		}, []string{"name"}),
		timers: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "grafana_relay_timer_seconds",
			Help:    "Job durations. Protocol is integer milliseconds; this histogram is seconds.",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300},
		}, []string{"name"}),
		rejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "grafana_relay_rejected_total",
			Help: "Dropped ingest events. reason is empty, too_long, slash, chars, protocol, duration, or counter.",
		}, []string{"reason"}),
	}
	reg.MustRegister(r.lastUnix, r.marks, r.counters, r.timers, r.rejected)
	return r
}

// ValidName enforces the cardinality gate: ASCII job names, no paths or query strings.
func ValidName(name string) error {
	if name == "" {
		return ErrNameEmpty
	}
	if len(name) > MaxNameLen {
		return ErrNameTooLong
	}
	if containsSlash(name) {
		return ErrNameSlash
	}
	if !allowedName.MatchString(name) {
		return ErrNameChars
	}
	return nil
}

func containsSlash(name string) bool {
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			return true
		}
	}
	return false
}

func reason(err error) string {
	switch {
	case errors.Is(err, ErrNameEmpty):
		return "empty"
	case errors.Is(err, ErrNameTooLong):
		return "too_long"
	case errors.Is(err, ErrNameSlash):
		return "slash"
	case errors.Is(err, ErrNameChars):
		return "chars"
	case errors.Is(err, ErrDurationNeg):
		return "duration"
	case errors.Is(err, ErrCounterNeg):
		return "counter"
	default:
		return "other"
	}
}

func (r *Registry) gate(name string) error {
	err := ValidName(name)
	if err != nil {
		r.rejected.WithLabelValues(reason(err)).Inc()
		return err
	}
	return nil
}

func (r *Registry) touch(name string) {
	r.lastUnix.WithLabelValues(name).Set(float64(r.now().Unix()))
}

func (r *Registry) Mark(name string) error {
	if err := r.gate(name); err != nil {
		return err
	}
	r.touch(name)
	r.marks.WithLabelValues(name).Inc()
	return nil
}

func (r *Registry) Time(name string, durationMs int64) error {
	if err := r.gate(name); err != nil {
		return err
	}
	if durationMs < 0 {
		r.rejected.WithLabelValues("duration").Inc()
		return ErrDurationNeg
	}
	r.touch(name)
	r.timers.WithLabelValues(name).Observe(float64(durationMs) / 1000.0)
	return nil
}

func (r *Registry) Count(name string, delta int64) error {
	if err := r.gate(name); err != nil {
		return err
	}
	if delta < 0 {
		r.rejected.WithLabelValues("counter").Inc()
		return ErrCounterNeg
	}
	r.touch(name)
	if delta == 0 {
		return nil
	}
	r.counters.WithLabelValues(name).Add(float64(delta))
	return nil
}

func (r *Registry) RejectN(reasonLabel string, n int) {
	if n <= 0 {
		return
	}
	r.rejected.WithLabelValues(reasonLabel).Add(float64(n))
}

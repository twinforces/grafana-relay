package ingest

// Sink is the in-process registry. Export backends must not be on this path.
type Sink interface {
	Mark(name string) error
	Time(name string, durationMs int64) error
	Count(name string, delta int64) error
}

// Rejecter records protocol drops. Optional; UDP still works without it.
type Rejecter interface {
	RejectN(reason string, n int)
}

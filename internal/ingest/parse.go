package ingest

import (
	"fmt"
	"strconv"
	"strings"
)

// Kind is a metricsd/statsd metric type.
type Kind byte

const (
	KindUnknown Kind = iota
	KindMark
	KindTime
	KindCounter
)

// Metric is one parsed UDP line. Name validity is the registry's job.
type Metric struct {
	Name  string
	Kind  Kind
	Value int64
}

// ParsePacket splits newline-separated metricsd lines. Bad lines are counted, not fatal.
func ParsePacket(b []byte) (ok []Metric, bad int) {
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m, err := ParseLine(line)
		if err != nil {
			bad++
			continue
		}
		ok = append(ok, m)
	}
	return ok, bad
}

// ParseLine reads `name:value|type` with type m, ms, h, or c.
// An extra `|@sample` suffix is ignored (statsd sample rate is not applied).
func ParseLine(line string) (Metric, error) {
	colon := strings.IndexByte(line, ':')
	if colon <= 0 {
		return Metric{}, fmt.Errorf("protocol: missing name")
	}
	rest := line[colon+1:]
	pipe := strings.IndexByte(rest, '|')
	if pipe <= 0 {
		return Metric{}, fmt.Errorf("protocol: missing type")
	}
	name := line[:colon]
	valStr := rest[:pipe]
	typ := rest[pipe+1:]
	if i := strings.IndexByte(typ, '|'); i >= 0 {
		typ = typ[:i]
	}
	val, err := strconv.ParseInt(valStr, 10, 64)
	if err != nil {
		return Metric{}, fmt.Errorf("protocol: value must be integer")
	}
	var k Kind
	switch typ {
	case "m":
		k = KindMark
	case "ms", "h":
		k = KindTime
	case "c":
		k = KindCounter
	default:
		return Metric{}, fmt.Errorf("protocol: unknown type %q", typ)
	}
	if k == KindTime && val < 0 {
		return Metric{}, fmt.Errorf("protocol: duration must be >= 0")
	}
	return Metric{Name: name, Kind: k, Value: val}, nil
}

// Apply sends one metric to a sink. Name rejects come from the sink.
func Apply(sink Sink, m Metric) error {
	switch m.Kind {
	case KindMark:
		return sink.Mark(m.Name)
	case KindTime:
		return sink.Time(m.Name, m.Value)
	case KindCounter:
		return sink.Count(m.Name, m.Value)
	default:
		return fmt.Errorf("protocol: unknown kind")
	}
}

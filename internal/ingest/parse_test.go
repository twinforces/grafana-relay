package ingest

import (
	"testing"
)

func TestParseLine(t *testing.T) {
	cases := []struct {
		in      string
		name    string
		kind    Kind
		value   int64
		wantErr bool
	}{
		{in: "job.backup:1|m", name: "job.backup", kind: KindMark, value: 1},
		{in: "job.backup:244|ms", name: "job.backup", kind: KindTime, value: 244},
		{in: "job.backup:244|h", name: "job.backup", kind: KindTime, value: 244},
		{in: "job.backup:1|c", name: "job.backup", kind: KindCounter, value: 1},
		{in: "job.backup:3|c|@0.25", name: "job.backup", kind: KindCounter, value: 3},
		{in: "job.backup:1|g", wantErr: true},
		{in: ":1|m", wantErr: true},
		{in: "job.backup|m", wantErr: true},
		{in: "job.backup:x|m", wantErr: true},
		{in: "job.backup:-5|ms", wantErr: true},
	}
	for _, tc := range cases {
		m, err := ParseLine(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%q: expected error", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if m.Name != tc.name || m.Kind != tc.kind || m.Value != tc.value {
			t.Fatalf("%q: got %+v", tc.in, m)
		}
	}
}

func TestParsePacketMultiline(t *testing.T) {
	ok, bad := ParsePacket([]byte("job.backup:1|m\r\njob.backup:244|ms\nbadline\n\n"))
	if bad != 1 {
		t.Fatalf("bad=%d", bad)
	}
	if len(ok) != 2 {
		t.Fatalf("ok=%d", len(ok))
	}
	if ok[0].Kind != KindMark || ok[1].Kind != KindTime || ok[1].Value != 244 {
		t.Fatalf("got %+v", ok)
	}
}

type memSink struct {
	marks  map[string]int
	times  map[string][]int64
	counts map[string]int64
	errs   map[string]error
}

func (m *memSink) Mark(name string) error {
	if err := m.errs[name]; err != nil {
		return err
	}
	if m.marks == nil {
		m.marks = map[string]int{}
	}
	m.marks[name]++
	return nil
}

func (m *memSink) Time(name string, durationMs int64) error {
	if m.times == nil {
		m.times = map[string][]int64{}
	}
	m.times[name] = append(m.times[name], durationMs)
	return nil
}

func (m *memSink) Count(name string, delta int64) error {
	if m.counts == nil {
		m.counts = map[string]int64{}
	}
	m.counts[name] += delta
	return nil
}

func TestApply(t *testing.T) {
	s := &memSink{}
	if err := Apply(s, Metric{Name: "job.backup", Kind: KindMark, Value: 1}); err != nil {
		t.Fatal(err)
	}
	if err := Apply(s, Metric{Name: "job.backup", Kind: KindTime, Value: 244}); err != nil {
		t.Fatal(err)
	}
	if err := Apply(s, Metric{Name: "job.backup", Kind: KindCounter, Value: 2}); err != nil {
		t.Fatal(err)
	}
	if s.marks["job.backup"] != 1 || s.times["job.backup"][0] != 244 || s.counts["job.backup"] != 2 {
		t.Fatalf("sink %+v", s)
	}
}

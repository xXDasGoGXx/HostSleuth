package core

import (
	"strings"
	"testing"
	"time"
)

func TestPressureParser(t *testing.T) {
	for _, test := range []struct {
		text string
		want float64
		ok   bool
	}{
		{"some avg10=0.01 avg60=12.50 avg300=2.00 total=9\nfull avg60=0.10\n", 12.5, true},
		{"some avg60=0.00\n", 0, true},
		{"full avg60=2.00\n", 0, false},
		{"some avg60=NaN\n", 0, false},
		{"some avg60=101\n", 0, false},
		{"some avg10=0.00\n", 0, false},
	} {
		got, ok := parsePressure(strings.NewReader(test.text))
		if ok != test.ok || got.SomeAvg60 != test.want {
			t.Errorf("%q: %+v, %v", test.text, got, ok)
		}
	}
}

func TestPressureDiff(t *testing.T) {
	old := Snapshot{Pressure: map[string]PressureSample{"io": {SomeAvg60: 2}}}
	next := Snapshot{Pressure: map[string]PressureSample{"io": {SomeAvg60: 15}}}
	events := diffPressure(time.Unix(1, 0), old, next)
	if len(events) != 1 || events[0].Severity != "warning" || !strings.Contains(events[0].Summary, "io pressure") {
		t.Fatalf("threshold crossing: %+v", events)
	}
	if events := diffPressure(time.Unix(2, 0), next, next); len(events) != 0 {
		t.Fatalf("repeating stall: %+v", events)
	}
	if events := diffPressure(time.Unix(3, 0), next, Snapshot{}); len(events) != 0 {
		t.Fatalf("unknown must not report recovery: %+v", events)
	}
	if events := diffPressure(time.Unix(4, 0), next, old); len(events) != 1 || events[0].Severity != "info" {
		t.Fatalf("recovery: %+v", events)
	}
}

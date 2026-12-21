package core

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// PressureSample is kernel-wide PSI evidence, not per-container utilization.
// Missing resources are absent; zero means the kernel actually reported zero.
type PressureSample struct {
	SomeAvg60 float64 `json:"some_avg60"`
}

func collectPressure(dir string) map[string]PressureSample {
	result := map[string]PressureSample{}
	for _, resource := range []string{"cpu", "memory", "io"} {
		f, err := os.Open(filepath.Join(dir, resource))
		if err != nil {
			continue
		}
		sample, ok := parsePressure(io.LimitReader(f, 4096))
		f.Close()
		if ok {
			result[resource] = sample
		}
	}
	return result
}

func parsePressure(r io.Reader) (PressureSample, bool) {
	scan := bufio.NewScanner(r)
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) == 0 || fields[0] != "some" {
			continue
		}
		for _, field := range fields[1:] {
			if !strings.HasPrefix(field, "avg60=") {
				continue
			}
			value, err := strconv.ParseFloat(strings.TrimPrefix(field, "avg60="), 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
				return PressureSample{}, false
			}
			return PressureSample{SomeAvg60: value}, true
		}
	}
	return PressureSample{}, false
}

// These conservative, fixed thresholds are clues for incident correlation.
// They do not prove that pressure caused a container or service failure.
func diffPressure(at time.Time, oldSnap, newSnap Snapshot) []Event {
	if oldSnap.Host.BootID != "" && newSnap.Host.BootID != "" && oldSnap.Host.BootID != newSnap.Host.BootID {
		return nil
	}
	var events []Event
	for _, item := range []struct {
		resource  string
		threshold float64
	}{
		{"cpu", 25}, {"memory", 10}, {"io", 10},
	} {
		old, oldOK := oldSnap.Pressure[item.resource]
		now, nowOK := newSnap.Pressure[item.resource]
		if !oldOK || !nowOK {
			continue
		}
		aboveBefore, aboveNow := old.SomeAvg60 >= item.threshold, now.SomeAvg60 >= item.threshold
		if aboveBefore == aboveNow {
			continue
		}
		state, severity := "fell below", "info"
		if aboveNow {
			state, severity = "reached", "warning"
		}
		events = append(events, Event{At: at, Category: "system", Severity: severity,
			Summary: fmt.Sprintf("kernel %s pressure %s %.0f%% 60-second stall threshold (%.2f%%); correlate with incident evidence",
				item.resource, state, item.threshold, now.SomeAvg60)})
	}
	return events
}

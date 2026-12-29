package monitoring

import (
	"encoding/json"
	"testing"
)

func TestStealReportIncludesZero(t *testing.T) {
	for _, want := range []float64{0, 3.5} {
		data, err := json.Marshal(cpuReport{Steal: &want})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]float64
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		if got, ok := fields["steal"]; !ok || got != want {
			t.Fatalf("steal = %v, present = %v, want %v", got, ok, want)
		}
	}
}

func TestUnavailableStealIsOmitted(t *testing.T) {
	data, err := json.Marshal(cpuReport{})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if _, exists := fields["steal"]; exists {
		t.Fatalf("unavailable observation must be omitted: %s", data)
	}
}

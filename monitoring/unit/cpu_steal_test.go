package monitoring

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestStealSampler(t *testing.T) {
	var s stealSampler
	for _, tc := range []struct {
		name         string
		total, steal uint64
		want         float64
		known        bool
	}{
		{"warm-up", 100, 5, 0, false},
		{"real zero", 200, 5, 0, true},
		{"fraction", 400, 30, 12.5, true},
		{"unchanged", 400, 30, 0, false},
		{"total reset", 100, 2, 0, false},
		{"steal reset", 110, 1, 0, false},
		{"impossible delta", 115, 11, 0, false},
		{"full steal", 125, 21, 100, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := s.sample(tc.total, tc.steal)
			if (got != nil) != tc.known {
				t.Fatalf("sample availability = %v, want %v", got != nil, tc.known)
			}
			if got != nil && *got != tc.want {
				t.Errorf("sample = %v, want %v", *got, tc.want)
			}
		})
	}
}

func TestParseStealCounters(t *testing.T) {
	for _, tc := range []struct {
		line         string
		total, steal uint64
		ok           bool
	}{
		{"cpu 10 20 30 40 50 60 70 80 9000 9000", 360, 80, true},
		{"cpu 1 0 0 0 0 0 0 0", 1, 0, true},
		{"cpu0 1 2 3 4 5 6 7 8", 0, 0, false},
		{"cpu 1 2 3 4 5 6 7", 0, 0, false},
		{"cpu 1 2 3 4 5 6 7 -1", 0, 0, false},
		{"cpu 1 2 3 4 5 6 7 invalid", 0, 0, false},
		{"cpu 18446744073709551615 1 0 0 0 0 0 0", 0, 0, false},
		{"cpu 0 0 0 0 0 0 0 0", 0, 0, false},
		{"", 0, 0, false},
	} {
		total, steal, ok := parseStealCounters(tc.line)
		if total != tc.total || steal != tc.steal || ok != tc.ok {
			t.Errorf("parseStealCounters(%q) = (%d, %d, %v), want (%d, %d, %v)", tc.line, total, steal, ok, tc.total, tc.steal, tc.ok)
		}
	}
}

func TestStealSamplerDiscardsStaleBaseline(t *testing.T) {
	var s stealSampler
	s.sample(100, 5)
	s.at = time.Now().Add(-24 * time.Hour)
	if got := s.sample(200, 25); got != nil {
		t.Fatalf("stale sample = %v, want unavailable", *got)
	}
	if got := s.sample(300, 25); got == nil || *got != 0 {
		t.Fatal("sample following a new baseline must preserve real zero")
	}
}

type stealReadError struct{}

func (stealReadError) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestStealSamplerReadFailureResetsBaseline(t *testing.T) {
	for _, malformed := range []string{"", "cpu invalid"} {
		var s stealSampler
		s.sample(100, 5)
		if got := s.read(strings.NewReader(malformed)); got != nil || s.valid {
			t.Fatal("malformed reading did not reset the baseline")
		}
		if got := s.read(strings.NewReader("cpu 100 20 20 20 10 10 10 10")); got != nil {
			t.Fatal("first reading after failure must warm up")
		}
		if got := s.read(stealReadError{}); got != nil || s.valid {
			t.Fatal("I/O failure did not reset the baseline")
		}
	}
}

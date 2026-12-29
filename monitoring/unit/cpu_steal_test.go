package monitoring

import "testing"

func TestStealSampler(t *testing.T) {
	var s stealSampler
	for _, tc := range []struct {
		total, steal uint64
		want         float64
	}{
		{100, 5, 0}, {200, 5, 0}, {400, 30, 12.5},
		{400, 30, 0}, {100, 2, 0}, {110, 1, 0}, {115, 11, 100},
	} {
		if got := s.sample(tc.total, tc.steal); got != tc.want {
			t.Errorf("sample(%d, %d) = %v, want %v", tc.total, tc.steal, got, tc.want)
		}
	}
}

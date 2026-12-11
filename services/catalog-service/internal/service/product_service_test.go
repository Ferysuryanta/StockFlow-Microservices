package service

import "testing"

func TestCalculateTotalPages(t *testing.T) {
	tests := []struct {
		name      string
		totalData int64
		limit     int
		want      int64
	}{
		{name: "empty result", totalData: 0, limit: 10, want: 0},
		{name: "one partial page", totalData: 1, limit: 10, want: 1},
		{name: "exact page", totalData: 10, limit: 10, want: 1},
		{name: "next partial page", totalData: 11, limit: 10, want: 2},
		{name: "multiple pages", totalData: 25, limit: 10, want: 3},
		{name: "page count independent of current page", totalData: 25, limit: 10, want: 3},
		{name: "non-positive limit", totalData: 25, limit: 0, want: 0},
		{name: "negative total", totalData: -1, limit: 10, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateTotalPages(tt.totalData, tt.limit); got != tt.want {
				t.Fatalf("calculateTotalPages(%d, %d) = %d, want %d", tt.totalData, tt.limit, got, tt.want)
			}
		})
	}
}

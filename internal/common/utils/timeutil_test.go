package utils

import (
	"testing"
	"time"
)

func TestCalculateBackoff(t *testing.T) {
	for _, tt := range []struct {
		attempt int
		want    time.Duration
	}{
		{-1, 30 * time.Second},
		{2, 2 * time.Minute},
		{63, time.Hour},
		{100, time.Hour},
	} {
		if got := CalculateBackoff(tt.attempt, 30*time.Second, time.Hour); got != tt.want {
			t.Errorf("attempt %d: got %s, want %s", tt.attempt, got, tt.want)
		}
	}
}

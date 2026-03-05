package require

import (
	"slices"
	"testing"
)

func SlicesEqual[S ~[]E, E comparable](t *testing.T, want S, got S) {
	t.Helper()
	if !slices.Equal(want, got) {
		t.Errorf("expected values %v, got %v", want, got)
	}
}

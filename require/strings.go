package require

import (
	"testing"
)

func StringEmpty(t *testing.T, got string) {
	t.Helper()

	if got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func StringNotEmpty(t *testing.T, got string) {
	t.Helper()

	if got == "" {
		t.Errorf("expected non-empty value, got %q", got)
	}
}

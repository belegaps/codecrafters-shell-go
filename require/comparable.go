package require

import "testing"

func Equal[E comparable](t *testing.T, want E, got E) {
	t.Helper()
	if want != got {
		t.Errorf("expected value %v, got %v", want, got)
	}
}

func EqualM[E comparable](t *testing.T, want E, got E, msg string) {
	t.Helper()
	if want != got {
		t.Errorf("%s; expected %v, got %v", msg, want, got)
	}
}

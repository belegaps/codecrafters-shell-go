package require

import (
	"errors"
	"testing"
)

func NoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func Error(t *testing.T, want error, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected error; got nil")
	}

	if !errors.Is(want, err) {
		t.Fatalf("wanted error %v; got %v", want, err)
	}
}

package builtins

import (
	"errors"
	"testing"
)

func expectNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func expectErr(t *testing.T, expectedErr, err error) {
	t.Helper()
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected: %v; got: %v", expectedErr, err)
	}
}

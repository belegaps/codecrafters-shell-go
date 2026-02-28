package builtins

import (
	"testing"
)

func expectNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func expectErr(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error; got: nil")
	}
}

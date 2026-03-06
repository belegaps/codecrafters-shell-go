package require

import (
	"testing"
)

func NotNil(t *testing.T, ref any) {
	t.Helper()
	if ref == nil {
		t.Errorf("expected a non-nil pointer; got nil")
	}
}

package require

import "testing"

func True(t *testing.T, gotTrue bool) {
	if !gotTrue {
		t.Errorf("Expected true, got false")
	}
}

package builtins

import (
	"errors"
	"io"
	"testing"
)

func TestExit(t *testing.T) {
	err := Exit()
	if !errors.Is(err, io.EOF) {
		t.Errorf("Expected Exit(...) = %v, got %v", io.EOF, err)
	}
}

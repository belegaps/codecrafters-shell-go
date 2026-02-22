package builtins

import (
	"errors"
	"io"
	"testing"
)

func TestExit(t *testing.T) {
	err := Exit(nil, []string{}, noop)
	if !errors.Is(err, io.EOF) {
		t.Errorf("Expected Exit(...) = %v, got %v", io.EOF, err)
	}
}

func noop(_ string) (int, error) {
	return 0, nil
}

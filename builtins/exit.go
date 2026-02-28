package builtins

import "io"

func Exit() error {
	return io.EOF
}

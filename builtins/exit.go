package builtins

import "io"

func Exit(_ []string, _ PrintFn) error {
	return io.EOF
}

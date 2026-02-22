package builtins

import "io"

func Exit(_ map[string]string, _ []string, _ PrintFn) error {
	return io.EOF
}

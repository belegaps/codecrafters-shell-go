package builtins

import "github.com/codecrafters-io/shell-starter-go/ports/driven"

type BuiltinFn func(
	inout driven.ForInputOutput,
	env map[string]string,
	args []string,
) error

package builtins

import "github.com/codecrafters-io/shell-starter-go/adapters/driven"

type BuiltinFn func(
	env map[string]string,
	args []string,
	print PrintFn,
) error

var Builtins = map[string]BuiltinFn{}

func init() {
	Builtins["echo"] = Echo
	Builtins["exit"] = Exit
	Builtins["type"] = Type
	Builtins["pwd"] = func(env map[string]string, args []string, print PrintFn) error {
		return Pwd(driven.ForManagingCwdAdapter, print)
	}
	Builtins["cd"] = func(env map[string]string, args []string, print PrintFn) error {
		return Cd(driven.ForManagingCwdAdapter, print, args)
	}
}

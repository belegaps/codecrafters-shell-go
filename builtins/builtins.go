package builtins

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
}

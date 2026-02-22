package builtins

type BuiltinFn func(args []string, print PrintFn) error

var Builtins = map[string]BuiltinFn{
	"echo": Echo,
	"exit": Exit,
}

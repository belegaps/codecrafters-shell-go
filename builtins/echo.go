package builtins

import (
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type PrintFn func(string) (int, error)

func Echo(inout driven.ForInputOutput, args []string) error {
	stdout := inout.Stdout()

	var delim []byte
	for _, arg := range args {
		_, err := stdout.Write(delim)
		if err == nil {
			_, err = stdout.Write([]byte(arg))
		}
		if err != nil {
			return err
		}
		delim = []byte(" ")
	}

	_, err := stdout.Write([]byte("\n"))
	return err
}

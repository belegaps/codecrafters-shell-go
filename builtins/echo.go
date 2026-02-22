package builtins

import (
	"fmt"
	"strings"
)

type PrintFn func(string) (int, error)

func Echo(_ map[string]string, args []string, print PrintFn) error {
	_, err := print(fmt.Sprintf("%s\n", strings.Join(args, " ")))
	return err
}

package builtins

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func History(inout driven.ForInputOutput, history driven.ForKeepingHistory) error {
	stdout := inout.Stdout()
	for i, entry := range history.GetHistoryEntries() {
		out := fmt.Sprintf("%5d  %s\n", i+1, entry)
		_, err := stdout.Write([]byte(out))
		if err != nil {
			return err
		}
	}
	return nil
}

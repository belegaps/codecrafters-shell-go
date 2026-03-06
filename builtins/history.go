package builtins

import (
	"fmt"
	"strconv"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func History(inout driven.ForInputOutput, history driven.ForKeepingHistory, args []string) error {
	entries := history.GetHistoryEntries()

	offset := 1
	if len(args) > 0 {
		if n, err := strconv.Atoi(args[0]); err == nil {
			offset = len(entries) - n
		}
	}

	stdout := inout.Stdout()
	for i, entry := range entries[offset-1:] {
		out := fmt.Sprintf("%5d  %s\n", i+offset, entry)
		_, err := stdout.Write([]byte(out))
		if err != nil {
			return err
		}
	}
	return nil
}

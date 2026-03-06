package builtins

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func History(inout driven.ForInputOutput, history driven.ForKeepingHistory, args []string) error {
	entries := history.GetHistoryEntries()
	offset := 0

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-r":
			if i+1 >= len(args) {
				return fmt.Errorf("missing argument for `-r` option")
			}
			i++
			savedEntries, err := loadHistory(args[i])
			if err != nil {
				return err
			}

			for _, entry := range savedEntries {
				history.AddHistoryEntry(entry)
			}
			return nil
		}
	}

	if len(args) > 0 {
		if n, err := strconv.Atoi(args[0]); err == nil && n < len(entries) {
			offset = len(entries) - n
		}
	}

	stdout := inout.Stdout()
	for i, entry := range entries[offset:] {
		out := fmt.Sprintf("%5d  %s\n", i+offset+1, entry)
		_, err := stdout.Write([]byte(out))
		if err != nil {
			return err
		}
	}
	return nil
}

func loadHistory(historyFile string) ([]string, error) {
	contents, err := os.ReadFile(historyFile)
	if err != nil {
		return nil, err
	}

	var lines []string
	for _, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}

	return lines, nil
}

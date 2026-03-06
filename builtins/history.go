package builtins

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func History(inout driven.ForInputOutput, history driven.ForKeepingHistory, args []string) error {
	options, err := parseArgs(args)
	if err != nil {
		return err
	}

	if fname, found := options["r"]; found {
		entries, err := loadHistory(fname.(string))
		if err != nil {
			return err
		}

		for _, entry := range entries {
			history.AddHistoryEntry(entry)
		}
		return nil
	}

	if fname, found := options["w"]; found {
		return saveHistory(history.GetHistoryEntries(), fname.(string))
	}

	if fname, found := options["a"]; found {
		return appendHistory(history.GetHistoryEntries(), fname.(string))
	}

	entries := history.GetHistoryEntries()
	offset := 0
	if count, found := options["num"]; found {
		offset = len(entries) - count.(int)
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

func saveHistory(history []string, fname string) error {
	return writeHistory(history, fname, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
}

func appendHistory(history []string, fname string) error {
	return writeHistory(history, fname, os.O_WRONLY|os.O_CREATE|os.O_APPEND)
}

func writeHistory(history []string, file string, mode int) error {
	f, err := os.OpenFile(file, mode, 0644)
	if err != nil {
		return err
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	for _, line := range history {
		_, err = f.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}

func parseArgs(args []string) (map[string]any, error) {
	options := map[string]any{}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			for _, ch := range arg[1:] {
				switch ch {
				case 'r', 'w', 'a':
					if i+1 >= len(args) {
						return nil, fmt.Errorf("missing argument for `-%c` option", ch)
					}
					i += 1
					options[string(ch)] = args[i]
				default:
					return nil, fmt.Errorf("unknown option `-%q`", ch)
				}
			}
		} else {
			if _, found := options["num"]; found {
				return nil, fmt.Errorf("only one argument supported")
			}

			num, err := strconv.Atoi(arg)
			if err != nil {
				return nil, err
			}
			options["num"] = num
		}
	}

	return options, nil
}

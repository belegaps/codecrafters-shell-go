package builtins

import (
	"fmt"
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
		return history.ReadHistory(fname.(string))
	}

	if fname, found := options["w"]; found {
		return history.WriteHistory(fname.(string))
	}

	if fname, found := options["a"]; found {
		return history.UpdateHistory(fname.(string))
	}

	entries := history.GetHistoryEntries()
	offset := 0
	if count, found := options["num"]; found {
		offset = len(entries) - count.(int)
	}

	return listHistory(inout, entries, offset)
}

func listHistory(inout driven.ForInputOutput, entries []string, offset int) error {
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

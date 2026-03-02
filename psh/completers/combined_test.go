package completers

import (
	"strings"
	"testing"

	"github.com/chzyer/readline"
)

func TestCombinedCompleter(t *testing.T) {
	one := cmpl{[]string{"one", "two"}}
	two := cmpl{[]string{"three", "four"}}

	combined := CombinedCompleter(one, two)

	completions, _ := combined.Do([]rune{'t'}, 1)
	if len(completions) != 2 {
		t.Errorf("expected 2 completions, got %q", completions)
	}
}

func TestRemovingDuplicates(t *testing.T) {
	one := cmpl{[]string{"echo", "exit"}}
	two := cmpl{[]string{"done", "echo"}}

	combined := CombinedCompleter(one, two)

	completions, _ := combined.Do([]rune("ech"), 3)
	if len(completions) != 1 {
		t.Errorf("expected single completion, got %q", completions)
	}
}

type cmpl struct {
	commands []string
}

func (c cmpl) Do(runes []rune, pos int) (newLine [][]rune, length int) {
	prefix := string(runes[:pos])

	for _, cmd := range c.commands {
		if strings.HasPrefix(cmd, prefix) {
			newLine = append(newLine, []rune(cmd))
		}
	}

	return newLine, pos
}

var _ readline.AutoCompleter = &cmpl{}

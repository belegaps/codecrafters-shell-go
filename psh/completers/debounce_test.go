package completers

import "testing"

func TestDebouncePassthrough(t *testing.T) {
	delegate := &cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}
	completer := DebounceCompleter(delegate)

	newLine, _ := completer.Do([]rune("gop"), 3)
	if len(newLine) != 1 {
		t.Errorf("expected 1 new line, got %q", newLine)
	}
}

func TestDebounce(t *testing.T) {
	delegate := &cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}
	completer := DebounceCompleter(delegate)

	newLine, _ := completer.Do([]rune("go"), 2)
	if len(newLine) != 0 {
		t.Errorf("expected first completion to be empty, got %q", newLine)
	}

	newLine, _ = completer.Do([]rune("go"), 2)
	if len(newLine) != 2 {
		t.Errorf("expected second completion to return 2, got %q", newLine)
	}
}

func TestDebounceChange(t *testing.T) {
	delegate := &cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}
	completer := DebounceCompleter(delegate)

	newLine, _ := completer.Do([]rune("go"), 2)
	if len(newLine) != 0 {
		t.Errorf("expected first completion to be empty, got %q", newLine)
	}

	newLine, _ = completer.Do([]rune("git"), 3)
	if len(newLine) != 0 {
		t.Errorf("expected changed completion to be empty, got %q", newLine)
	}
}

func TestDebounceReset(t *testing.T) {
	delegate := &cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}
	completer := DebounceCompleter(delegate)

	newLine, _ := completer.Do([]rune("go"), 2)
	if len(newLine) != 0 {
		t.Errorf("expected first completion to be empty, got %q", newLine)
	}

	newLine, _ = completer.Do([]rune("tsc"), 3)
	if len(newLine) != 0 {
		t.Errorf("expected completion to return no entries, got %q", newLine)
	}

	newLine, _ = completer.Do([]rune("go"), 2)
	if len(newLine) != 0 {
		t.Errorf("expected first completion to be empty, got %q", newLine)
	}
}

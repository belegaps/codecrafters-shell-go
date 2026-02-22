package builtins

import "testing"

func TestBuiltinType(t *testing.T) {

	expect := func(output string) (int, error) {
		t.Helper()
		if output != "echo is a shell builtin\n" {
			t.Errorf("expected 'echo is a shell builtin'; got %q", output)
		}
		return 0, nil
	}

	err := Type([]string{"echo"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}
}

func TestNonBuiltinType(t *testing.T) {

	expect := func(output string) (int, error) {
		t.Helper()
		if output != "xyz: not found\n" {
			t.Errorf("expected 'xyz: not found\\n'; got %q", output)
		}
		return 0, nil
	}

	err := Type([]string{"xyz"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}
}

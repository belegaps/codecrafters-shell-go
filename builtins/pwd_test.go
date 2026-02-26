package builtins

import (
	"testing"
)

func TestPwd(t *testing.T) {
	forcwd := workingDir{
		cwd: "/tmp",
	}

	var output []string
	err := Pwd(&forcwd, func(value string) (int, error) {
		output = append(output, value)
		return len(value), nil
	})
	expectNoErr(t, err)

	if len(output) != 1 {
		t.Errorf("output = %v; want %v", output, []string{forcwd.cwd})
	}

	if output[0] != "/tmp\n" {
		t.Errorf("expected '%s\\n'; got %v", forcwd.cwd, output)
	}
}

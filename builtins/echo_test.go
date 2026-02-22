package builtins

import (
	"io"
	"testing"
)

func TestEcho(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		validate func(t *testing.T, value string) (int, error)
		wantErr  bool
	}{
		{name: "Simple output", args: []string{"Hello, world!"}, validate: expect("Hello, world!\n"), wantErr: false},
		{name: "Split arguments", args: []string{"Hello", "world"}, validate: expect("Hello world\n"), wantErr: false},
		{name: "Failing output", args: []string{"a", "b", "c"}, validate: fail(), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Echo(nil, tt.args, func(output string) (int, error) { return tt.validate(t, output) })
			if (err != nil) != tt.wantErr {
				t.Errorf("echo() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func expect(want string) func(t *testing.T, output string) (int, error) {
	return func(t *testing.T, output string) (int, error) {
		t.Helper()

		if output != want {
			t.Errorf("expected \"%s\", got \"%s\"", want, output)
		}

		return 0, nil
	}
}

func fail() func(t *testing.T, output string) (int, error) {
	return func(t *testing.T, output string) (int, error) {
		t.Helper()

		return 0, io.EOF
	}
}

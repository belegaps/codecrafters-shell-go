package builtins

import (
	"fmt"
	"os"
	"path"
	"strings"
	"testing"
)

func TestBuiltinType(t *testing.T) {

	expect := func(output string) (int, error) {
		t.Helper()
		if output != "echo is a shell builtin\n" {
			t.Errorf("expected 'echo is a shell builtin'; got %q", output)
		}
		return 0, nil
	}

	err := Type(nil, []string{"echo"}, expect)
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

	err := Type(nil, []string{"xyz"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}
}

func TestExternalCommand(t *testing.T) {
	tempDir := t.TempDir()
	binDir := path.Join(tempDir, "bin")
	testCommand := path.Join(binDir, "test")

	err := os.Mkdir(binDir, 0755)
	if err == nil {
		err = os.WriteFile(testCommand, []byte("#!/bin/bash"), 0755)
	}

	if err != nil {
		t.Fatal("unable to set up test environment:", err)
	}

	env := map[string]string{
		"PATH": binDir,
	}

	expect := func(output string) (int, error) {
		t.Helper()
		if output != fmt.Sprintf("test is %s\n", testCommand) {
			t.Errorf("expected 'test is %s\\n'; got %q", testCommand, output)
		}
		return 0, nil
	}

	err = Type(env, []string{"test"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}
}

func TestMultiPartPath(t *testing.T) {
	tempDir := t.TempDir()
	oneDir := path.Join(tempDir, "one")
	twoDir := path.Join(tempDir, "two")

	for _, dir := range []string{oneDir, twoDir} {
		err := os.Mkdir(dir, 0755)
		if err != nil {
			t.Fatal("unable to set up test environment:", err)
		}
	}

	env := map[string]string{
		"PATH": strings.Join([]string{oneDir, twoDir}, ":"),
	}

	twoCommand := path.Join(twoDir, "cmd")
	err := os.WriteFile(twoCommand, []byte("#!/bin/bash"), 0755)
	if err != nil {
		t.Fatal("unable to set up test environment:", err)
	}

	var outputs []string

	expect := func(output string) (int, error) {
		t.Helper()
		outputs = append(outputs, output)
		return 0, nil
	}

	err = Type(env, []string{"cmd"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}

	if len(outputs) != 1 {
		t.Fatalf("expected 1 output; got %d", len(outputs))
	}

	if outputs[0] != fmt.Sprintf("cmd is %s\n", twoCommand) {
		t.Errorf("expected 'cmd is %s\\n'; got %q", twoCommand, outputs[0])
	}
}

func TestMultiMatches(t *testing.T) {
	tempDir := t.TempDir()
	oneDir := path.Join(tempDir, "one")
	twoDir := path.Join(tempDir, "two")

	for _, dir := range []string{oneDir, twoDir} {
		err := os.Mkdir(dir, 0755)
		if err != nil {
			t.Fatal("unable to set up test environment:", err)
		}
	}

	env := map[string]string{
		"PATH": strings.Join([]string{oneDir, twoDir}, ":"),
	}

	oneCommand := path.Join(oneDir, "cmd")
	twoCommand := path.Join(twoDir, "cmd")

	for _, commandPath := range []string{oneCommand, twoCommand} {
		err := os.WriteFile(commandPath, []byte("#!/bin/bash"), 0755)
		if err != nil {
			t.Fatal("unable to set up test environment:", err)
		}
	}

	var outputs []string

	expect := func(output string) (int, error) {
		t.Helper()
		outputs = append(outputs, output)
		return 0, nil
	}

	err := Type(env, []string{"cmd"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}

	if len(outputs) != 1 {
		t.Fatalf("expected 1 output; got %d", len(outputs))
	}

	if outputs[0] != fmt.Sprintf("cmd is %s\n", oneCommand) {
		t.Errorf("expected 'cmd is %s\\n'; got %q", oneCommand, outputs[0])
	}
}

func TestNotFound(t *testing.T) {
	tempDir := t.TempDir()
	oneDir := path.Join(tempDir, "one")
	twoDir := path.Join(tempDir, "two")

	for _, dir := range []string{oneDir, twoDir} {
		err := os.Mkdir(dir, 0755)
		if err != nil {
			t.Fatal("unable to set up test environment:", err)
		}
	}

	env := map[string]string{
		"PATH": strings.Join([]string{oneDir, twoDir}, ":"),
	}

	var outputs []string

	expect := func(output string) (int, error) {
		t.Helper()
		outputs = append(outputs, output)
		return 0, nil
	}

	err := Type(env, []string{"cmd"}, expect)
	if err != nil {
		t.Errorf("expected nil; got %v", err)
	}

	if len(outputs) != 1 {
		t.Fatalf("expected 1 output; got %d", len(outputs))
	}

	if outputs[0] != "cmd: not found\n" {
		t.Errorf("expected 'cmd: not found\\n'; got %q", outputs[0])
	}
}

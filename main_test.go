package main

import (
	"errors"
	"strings"
	"testing"
)

// Only error paths are tested here: valid arguments start the server.
func TestRunRejectsBadArguments(t *testing.T) {
	tests := []struct {
		args []string
		want string // part of the error message; "" means errBadUsage
	}{
		{[]string{"--port", "0"}, "between 1 and 65535"},
		{[]string{"--port", "70000"}, "between 1 and 65535"},
		{[]string{"--ip", "not-an-ip"}, "not an IPv4 address"},
		{[]string{"--ip", "fe80::1"}, "not an IPv4 address"},
		{[]string{"extra"}, "unexpected argument"},
		{[]string{"--bogus"}, ""},
		{[]string{"--port", "abc"}, ""},
	}
	for _, tt := range tests {
		err := run(tt.args)
		switch {
		case err == nil:
			t.Errorf("run(%q) succeeded, want an error", tt.args)
		case tt.want == "" && !errors.Is(err, errBadUsage):
			t.Errorf("run(%q) = %v, want errBadUsage", tt.args, err)
		case tt.want != "" && !strings.Contains(err.Error(), tt.want):
			t.Errorf("run(%q) = %v, want it to mention %q", tt.args, err, tt.want)
		}
	}
}

func TestRunVersionAndHelp(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"--help"}, {"-h"}} {
		if err := run(args); err != nil {
			t.Errorf("run(%q) = %v, want nil", args, err)
		}
	}
}

func TestChooseIPFlag(t *testing.T) {
	host, others, err := chooseIP("192.168.1.50")
	if err != nil || host != "192.168.1.50" || len(others) != 0 {
		t.Errorf("got %q %v %v", host, others, err)
	}
}

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name, linked, module, want string
	}{
		{"makefile wins", "0.1.0", "v9.9.9", "0.1.0"},
		{"makefile dirty build", "0.1.0-1-ga5cac6a-dirty", "(devel)", "0.1.0-1-ga5cac6a-dirty"},
		{"go install at a tag", "dev", "v0.1.0", "0.1.0"},
		{"go build after a tag", "dev", "v0.1.1-0.20261218095355-a5cac6a7dcdb", "0.1.1-0.20261218095355-a5cac6a7dcdb"},
		{"go build with local changes", "dev", "v0.1.0+dirty", "0.1.0+dirty"},
		{"go run", "dev", "(devel)", "dev"},
		{"no module version", "dev", "", "dev"},
	}
	for _, tt := range tests {
		if got := resolveVersion(tt.linked, tt.module); got != tt.want {
			t.Errorf("%s: resolveVersion(%q, %q) = %q, want %q", tt.name, tt.linked, tt.module, got, tt.want)
		}
	}
}

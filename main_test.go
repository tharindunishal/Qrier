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

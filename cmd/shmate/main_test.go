package main

import (
	"testing"

	"github.com/slymanmrcan/shmate/internal/app"
)

func TestLaunchModes(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want app.Mode
	}{
		{nil, app.ModeInteractive},
		{[]string{"--safe"}, app.ModeSafe},
		{[]string{"--production"}, app.ModeProduction},
		{[]string{"--safe", "--production"}, app.ModeProduction},
		{[]string{"--production", "--safe"}, app.ModeProduction},
	} {
		if got, err := parseMode(tc.args); err != nil || got != tc.want {
			t.Errorf("parseMode(%q) = %v, %v, want %v", tc.args, got, err, tc.want)
		}
	}
	for _, args := range [][]string{{"--prodution"}, {"--safe=false"}, {"--safe", "echo"}, {"--production", "--shell"}} {
		if _, err := parseMode(args); err == nil {
			t.Errorf("unexpectedly accepted %q", args)
		}
	}
}

func TestNestedLaunchReturnsBeforeTerminalSetup(t *testing.T) {
	t.Setenv("SHMATE_ACTIVE", "1")
	t.Setenv("SHELL", "/no-such-shell")
	if err := run(); err != nil {
		t.Fatalf("nested launch should return to the existing shell: %v", err)
	}
}

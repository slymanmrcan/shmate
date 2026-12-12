package main

import "testing"

func TestNestedLaunchReturnsBeforeTerminalSetup(t *testing.T) {
	t.Setenv("SHMATE_ACTIVE", "1")
	t.Setenv("SHELL", "/no-such-shell")
	if err := run(); err != nil {
		t.Fatalf("nested launch should return to the existing shell: %v", err)
	}
}

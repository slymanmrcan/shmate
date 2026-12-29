package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGhosttyRule(t *testing.T) {
	const host = "demo.example"
	const binary = "/Users/demo/My Tools/shmate"
	for _, bad := range []string{"", "*", "demo,other", "-i", "!other", "demo exec true", "demo\nHost *", "user@demo", "demo%h"} {
		if _, err := ghosttyBlock(bad, binary); err == nil {
			t.Errorf("accepted host %q", bad)
		}
	}
	for _, bad := range []string{"relative", "/a' ; false", "/b%h", "/c\nexec true", "/$HOME/x", "/test\""} {
		if _, err := ghosttyBlock(host, bad); err == nil {
			t.Errorf("accepted helper %q", bad)
		}
	}
	const old = "Host *\n    ServerAliveInterval 60"
	block, err := ghosttyBlock(host, binary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := editGhostty(old, host, block, true)
	if err != nil || got != old+block {
		t.Fatal("lost SSH settings", err)
	}
	again, err := editGhostty(got, host, block, true)
	if err != nil || again != got {
		t.Fatal("duplicate rule", err)
	}
	moved, _ := ghosttyBlock(host, "/opt/new/shmate")
	next, err := editGhostty(got, host, moved, true)
	if err != nil || next != old+moved {
		t.Fatal("could not refresh helper path", err)
	}
	for _, bad := range []string{got + block, strings.TrimSuffix(got, "\n"), strings.Replace(got, "RequestTTY yes", "RequestTTY no", 1)} {
		if _, err := editGhostty(bad, host, moved, false); err == nil {
			t.Fatal("modified an ambiguous rule")
		}
	}
	if back, err := editGhostty(next, host, block, false); err != nil || back != old {
		t.Fatal("lost SSH config after removing rule", err)
	}
}

func TestGhosttyOpenSSH(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS SSH client")
	}
	// No real config, local command, or connection. Simulate a matching
	// Ghostty surface even in the headless test runner.
	const binary = "/usr/bin/true"
	const host = "demo.invalid"
	block, err := ghosttyBlock(host, binary)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("GHOSTTY_SURFACE_ID", "0x0000000000000001")
	support := exec.Command("/usr/bin/ssh", "-G", "-F", "/dev/stdin", host)
	support.Stdin = strings.NewReader("Match sessiontype shell\n")
	if support.Run() != nil {
		t.Skip("OpenSSH lacks Match sessiontype")
	}
	if err := checkGhosttyConfig(host, binary, block); err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{"PermitLocalCommand no", "LocalCommand echo other", "ControlMaster auto", "ControlPath /tmp/other", "RemoteCommand echo other"} {
		if checkGhosttyConfig(host, binary, "Host *\n  "+setting+"\n"+block) == nil {
			t.Errorf("accepted conflicting %q", setting)
		}
	}
	for _, args := range [][]string{{host, "uptime"}, {"other.invalid"}, {"-N", host}, {"-s", host, "sftp"}} {
		cmd := exec.Command("/usr/bin/ssh", append([]string{"-G", "-F", "/dev/stdin"}, args...)...)
		cmd.Stdin = strings.NewReader(block)
		out, err := cmd.Output()
		if err != nil || strings.Contains(string(out), "ghostty-split") || strings.Contains(string(out), "SHMATE_DISABLE") {
			t.Fatalf("unexpected SSH match for %v: %v", args, err)
		}
	}
}

func TestGhosttySocket(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS SSH client")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", dir+"/")
	t.Setenv("TERM_PROGRAM", "ghostty")
	t.Setenv("GHOSTTY_SURFACE_ID", "0x123456789abcdef0")
	if ghosttySocket() != filepath.Join(dir, "shmate-0x123456789abcdef0") {
		t.Fatal("missing per-terminal socket")
	}
	t.Setenv("SHMATE_CONTROL_PATH", ghosttySocket())
	if run("panel", "right") == nil {
		t.Fatal("allowed main terminal to close itself")
	}
	t.Setenv("GHOSTTY_SURFACE_ID", "../path")
	if ghosttySocket() != "" {
		t.Fatal("unsafe surface ID")
	}
	t.Setenv("GHOSTTY_SURFACE_ID", "0x123456789abcdef0")
	if err := os.Chmod(dir, 0755); err != nil || ghosttySocket() != "" {
		t.Fatal("accepted shared directory")
	}
}

func TestSharedShellLookup(t *testing.T) {
	proc := t.TempDir()
	shell, err := os.Stat("/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	task := filepath.Join(proc, "4/task/4")
	if err := os.MkdirAll(task, 0700); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"5", "6", "7", "8"} {
		path := filepath.Join(proc, id)
		if err := os.MkdirAll(filepath.Join(path, "fd"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("/bin/sh", filepath.Join(path, "exe")); err != nil {
			t.Fatal(err)
		}
		if id != "8" {
			if err := os.Symlink("/dev/pts/1", filepath.Join(path, "fd/0")); err != nil {
				t.Fatal(err)
			}
		}
	}
	for children, want := range map[string]int{"5 6 8": 6, "5 6 7": 0, "5 8": 0, "5 7 9": 7} {
		if err := os.WriteFile(filepath.Join(task, "children"), []byte(children), 0600); err != nil {
			t.Fatal(err)
		}
		if got, _ := loginShell(proc, 4, 5, shell); got != want {
			t.Errorf("children %q: got %d, want %d", children, got, want)
		}
	}
	t.Setenv("SSH_TTY", "")
	for _, args := range [][]string{{"--panel", "right"}, {"--panel", "invalid"}, {"--safe", "bottom"}, {"--panel", "bottom", "--production"}} {
		if run(args...) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSSHProfileRoundTrip(t *testing.T) {
	for _, profile := range []string{".bash_profile", ".bash_login", ".profile", ".zlogin"} {
		t.Run(profile, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("SHELL", "/bin/bash")
			t.Setenv("SHMATE_ACTIVE", "1")
			if profile == ".zlogin" {
				home = t.TempDir()
				t.Setenv("SHELL", "/bin/zsh")
				t.Setenv("ZDOTDIR", home)
			} else if profile != ".profile" {
				if err := os.WriteFile(filepath.Join(home, ".profile"), []byte("# lower"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			const original = "# custom\nexport GREETING='hello'"
			path := filepath.Join(home, profile)
			if err := os.WriteFile(path, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := run("--enable-ssh"); err != nil {
					t.Fatal(err)
				}
			}
			got, meta, err := readProfile(path)
			if err != nil || !strings.HasPrefix(got, original) || strings.Count(got, sshBegin) != 1 || meta.Mode().Perm() != 0600 {
				t.Fatalf("unexpected managed profile %q, %v", got, err)
			}
			for range 2 {
				if err := run("--disable-ssh"); err != nil {
					t.Fatal(err)
				}
			}
			if got, _, err := readProfile(path); err != nil || got != original {
				t.Fatalf("lost profile contents %q, %v", got, err)
			}
		})
	}
}

func TestSSHNewProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	path := filepath.Join(home, ".profile")
	for _, args := range [][]string{{"--enable-ssh", "--safe"}, {"--production", "--disable-ssh"}, {"--enable-ssh", "--disable-ssh"}} {
		if err := run(args...); err == nil {
			t.Fatalf("accepted mixed options %v", args)
		}
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid invocation wrote a profile")
	}
	if err := run("--enable-ssh"); err != nil {
		t.Fatal(err)
	}
	if _, meta, err := readProfile(path); err != nil || meta == nil || meta.Mode().Perm() != 0600 {
		t.Fatal("expected a private .profile")
	}
	if err := run("--disable-ssh"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left an empty generated profile behind")
	}
}

func TestSSHManagedBlock(t *testing.T) {
	const path = "/home/user's bin/shmate"
	for _, shell := range []string{"bash", "zsh"} {
		block, _, err := editProfile("", shell, path, true)
		if err != nil || !strings.Contains(block, "'/home/user'\\''s bin/shmate'") {
			t.Fatalf("bad executable quoting: %q, %v", block, err)
		}
		for _, bad := range []string{block + block, strings.Replace(block, sshEnd, "", 1), strings.Replace(block, "case $-", "# user edit\ncase $-", 1)} {
			if _, _, err := editProfile(bad, shell, "", false); err == nil {
				t.Fatal("accepted duplicate or modified hook")
			}
		}
		updated, _, err := editProfile(block+"export EXTRA=1\n", shell, "/new/shmate", false)
		if err != nil || strings.Contains(updated, "user") || !strings.Contains(updated, "/new/shmate") {
			t.Fatal("did not update moved executable")
		}
		got, remove, err := editProfile(updated, shell, "", false)
		if err != nil || remove || got != "export EXTRA=1\n" {
			t.Fatal("lost later user edits")
		}
	}
}

func TestSSHRefusesUnsafeProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	path := filepath.Join(home, ".bash_profile")
	target := filepath.Join(home, "untouched")
	if err := os.WriteFile(target, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, link := range []func(string, string) error{os.Symlink, os.Link} {
		if err := link(target, path); err != nil {
			t.Fatal(err)
		}
		if run("--enable-ssh") == nil {
			t.Fatal("accepted linked profile")
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "original" {
		t.Fatal("changed link target")
	}
	if err := os.WriteFile(path, []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}
	old, meta, err := readProfile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("after"), 0600); err != nil {
		t.Fatal(err)
	}
	if saveProfile(path, meta, old, "overwritten", false) == nil {
		t.Fatal("overwrote a concurrent change")
	}
	t.Setenv("SHELL", "/usr/bin/fish")
	if run("--enable-ssh") == nil {
		t.Fatal("unexpected support for unknown startup syntax")
	}
}

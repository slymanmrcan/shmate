package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed ghostty.applescript
var ghosttyScript string

// No host, remote username, or server output is interpolated into either
// command. OpenSSH expands the local surface ID inside a private directory.
const remoteLogin = `if [ -t 0 ]; then exec env SHMATE_DISABLE=1 "$SHELL" -il; else exec "$SHELL" -l; fi`

func ghosttyBlock(host, binary string) (string, error) {
	if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`).MatchString(host) {
		return "", errors.New("use a single SSH host or alias, without user@, options or wildcards")
	}
	if !filepath.IsAbs(binary) || !regexp.MustCompile(`^[/A-Za-z0-9._+ -]+$`).MatchString(binary) {
		return "", errors.New("install shmate at a stable absolute path without shell metacharacters")
	}
	return fmt.Sprintf(`
# >>> shmate Ghostty %[1]s >>>
Match originalhost %[1]s sessiontype shell exec "'%[2]s' ghostty-check"
    ControlMaster yes
    ControlPath ${TMPDIR}/shmate-${GHOSTTY_SURFACE_ID}
    ControlPersist no
    PermitLocalCommand yes
    LocalCommand exec '%[2]s' ghostty-split
    RequestTTY yes
    RemoteCommand %[3]s
Match all
# <<< shmate Ghostty %[1]s <<<
`, host, binary, remoteLogin), nil
}

func configureGhostty(host string, enable bool) error {
	if runtime.GOOS != "darwin" {
		return errors.New("configure Ghostty on your Mac")
	}
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	block, err := ghosttyBlock(host, binary)
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return errors.New("Ghostty setup requires an absolute HOME")
	}
	dir := filepath.Join(home, ".ssh")
	if enable {
		if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	meta, err := os.Lstat(dir)
	if !enable && os.IsNotExist(err) {
		return nil
	}
	if err != nil || !meta.IsDir() || int(meta.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() || meta.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("expected a private directory owned by this user: %s", dir)
	}
	path := filepath.Join(dir, "config")
	old, meta, err := readProfile(path)
	if err != nil {
		return err
	}
	next, err := editGhostty(old, host, block, enable)
	if err != nil || next == old {
		return err
	}
	if enable {
		if err := checkGhosttyConfig(host, binary, next); err != nil {
			return err
		}
	}
	if err := saveProfile(path, meta, old, next, false); err != nil {
		return err
	}
	fmt.Printf("Updated Ghostty SSH settings for %s in %s\n", host, path)
	return nil
}

// OpenSSH uses the first value it sees. In particular, never enable a
// previously inactive LocalCommand or accidentally reuse another master.
func checkGhosttyConfig(host, binary, config string) error {
	const testID = "0x0000000000000000"
	check := exec.Command("/usr/bin/ssh", "-G", "-F", "/dev/stdin", host)
	check.Stdin = strings.NewReader(config)
	check.Env = append(os.Environ(), "TERM_PROGRAM=ghostty", "GHOSTTY_SURFACE_ID="+testID)
	output, err := check.Output()
	if err != nil {
		return fmt.Errorf("OpenSSH rejected the configuration (requires Match sessiontype): %w", err)
	}
	for _, expected := range []string{
		"controlmaster true", "controlpersist no", "permitlocalcommand yes", "requesttty true",
		"localcommand exec '" + binary + "' ghostty-split", "remotecommand " + remoteLogin,
		"controlpath " + os.Getenv("TMPDIR") + "/shmate-" + testID,
	} {
		if !strings.Contains("\n"+string(output), "\n"+expected+"\n") {
			key, _, _ := strings.Cut(expected, " ")
			return fmt.Errorf("incompatible SSH setting %s for %s, config left unchanged", key, host)
		}
	}
	return nil
}

func editGhostty(old, host, block string, enable bool) (string, error) {
	begin := "# >>> shmate Ghostty " + host + " >>>"
	end := "# <<< shmate Ghostty " + host + " <<<"
	if strings.Contains(old, begin) || strings.Contains(old, end) {
		// Reconstruct the entire previous block before accepting a binary
		// move (for example, an upgrade to a new Homebrew Cellar path).
		_, body, _ := strings.Cut(old, begin)
		_, command, _ := strings.Cut(body, "\n    LocalCommand exec '")
		previous, _, _ := strings.Cut(command, "' ghostty-split\n")
		prior, err := ghosttyBlock(host, previous)
		if err != nil || strings.Count(old, begin) != 1 || strings.Count(old, end) != 1 || !strings.Contains(old, prior) {
			return "", errors.New("edited or ambiguous Ghostty rule, SSH config left unchanged")
		}
		if !enable {
			block = ""
		}
		return strings.Replace(old, prior, block, 1), nil
	}
	if enable {
		return old + block, nil
	}
	return old, nil
}

var surfaceID = regexp.MustCompile(`^0x[0-9a-f]{16}$`)

func ghosttySocket() string {
	id := os.Getenv("GHOSTTY_SURFACE_ID")
	if runtime.GOOS != "darwin" || os.Getenv("TERM_PROGRAM") != "ghostty" || !surfaceID.MatchString(id) {
		return ""
	}
	// macOS assigns each user a private temporary directory. Never put
	// an authenticated OpenSSH socket in a shared temp directory.
	dir := filepath.Clean(os.Getenv("TMPDIR"))
	meta, err := os.Lstat(dir)
	if err != nil || !filepath.IsAbs(dir) || !meta.IsDir() || int(meta.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() ||
		meta.Mode().Perm()&0077 != 0 {
		return ""
	}
	return filepath.Join(dir, "shmate-"+id)
}

func localTTY() (string, error) {
	cmd := exec.Command("/usr/bin/tty")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	tty := strings.TrimSpace(string(out))
	if err != nil || !strings.HasPrefix(tty, "/dev/tty") {
		return "", errors.New("no local terminal for Ghostty")
	}
	return tty, nil
}

func runGhosttyScript(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", append([]string{"-"}, args...)...)
	cmd.Stdin = strings.NewReader(ghosttyScript)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// LocalCommand runs after authentication, before ssh enters its event loop.
// The new terminal commands run independently and wait for that loop.
func splitGhostty() error {
	socket := ghosttySocket()
	if socket == "" {
		return nil
	}
	tty, err := localTTY()
	if err != nil {
		return nil
	}
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	return runGhosttyScript(tty, binary, socket)
}

func connectPanel(side string) error {
	socket := os.Getenv("SHMATE_CONTROL_PATH")
	own := ghosttySocket()
	id, ok := strings.CutPrefix(filepath.Base(socket), "shmate-")
	if own == "" || own == filepath.Clean(socket) || !ok || !surfaceID.MatchString(id) ||
		filepath.Dir(socket) != filepath.Dir(own) {
		return errors.New("panel requires a Ghostty SSH split")
	}
	tty, err := localTTY()
	if err != nil {
		return err
	}
	defer runGhosttyScript("close", tty, strconv.Itoa(syscall.Getpgrp()))
	// A missing control socket must never trigger a fresh network connection,
	// authentication prompt or the user's LocalCommand a second time.
	cmd := exec.Command("/usr/bin/ssh", "-F", "/dev/null", "-S", socket,
		"-o", "ProxyCommand=/usr/bin/false", "-o", "BatchMode=yes", "-qt",
		"shmate.invalid", `exec "$HOME/.local/bin/shmate" --panel `+side)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if _, statErr := os.Lstat(socket); statErr == nil {
			fmt.Fprintln(os.Stderr, "Panel unavailable. Check ~/.local/bin/shmate on the server and SSH session limits.")
			time.Sleep(4 * time.Second)
		}
		return err
	}
	return nil
}

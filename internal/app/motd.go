package app

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

// These paths are system-owned, and may be symlinks (notably os-release).
// Bound the reads and ignore special files, missing data and binary content.
func readSystemText(path string) string {
	const limit = 64 << 10
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOCTTY, 0)
	if err != nil {
		return ""
	}
	defer f.Close()
	if stat, err := f.Stat(); err != nil || !stat.Mode().IsRegular() {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return ""
	}
	return string(data)
}

// PAM prints the login notice before shmate owns the screen. Replay the
// cached text once as terminal output, never as input to the child shell.
func (m *Model) showMOTD(root, home string) {
	if !m.ssh || m.readOnly() || !filepath.IsAbs(home) {
		return
	}
	if _, err := os.Lstat(filepath.Join(home, ".hushlogin")); !os.IsNotExist(err) {
		return
	}
	var notices []string
	for _, path := range []string{"run/motd.dynamic", "etc/motd"} {
		text := strings.TrimSpace(ansi.Strip(readSystemText(filepath.Join(root, path))))
		if text == "" || len(notices) > 0 && text == notices[0] {
			continue
		}
		notices = append(notices, text)
	}
	if len(notices) == 0 {
		return
	}
	text := strings.ReplaceAll(strings.Join(notices, "\n\n"), "\r\n", "\n")
	lines := strings.Split(strings.ReplaceAll(text, "\t", "    "), "\n")
	for i := range lines {
		lines[i] = displayText(lines[i])
	}
	m.motd.text = strings.Join(lines, "\n")
	_, _ = m.shell.screen.WriteString(strings.Join(lines, "\r\n") + "\r\n")
	if m.shell.screen.ScrollbackLen() > 0 && m.hasMOTDShortcut() {
		_, _ = m.shell.screen.WriteString(m.menuLabel() + " m  Full MOTD\r\n")
	}
}

// Keep existing custom menu bindings in preference to the MOTD shortcut.
func (m Model) hasMOTDShortcut() bool {
	if m.motd.text == "" {
		return false
	}
	for _, key := range m.shortcuts {
		if key == "m" {
			return false
		}
	}
	return true
}

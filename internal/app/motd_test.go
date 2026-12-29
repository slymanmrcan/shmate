package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

func writeSystemFixture(t *testing.T, root, name, data string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSSHLoginNotice(t *testing.T) {
	root := t.TempDir()
	writeSystemFixture(t, root, "run/motd.dynamic", "\x1b[32mWelcome\x1b[0m\r\nUpdates\tready\a\u202e\n")
	writeSystemFixture(t, root, "etc/motd", "Static notice\n")
	m := resize(NewModel(), 80, 24)
	m.ssh = true
	r := m.rects().Term
	screen := cvt.NewEmulator(r.W, r.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	m.showMOTD(root, root)
	if m.motd.text != "Welcome\nUpdates    ready??\n\nStatic notice" {
		t.Fatalf("unexpected notice %q", m.motd.text)
	}
	_, _ = screen.WriteString("$ partial")
	start := strings.Split(ansi.Strip(screen.Render()), "\n")
	if len(start) < 5 || strings.TrimSpace(start[3]) != "Static notice" || strings.TrimSpace(start[4]) != "$ partial" || m.focus != FocusTerm {
		t.Fatalf("notice should precede the live prompt: %q", start)
	}
	_, _ = screen.WriteString("\x1b[2J\x1b[H$ pending")
	m = press(m, "^G")
	if !strings.Contains(ansi.Strip(m.View().Content), "m MOTD") {
		t.Fatal("missing MOTD shortcut")
	}
	m = press(m, "m")
	if v := m.View(); m.focus != FocusMOTD || v.MouseMode != tea.MouseModeNone || v.Cursor != nil || !strings.Contains(v.Content, "Welcome") {
		t.Fatal("missing read-only login notice after clear")
	}
	next, _ := m.Update(tea.PasteMsg{Content: "ignored"})
	m = press(next.(Model), "j", "Enter", "^G", "q", "Esc", "Esc")
	if m.focus != FocusTerm || !strings.Contains(ansi.Strip(m.View().Content), "$ pending") {
		t.Fatal("viewing the notice changed the running shell")
	}
	m.shortcuts["files"] = "m"
	if m.hasMOTDShortcut() || press(m, "^G", "m").filesOpen {
		t.Fatal("MOTD shadowed an existing shortcut")
	}
}

func TestMOTDConditionsAndPaging(t *testing.T) {
	root := t.TempDir()
	notice := "First line\n" + strings.Repeat("body\n", 40) + "Final line\n"
	writeSystemFixture(t, root, "run/motd.dynamic", notice)
	writeSystemFixture(t, root, "etc/motd", notice)
	m := NewModel()
	m.ssh = false
	m.showMOTD(root, root)
	m.ssh = true
	for _, mode := range []Mode{ModeSafe, ModeProduction} {
		m.Mode = mode
		m.showMOTD(root, root)
	}
	m.Mode = ModeInteractive
	quiet := t.TempDir()
	writeSystemFixture(t, quiet, ".hushlogin", "")
	m.showMOTD(root, quiet)
	if m.motd.text != "" {
		t.Fatal("unexpected notice outside an interactive SSH login")
	}
	r := m.rects().Term
	m.shell = &shellSession{screen: cvt.NewEmulator(r.W, r.H)}
	defer m.shell.screen.Close()
	m.showMOTD(root, root)
	frame := ansi.Strip(m.View().Content)
	if m.motd.text != strings.TrimSpace(notice) || !strings.Contains(frame, "Final line") || !strings.Contains(frame, "Ctrl+G m  Full MOTD") {
		t.Fatal("duplicated or dropped the login notice")
	}
	m = press(m, "^G", "m")
	for _, size := range []Rect{{144, 32}, {80, 24}, {50, 15}} {
		m = press(resize(m, size.W, size.H), "g")
		frame := m.View().Content
		if lipgloss.Width(frame) != size.W || lipgloss.Height(frame) != size.H ||
			!strings.Contains(frame, "First line") || !strings.Contains(press(m, "G").View().Content, "Final line") {
			t.Fatalf("bad MOTD paging at %v", size)
		}
	}
}

func TestSystemTextLimits(t *testing.T) {
	root := t.TempDir()
	for _, bad := range []string{"bad\x00text", "\xff", strings.Repeat("x", 65537)} {
		writeSystemFixture(t, root, "notice", bad)
		if readSystemText(filepath.Join(root, "notice")) != "" {
			t.Fatal("accepted binary or oversized system text")
		}
	}
	fifo := filepath.Join(root, "fifo")
	if err := unix.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	if readSystemText(fifo) != "" || readSystemText(root) != "" {
		t.Fatal("accepted special files")
	}
}

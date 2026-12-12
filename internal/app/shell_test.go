package app

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
)

func TestShellInputRouting(t *testing.T) {
	m := NewModel()
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	m.shell = &shellSession{screen: screen}
	got := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		got <- string(data)
	}()
	defer screen.Close()
	// A real shell owns q, Enter, Ctrl+C, arrows, Unicode and paste.
	m = press(m, "q", "ş", "Tab", "Esc")
	for _, msg := range []tea.Msg{
		tea.KeyPressMsg{Code: tea.KeyEnter},
		tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl},
		tea.KeyPressMsg{Code: tea.KeyUp},
		tea.PasteMsg{Content: "test paste"},
	} {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	m = press(m, "^G", "^G", "^G", "+")
	next, _ := m.Update(tea.PasteMsg{Content: "ignored"})
	m = press(next.(Model), "Esc")
	if m.focus != FocusTerm {
		t.Fatal("cancel should restore the shell")
	}
	screen.Close()
	if data := <-got; data != "qş\t\x1b\r\x03\x1b[Atest paste\x07" {
		t.Fatalf("unexpected PTY input %q", data)
	}
}

func TestShellStartupFailure(t *testing.T) {
	t.Setenv("SHELL", filepath.Join(t.TempDir(), "missing"))
	m := NewModel()
	if err := m.StartShell(); err == nil {
		m.CloseShell()
		t.Fatal("an invalid shell path should fail startup")
	}
}

func testShell(t *testing.T) Model {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ENV", "")
	m := NewModel()
	if err := m.StartShell(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.CloseShell)
	return m
}

func TestShellCommandAndExit(t *testing.T) {
	t.Setenv("SHMATE_ACTIVE", "")
	m := testShell(t)
	// The marker cannot be present in the echoed input itself.
	m.shell.screen.SendText("printf 'result=%s active=%s\\n' 42 \"$SHMATE_ACTIVE\"; exit\r")
	deadline := time.After(5 * time.Second)
	out := make(chan tea.Msg, 1)
	read := m.Init()
	for {
		go func(read tea.Cmd) { out <- read() }(read)
		select {
		case msg := <-out:
			next, cmd := m.Update(msg)
			m = next.(Model)
			if msg.(shellOutput).err != nil {
				if m.Err != nil || cmd == nil || cmd() != tea.Quit() {
					t.Fatalf("expected a clean exit, got %v", m.Err)
				}
				if !strings.Contains(m.shell.screen.String(), "result=42 active=1") {
					t.Fatal("missing command output or shmate session marker")
				}
				return
			}
			read = cmd
		case <-deadline:
			t.Fatal("shell did not exit")
		}
	}
}

func TestShellResize(t *testing.T) {
	m := resize(testShell(t), 120, 36)
	for _, mode := range []string{"v", "h", "s", "z", "z"} {
		m = press(m, "^G", mode)
		want := m.rects().Term
		rows, cols, err := pty.Getsize(m.shell.master)
		if err != nil || rows != want.H || cols != want.W || m.shell.screen.Height() != rows || m.shell.screen.Width() != cols {
			t.Fatalf("mode %s PTY %dx%d, want %+v, err %v", mode, cols, rows, want, err)
		}
		if m.View().Cursor != nil && m.focus == FocusPanel {
			t.Fatal("panel input should not display a live terminal cursor")
		}
	}
	m = press(m, "Esc")
	if m.View().Cursor == nil {
		t.Fatal("missing shell cursor after returning to terminal")
	}
}

func TestResizeKeepsLastPrompt(t *testing.T) {
	screen := cvt.NewEmulator(80, 23)
	defer screen.Close()
	_, _ = screen.WriteString(strings.Repeat("output\r\n", 25) + "$ unfinished")
	resizeScreen(screen, Rect{W: 80, H: 15})
	if !strings.Contains(ansi.Strip(screen.Render()), "$ unfinished") || screen.CursorPosition().Y != 14 {
		t.Fatal("shrinking the viewport discarded the prompt")
	}
}

func TestPanelsKeepShellFocus(t *testing.T) {
	m := resize(testShell(t), 120, 36)
	_, _ = m.shell.screen.WriteString("$ echo unfinished")
	for _, key := range []string{"1", "2", "h", "s", "v", "z", "z"} {
		m = press(m, "^G", key)
		view := m.View()
		if m.Err != nil || m.focus != FocusTerm || view.Cursor == nil || !strings.Contains(view.Content, "$ echo unfinished") {
			t.Fatalf("lost terminal input on ^G %s", key)
		}
	}
	m = press(m, "^G", "Tab")
	if m.View().Cursor != nil || !strings.Contains(ansi.Strip(m.View().Content), "Esc Terminal") {
		t.Error("panel focus should show the return shortcut and hide the shell cursor")
	}
}

func TestScrollback(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	_, _ = screen.WriteString("oldest\r\n" + strings.Repeat("output\r\n", 24) + "$ editing")
	m = press(m, "^G", "[")
	if view := m.View(); view.Cursor != nil || !strings.Contains(view.Content, "oldest") {
		t.Fatal("scrollback should expose earlier output")
	}
	m = press(m, "Esc")
	if view := m.View(); view.Cursor == nil || !strings.Contains(view.Content, "$ editing") {
		t.Fatal("returning to live output lost the prompt")
	}
}

func TestPanelCommandsNeverSendInput(t *testing.T) {
	m := press(NewModel(), "^G", "5", "^G", "Tab")
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	sent := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		sent <- string(data)
	}()
	m = press(m, "G", "Enter", "i", "Enter")
	next, _ := m.Update(tea.PasteMsg{Content: "example\n"})
	m = press(next.(Model), "Esc", "k")
	screen.Close()
	if got := <-sent; got != "k" {
		t.Fatalf("panel leaked data into the shell: %q", got)
	}
}

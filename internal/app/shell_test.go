package app

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
)

func TestReadOnlyModesNeverStartShell(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("SHELL", filepath.Join(dir, "missing-shell"))
	if err := os.WriteFile("visible.txt", nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{ModeSafe, ModeProduction} {
		m := NewModel()
		m.Mode = mode
		if err := m.StartShell(); err != nil || m.shell != nil {
			t.Fatalf("mode %d tried to start a shell: %v", mode, err)
		}
		if _, ok := m.Init()().(refreshPanelsMsg); !ok {
			t.Fatal("expected a panel refresh with no PTY reader")
		}
		d := m.refreshDirectory()().(directoryInfo)
		if len(d.files) != 1 || d.files[0].name != "visible.txt" {
			t.Fatalf("expected the startup directory, got %+v", d)
		}
		next, _ := m.Update(d)
		m = press(next.(Model), "e", "x", "i", "t", "Enter", "^G", "^G", "^G", "[", "^G", "c")
		next, cmd := m.Update(tea.PasteMsg{Content: "echo should-not-run\n"})
		m = next.(Model)
		if cmd != nil || m.shell != nil || m.focus != FocusTerm || m.View().Cursor != nil {
			t.Fatal("input or history opened a shell in read-only mode")
		}
		if !press(m, "r").dirLoading || press(m, "Tab").focus != FocusPanel {
			t.Fatal("read-only overview lost refresh or panel focus")
		}
		m = press(m, "^G", "z")
		if press(m, "r").dirLoading || !press(m, "^G", "z").dirLoading {
			t.Fatal("expected reads to pause while hidden and resume on restore")
		}
		if press(m, "q").focus != FocusQuitConfirm {
			t.Fatal("read-only mode should confirm before quitting by default")
		}
		m.CloseShell()
	}
}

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
	m = press(m, "q", "ş", "Tab", "Esc", "1", "2", "3", "4", "5", "9", "0")
	for _, msg := range []tea.Msg{
		tea.KeyPressMsg{Code: tea.KeyEnter},
		tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl},
		tea.KeyPressMsg{Code: tea.KeyUp},
		tea.PasteMsg{Content: "test paste"},
	} {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	m = press(m, "^Q", "Esc", "^G", "^Q", "^G", "^G", "^G")
	next, _ := m.Update(tea.PasteMsg{Content: "ignored"})
	m = press(next.(Model), "Esc")
	if m.focus != FocusTerm {
		t.Fatal("cancel should restore the shell")
	}
	m.shortcuts["menu"] = "ctrl+o"
	m = press(m, "^G", "^O", "^O")
	screen.Close()
	if data := <-got; data != "qş\t\x1b1234590\r\x03\x1b[Atest paste\x11\x07\x07\x0f" {
		t.Fatalf("unexpected PTY input %q", data)
	}
}

func TestCtrlQPassthrough(t *testing.T) {
	m := NewModel()
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	m.shell = &shellSession{screen: screen}
	defer screen.Close()
	got := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		got <- string(data)
	}()
	m.shortcuts["quit"] = "e"
	m = press(m, "^Q")
	m.shortcuts["quit"] = "q"
	_, _ = screen.WriteString("\x1b[?1049h")
	m = press(m, "^Q")
	if m.focus != FocusTerm || !strings.Contains(ansi.Strip(m.View().Content), "Ctrl+G q Quit") ||
		press(m, "^G", "q").focus != FocusQuitConfirm {
		t.Fatal("alternate screen should keep Ctrl+Q and show the menu exit")
	}
	screen.Close()
	if data := <-got; data != "\x11\x11" {
		t.Fatalf("expected two literal Ctrl+Q events, got %q", data)
	}
}

func TestNestedTerminalShortcuts(t *testing.T) {
	m := NewModel()
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	m.shell = &shellSession{screen: screen}
	defer screen.Close()
	got := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		got <- string(data)
	}()
	_, _ = screen.WriteString("\x1b[?1049h")
	for _, key := range []tea.KeyPressMsg{
		{Code: 'b', Mod: tea.ModCtrl | tea.ModCapsLock},
		{Code: 'c', Text: "c"},
		{Code: 'a', Mod: tea.ModCtrl},
		{Code: '1', Mod: tea.ModCtrl | tea.ModNumLock},
		{Code: '9', Mod: tea.ModCtrl},
		{Code: 'q', Mod: tea.ModCtrl},
	} {
		next, cmd := m.Update(key)
		m = next.(Model)
		if cmd != nil || m.focus != FocusTerm || m.zen || m.panelLayout != m.startup {
			t.Fatalf("nested shortcut intercepted: %v", key)
		}
	}
	m = press(m, "^G", "^G")
	bar := ansi.Strip(m.renderStatusBar(m.rects()))
	if strings.Contains(bar, "Ctrl + number") || !strings.Contains(bar, "Ctrl+G twice") || !strings.Contains(bar, "z Hide") {
		t.Fatalf("wrong nested shortcuts: %s", bar)
	}
	m = press(m, "^G", "Tab", "^G", "^G", "Esc")
	_, _ = screen.WriteString("\x1b[?1049l")
	screen.Close()
	if data := <-got; data != "\x02c\x01\x1b[49;5u\x1b[57;5u\x11\x07" {
		t.Fatalf("unexpected nested PTY input %q", data)
	}
	if !strings.Contains(ansi.Strip(m.renderStatusBar(m.rects())), "Ctrl + number") || press(m, "^Q").focus != FocusQuitConfirm {
		t.Fatal("direct shortcuts should return with the shell")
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
	read := m.shell.read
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
	for _, mode := range []string{"v", "h", "s", "0", "z", "z"} {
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
	_, _ = screen.WriteString("oldest\r\n" + strings.Repeat("output\r\n", m.rects().Term.H+2) + "$ editing")
	m = press(m, "^G", "[")
	if view := m.View(); view.MouseMode != tea.MouseModeNone || view.Cursor != nil || !strings.Contains(view.Content, "oldest") {
		t.Fatal("scrollback should expose earlier output")
	}
	m.confirmQuit = true
	m = press(m, "^G", "q", "Esc")
	if m.focus != FocusHistory || !strings.Contains(m.View().Content, "oldest") {
		t.Fatal("canceling exit should preserve the scrollback position")
	}
	m = press(m, "Esc")
	if view := m.View(); view.Cursor == nil || !strings.Contains(view.Content, "$ editing") {
		t.Fatal("returning to live output lost the prompt")
	}
}

func TestHistorySearch(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	r := m.rects().Term
	screen := cvt.NewEmulator(r.W, r.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	_, _ = screen.WriteString("ERR first failure\r\n" +
		strings.Repeat("ok line\r\n", r.H) +
		"hidden \x1b[8mERRsecret\x1b[0m\r\n" +
		"ERR second failure\r\n" +
		strings.Repeat("more\r\n", r.H) +
		"$ prompt")
	m = press(m, "^G", "[")
	if m.focus != FocusHistory {
		t.Fatal("expected history focus")
	}
	// Search finds both visible ERR lines and ignores concealed text.
	m = press(m, "/", "e", "r", "r", "Enter")
	if m.historySearchActive || len(m.historyMatches) != 2 || m.historyMatchIdx != 1 {
		t.Fatalf("expected 2 matches positioned on latest, got %+v idx=%d", m.historyMatches, m.historyMatchIdx)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "ERR second failure") {
		t.Fatal("search did not scroll to most recent match")
	}
	// 'n' jumps to the older match; 'N' jumps back to the newer match.
	m = press(m, "n")
	if m.historyMatchIdx != 0 || !strings.Contains(ansi.Strip(m.View().Content), "ERR first failure") {
		t.Fatal("n did not jump to older match")
	}
	m = press(m, "N")
	if m.historyMatchIdx != 1 || !strings.Contains(ansi.Strip(m.View().Content), "ERR second failure") {
		t.Fatal("N did not jump back to newer match")
	}
	// First Esc clears the active search; second Esc returns to the live shell.
	m = press(m, "Esc")
	if m.focus != FocusHistory || m.historySearch != "" {
		t.Fatal("first Esc should clear search without leaving history")
	}
	m = press(m, "Esc")
	if m.focus != FocusTerm || m.scroll != 0 {
		t.Fatal("second Esc should return to live shell")
	}
}

func TestPlainOutput(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	r := m.rects().Term
	screen := cvt.NewEmulator(r.W, r.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	sent := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		sent <- string(data)
	}()
	// Push earlier lines into scrollback so only the current viewport remains visible.
	_, _ = screen.WriteString("earlier-history\r\n" + strings.Repeat("old\r\n", r.H) +
		"\x1b[32mfirst\x1b[8mhidden\x1b[0m\r\n  İstanbul 界\r\nlast\x1b[8m界\x1b[28m!\r\n$ editing")
	want := strings.Repeat("old\n", r.H-4) + "first\n  İstanbul 界\nlast  !\n$ editing"
	m = press(m, "^A", "^C", "^G")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m = next.(Model)
	if v := m.View(); !v.AltScreen || v.MouseMode != tea.MouseModeNone || v.Content != want || v.Cursor != nil {
		t.Fatalf("plain output should show only the visible screen on alt screen, got %q (alt=%v mouse=%v)", v.Content, v.AltScreen, v.MouseMode)
	}
	if strings.Contains(m.View().Content, "earlier-history") {
		t.Fatal("copy view leaked scrollback lines outside the visible screen")
	}
	next, _ = m.Update(shellOutput{data: []byte("\r\nnew output")})
	if cmd == nil || cmd() != tea.SetClipboard(want)() || next.(Model).View().Content != want {
		t.Fatal("expected one clipboard copy and frozen visible screen without later output or panels")
	}
	m = press(next.(Model), "^A", "^C", "Enter", "c")
	next, _ = m.Update(tea.PasteMsg{Content: "ignored"})
	m = press(next.(Model), "Esc")
	if v := m.View(); !v.AltScreen || v.MouseMode != tea.MouseModeNone || m.focus != FocusTerm ||
		m.rects().Term != r || !strings.Contains(v.Content, "new output") {
		t.Fatal("Esc should restore the live terminal and its panels")
	}
	// Reopening after new output should reflect only the updated visible screen.
	wantNext := strings.Repeat("old\n", r.H-5) + "first\n  İstanbul 界\nlast  !\n$ editing\nnew output"
	next, cmd = press(m, "^G").Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	if cmd == nil || cmd() != tea.SetClipboard(wantNext)() || next.(Model).View().Content != wantNext {
		t.Fatalf("reopening should capture only the current visible screen, got %q", next.(Model).View().Content)
	}
	screen.Close()
	if got := <-sent; got != "\x01\x03" {
		t.Fatalf("only the shell's Ctrl+A and Ctrl+C should reach the PTY, got %q", got)
	}
}

func TestCopyScrolledHistory(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	r := m.rects().Term
	screen := cvt.NewEmulator(r.W, r.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	_, _ = screen.WriteString("oldest\r\n" + strings.Repeat("row\r\n", r.H+2) + "$ prompt")
	m = press(m, "^G", "[")
	if m.focus != FocusHistory || m.scroll == 0 {
		t.Fatal("expected history focus")
	}
	scroll := m.scroll
	next, cmd := press(m, "^G").Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m = next.(Model)
	want := m.shell.visibleScreen(scroll)
	if m.focus != FocusOutput || !m.View().AltScreen || m.View().Content != want ||
		!strings.Contains(want, "oldest") || strings.Contains(want, "$ prompt") {
		t.Fatalf("history copy should capture only the scrolled screen, got %q", want)
	}
	if cmd == nil || cmd() != tea.SetClipboard(want)() {
		t.Fatal("history copy should place the visible scrolled screen on the clipboard")
	}
	m = press(m, "Esc")
	if m.focus != FocusHistory || m.scroll != scroll {
		t.Fatal("leaving history copy should return to the same scrollback position")
	}
}

func TestPlainOutputShortcut(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	r := m.rects().Term
	screen := cvt.NewEmulator(r.W, r.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	m.motd.text = "Welcome"
	if !strings.Contains(ansi.Strip(press(m, "^G").View().Content), "c Copy") {
		t.Fatal("missing copy shortcut alongside the login notice")
	}
	if press(m, "^G", "c").focus != FocusTerm {
		t.Fatal("empty output should leave the live shell visible")
	}
	_, _ = screen.WriteString("shell prompt")
	_, _ = screen.WriteString("\x1b[?1049h")
	if press(m, "^G", "c").focus != FocusTerm {
		t.Fatal("a full-screen application must not expose shell output")
	}
	_, _ = screen.WriteString("\x1b[?1049l")
	m.shortcuts["files"] = "c"
	if press(m, "^G", "c").filesOpen || strings.Contains(ansi.Strip(m.View().Content), "Copy screen") {
		t.Fatal("copy shortcut shadowed a configured binding")
	}
}

func TestClickCopyInMenu(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	r := m.rects().Term
	m.shell = &shellSession{screen: cvt.NewEmulator(r.W, r.H)}
	defer m.shell.screen.Close()
	_, _ = m.shell.screen.WriteString("hello\r\n$ editing")
	m = press(m, "^G")
	row := strings.Split(ansi.Strip(m.View().Content), "\n")[m.height-2]
	left, _, ok := strings.Cut(row, "Copy")
	if !ok || lipgloss.Width(row) != m.width {
		t.Fatalf("copy control missing from menu row %q", row)
	}
	next, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: lipgloss.Width(left), Y: m.height - 2})
	m = next.(Model)
	want := "hello\n$ editing"
	if v := m.View(); v.MouseMode != tea.MouseModeNone || !v.AltScreen || v.Content != want ||
		cmd == nil || cmd() != tea.SetClipboard(want)() {
		t.Fatal("clicking Copy should copy and show only the visible screen without panels")
	}
	m = press(m, "Esc")
	if m.focus != FocusTerm || m.View().MouseMode != tea.MouseModeNone || m.rects().Term != r {
		t.Fatal("leaving Copy should restore the selectable shell")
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

func TestInitialPanelRefresh(t *testing.T) {
	m := resize(testShell(t), 120, 36)
	batch, ok := m.Init()().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatal("expected independent shell read and startup refresh")
	}
	next, cmd := m.Update(batch[1]())
	m = next.(Model)
	if cmd == nil || !m.dirLoading || m.dirRefreshPending {
		t.Fatal("startup should request directory data once")
	}
	if !m.sysLoading || !m.portsLoading {
		t.Fatal("startup should request system and socket data")
	}
	m = press(m, "^G", "z")
	if _, cmd := m.Update(refreshPanelsMsg{}); cmd != nil {
		t.Fatal("startup must not read hidden panels")
	}
}

func TestFunctionKeyRouting(t *testing.T) {
	m := NewModel()
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	m.shell = &shellSession{screen: screen}
	defer screen.Close()
	output := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		output <- string(data)
	}()
	// All function keys belong to the shell, including on the alternate screen.
	before := m.visiblePanels()
	for _, mode := range []string{"", "\x1b[?1049h"} {
		_, _ = screen.WriteString(mode)
		for code := rune(tea.KeyF1); code <= tea.KeyF12; code++ {
			next, _ := m.Update(tea.KeyPressMsg{Code: code})
			m = next.(Model)
			if m.visiblePanels() != before || m.focus != FocusTerm {
				t.Fatalf("function key %d changed the panels or focus", code-tea.KeyF1+1)
			}
		}
	}
	screen.Close()
	keys := "\x1bOP\x1bOQ\x1bOR\x1bOS\x1b[15~\x1b[17~\x1b[18~\x1b[19~\x1b[20~\x1b[21~\x1b[23~\x1b[24~"
	if got := <-output; got != keys+keys {
		t.Fatalf("unexpected PTY function keys: %q", got)
	}
}

func TestPanelTogglesKeepShell(t *testing.T) {
	m := resize(testShell(t), 120, 36)
	shell := m.shell
	_, _ = shell.screen.WriteString("$ echo unfinished")
	for _, key := range []string{"1", "2", "5", "5", "4", "1", "2", "z", "z"} {
		m = press(m, "^G", key)
		rows, cols, err := pty.Getsize(shell.master)
		want := m.rects().Term
		if err != nil || rows != want.H || cols != want.W || m.shell != shell || m.Err != nil ||
			m.focus != FocusTerm || m.View().Cursor == nil || !strings.Contains(m.View().Content, "$ echo unfinished") {
			t.Fatalf("shell or prompt lost on %s, PTY %dx%d want %+v: %v", key, cols, rows, want, err)
		}
	}
}

func TestHistorySearchOnLiveScreen(t *testing.T) {
	m := resize(NewModel(), 80, 24)
	r := m.rects().Term
	screen := cvt.NewEmulator(r.W, r.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	_, _ = screen.WriteString("Needle one\r\n" + strings.Repeat("line\r\n", 2*r.H) + "a needle two\r\n$ ")
	m = press(m, "^G", "[", "/")
	next, _ := m.Update(tea.PasteMsg{Content: "needle\n"})
	m = press(next.(Model), "Enter")
	if len(m.historyMatches) != 2 || m.scroll != 0 || m.focus != FocusHistory {
		t.Fatalf("matches=%v scroll=%d focus=%d", m.historyMatches, m.scroll, m.focus)
	}
	highlight := func(text string) bool {
		style := lipgloss.NewStyle().Bold(true).Reverse(true)
		return strings.Contains(m.View().Content, style.Render(text))
	}
	if !highlight("needle") || highlight("Needle") {
		t.Fatalf("the current match is not highlighted: %q", m.View().Content)
	}

	// Output moves the match into the scrollback. Search continues from it.
	next, _ = m.Update(shellOutput{data: []byte(strings.Repeat("new\r\n", 3*r.H) + "needle three\r\n")})
	m = press(next.(Model), "n")
	if m.historyMatchIdx != 0 || !highlight("Needle") {
		t.Fatalf("n went to match %d of %v", m.historyMatchIdx, m.historyMatches)
	}
	m = press(m, "N", "N")
	if len(m.historyMatches) != 3 || m.historyMatchIdx != 2 || m.scroll != 0 {
		t.Fatalf("N went to match %d of %v", m.historyMatchIdx, m.historyMatches)
	}
	if m = press(m, "Esc"); m.focus != FocusTerm || m.historySearch != "" {
		t.Fatal("Esc on the live screen should return to the shell")
	}

	// A full-screen program owns the keyboard even with a search open.
	m = press(m, "^G", "[", "/", "n", "e", "e")
	next, _ = m.Update(shellOutput{data: []byte("\x1b[?1049h")})
	if m = next.(Model); m.focus != FocusTerm || m.historySearchActive {
		t.Fatal("history stayed open over a full-screen program")
	}
}

func TestMatchingCells(t *testing.T) {
	screen := cvt.NewEmulator(20, 2)
	defer screen.Close()
	_, _ = screen.WriteString("日本ERR err")
	s := &shellSession{screen: screen}
	if got := matchingCells(s.line(0), "err"); !slices.Equal(got, []int{4, 5, 6, 8, 9, 10}) {
		t.Fatalf("matched cells %v", got)
	}
	if got := matchingCells(s.line(0), "本e"); !slices.Equal(got, []int{2, 4}) {
		t.Fatalf("matched wide cells %v", got)
	}
}

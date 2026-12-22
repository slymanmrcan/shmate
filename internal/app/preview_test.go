package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

func TestPreviewContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test\nname.txt")
	for _, tc := range []struct {
		input, want, notice string
		limited             bool
	}{
		{"merhaba\t世界\r\n\x1b[31m\a\u202e\r\n", "merhaba    世界\n?[31m??", "", false},
		{"", "", "Empty file", false},
		{"a\x00b", "", "Binary or non-UTF-8", false},
		{"a\xff", "", "Binary or non-UTF-8", false},
		{strings.Repeat("a", previewLimit-1) + "şMORE", strings.Repeat("a", previewLimit-1), "", true},
		{strings.Repeat("x", previewLimit), strings.Repeat("x", previewLimit), "", false},
	} {
		if err := os.WriteFile(path, []byte(tc.input), 0600); err != nil {
			t.Fatal(err)
		}
		row := readDirectory(dir, true).files[0]
		result := readPreview(dir, row.regular)
		if result.text != tc.want || result.notice != tc.notice || result.limited != tc.limited {
			t.Errorf("for %d bytes got %d, notice %q, limited %t", len(tc.input), len(result.text), result.notice, result.limited)
		}
	}
}

func TestPreviewReplacedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "listed")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	file := readDirectory(dir, true).files[0].regular
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	for _, replace := range []func() error{
		func() error { return os.Symlink(path+".old", path) },
		func() error { return unix.Mkfifo(path, 0600) },
		func() error { return os.WriteFile(path, []byte("replacement"), 0600) },
	} {
		if err := replace(); err != nil {
			t.Fatal(err)
		}
		if got := readPreview(dir, file); got.notice == "" || got.text != "" {
			t.Fatal("preview followed a replacement")
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPreviewNavigation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "demo"), []byte("first line\n"+strings.Repeat("wrap me ", 150)+"\nlast line\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m := press(resize(NewModel(), 80, 24), "^G", "Tab")
	m.directory = readDirectory(dir, true)
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	for _, mode := range []Mode{ModeSafe, ModeProduction} {
		m.Mode = mode
		next, cmd := m.Update(enter)
		if cmd != nil || next.(Model).preview != nil || strings.Contains(ansi.Strip(m.View().Content), "Enter Preview") {
			t.Fatal("read-only mode allowed file contents")
		}
	}
	m.Mode = ModeInteractive
	next, load := m.Update(enter)
	if load == nil || !strings.Contains(next.View().Content, "Loading...") {
		t.Fatal("expected asynchronous preview")
	}
	closed := press(next.(Model), "Esc")
	after, _ := closed.Update(load())
	if after.(Model).preview != nil || strings.Contains(after.View().Content, "first line") {
		t.Fatal("late result reopened a dismissed preview")
	}
	next, load = after.Update(enter)
	next, _ = next.Update(load())
	m = next.(Model)
	if !strings.Contains(m.View().Content, "first line") || !strings.Contains(ansi.Strip(m.View().Content), "Esc Files") {
		t.Fatalf("missing file preview or return shortcut:\n%s", m.View().Content)
	}
	for _, size := range []Rect{{80, 24}, {160, 45}, {120, 36}} {
		m = press(resize(m, size.W, size.H), "G")
		frame := m.View().Content
		if !strings.Contains(frame, "last line") || lipgloss.Width(frame) != size.W || lipgloss.Height(frame) != size.H {
			t.Fatalf("bad preview at %v: %q", size, frame)
		}
	}
	if press(m, "Tab").preview != nil || resize(m, 79, 24).preview != nil || press(m, "^G", "z").preview != nil {
		t.Fatal("hidden preview retained content")
	}
	m = press(m, "Esc")
	if m.preview != nil || m.focus != FocusPanel || press(m, "Esc").focus != FocusTerm {
		t.Fatal("Esc should return to Files first, then shell")
	}
}

package app

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
)

func TestDirectoryInfo(t *testing.T) {
	dir := t.TempDir()
	if got := readDirectory(dir, true); got.unreadable || len(got.files) != 0 || got.total == 0 || got.used > got.total {
		t.Fatalf("empty directory: %+v", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "a\n\x1b[31m"), []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "z"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("no-such-file", filepath.Join(dir, "broken")); err != nil {
		t.Fatal(err)
	}
	got := readDirectory(dir, true)
	if len(got.files) != 3 || got.files[0].name != "z/" || got.files[1].name != "a??[31m" || got.files[1].size != "2B" || got.files[2].err {
		t.Fatalf("unexpected file metadata: %+v", got.files)
	}
	if len(readDirectory(dir, false).files) != 0 {
		t.Fatal("disk alone should not list files")
	}
	if !readDirectory(filepath.Join(dir, "missing"), true).unreadable {
		t.Fatal("missing directory should not show up as empty")
	}
}

func TestDirectoryRefreshOnlyWhileVisible(t *testing.T) {
	m := press(resize(testShell(t), 120, 36), "^G", "z")
	if m.refreshDirectory() != nil {
		t.Fatal("directory query with panels hidden")
	}
	m = press(m, "^G", "1")
	if !m.dirLoading {
		t.Fatal("files did not schedule a directory read")
	}
	m = press(m, "^G", "z")
	if m.refreshDirectory() != nil || m.dirRefreshPending {
		t.Fatal("Zen should not schedule refreshes")
	}
}

func TestDirectorySelectionAfterRefresh(t *testing.T) {
	m := press(modelWithFiles(), "^G", "Tab", "G")
	next, _ := m.Update(directoryInfo{path: "/other", files: []fileRow{{name: "item"}}})
	m = next.(Model)
	if m.selectedRow[PanelFiles] != 0 || !strings.Contains(m.View().Content, "item") {
		t.Fatal("selection did not follow directory change")
	}
}

func TestDirectoryTickSamePath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	m := NewModel()
	m.Mode = ModeProduction
	m.panelLayout = panelLayout{filesOpen: true, bottom: PanelDisk}
	m.directory = readDirectory(dir, true)
	tick := func() {
		t.Helper()
		m.directory.total = 0 // A fresh statfs must replace the previous reading.
		next, cmd := m.Update(panelTick(PanelFiles))
		batch, ok := cmd().(tea.BatchMsg)
		if !ok || len(batch) != 2 || next.(Model).pendingTicks != (panelSet{PanelFiles: true}) {
			t.Fatal("expected one shared snapshot and one timer")
		}
		next, _ = next.Update(batch[0]())
		m = next.(Model)
		if m.directory.total == 0 || m.dirLoading {
			t.Fatal("disk usage wasn't refreshed")
		}
	}
	if err := os.WriteFile("result", []byte("built"), 0600); err != nil {
		t.Fatal(err)
	}
	tick()
	if len(m.directory.files) != 1 || m.directory.files[0].size != "5B" {
		t.Fatal("missed a file created after the initial refresh")
	}
	if err := os.WriteFile("result", []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	tick()
	if m.directory.files[0].size != "6B" {
		t.Fatal("stale file size")
	}
	m.filesOpen = false
	tick()
	if len(m.directory.files) != 0 {
		t.Fatal("Disk alone should not list files")
	}
	m.bottom = 0
	if m.pollPanel(PanelFiles) != nil || m.pendingTicks[PanelFiles] {
		t.Fatal("directory polling continued while hidden")
	}
}

func TestDirectoryRefreshPreservesPreviewIdentity(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("b")
	m := press(NewModel(), "^G", "Tab")
	m.directory = readDirectory(dir, true)
	load := m.openPreview()
	next, _ := m.Update(load())
	m = next.(Model)
	preview := m.preview
	write("a")
	m.updateDirectory(readDirectory(dir, true))
	if m.selectedRow[PanelFiles] != 1 || preview == nil || m.preview != preview {
		t.Fatal("inserting a row moved selection or dismissed the open preview")
	}
	if err := os.Rename(filepath.Join(dir, "b"), filepath.Join(dir, "original")); err != nil {
		t.Fatal(err)
	}
	write("b")
	m.updateDirectory(readDirectory(dir, true))
	if m.preview != nil {
		t.Fatal("a replacement file kept the original's preview")
	}
}

func TestDelayedShellDirectoryChange(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("after", 0700); err != nil {
		t.Fatal(err)
	}
	m := testShell(t)
	m.panelLayout = panelLayout{filesOpen: true}
	next, cmd := m.Update(refreshPanelsMsg{})
	m = next.(Model)
	initial, ok := cmd().(tea.BatchMsg)
	if !ok || len(initial) != 2 {
		t.Fatal("Files must recheck the shell directory after its initial snapshot")
	}
	next, _ = m.Update(initial[0]())
	m = next.(Model)
	m.shell.screen.SendText("sleep 1 && cd after")
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	next, cmd = next.Update(cmd())
	next, _ = next.Update(cmd())
	if filepath.Base(next.(Model).directory.path) == "after" {
		t.Fatal("expected the fast refresh to precede the directory change")
	}
	tick := initial[1]()
	next, cmd = next.Update(tick)
	next, _ = next.Update(cmd().(tea.BatchMsg)[0]())
	if got := filepath.Base(next.(Model).directory.path); got != "after" {
		t.Fatalf("Files still shows %q after delayed cd", got)
	}
}

func TestFilesFilterAndDotfiles(t *testing.T) {
	m := press(resize(NewModel(), 120, 36), "^G", "Tab")
	m.directory = directoryInfo{
		path:    "/srv/app",
		rawPath: "/srv/app",
		files: []fileRow{
			{name: ".git/", rawName: ".git", dir: true},
			{name: "conf.d/", rawName: "conf.d", dir: true},
			{name: ".env", rawName: ".env", size: "12B"},
			{name: "query.sql", rawName: "query.sql", size: "1.2K"},
			{name: "readme.md", rawName: "readme.md", size: "400B"},
		},
	}

	// Dotfiles toggle hides entries starting with "." and restores them on second press.
	m = press(m, ".")
	if !m.hideDotfiles || len(m.visibleFiles()) != 3 {
		t.Fatalf("expected 3 visible non-dot files, got %d", len(m.visibleFiles()))
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "[-.]") {
		t.Fatal("missing hidden-dotfiles indicator")
	}
	m = press(m, ".")
	if m.hideDotfiles || len(m.visibleFiles()) != 5 {
		t.Fatal("second '.' press should restore dotfiles")
	}

	// Live filter captures q, r and digits without quitting, refreshing or switching panels.
	m = press(m, "/", "q", "u")
	if !m.filterActive || m.focus != FocusPanel || m.panelFilters[PanelFiles] != "qu" || len(m.visibleFiles()) != 1 {
		t.Fatalf("unexpected filter state: active=%v focus=%d filter=%q rows=%d", m.filterActive, m.focus, m.panelFilters[PanelFiles], len(m.visibleFiles()))
	}
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m = next.(Model)
	if m.panelFilters[PanelFiles] != "q" {
		t.Fatalf("backspace did not trim filter: %q", m.panelFilters[PanelFiles])
	}
	m = press(m, "z")
	if !strings.Contains(ansi.Strip(m.View().Content), "No matching files") {
		t.Fatal("unmatched filter should report no matching files")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m = press(next.(Model), "Enter")
	if m.filterActive || m.panelFilters[PanelFiles] != "q" || len(m.visibleFiles()) != 1 {
		t.Fatal("Enter should apply filter and keep filtered rows")
	}
	// First Esc clears the active filter; second Esc returns to the terminal.
	m = press(m, "Esc")
	if m.focus != FocusPanel || m.panelFilters[PanelFiles] != "" || len(m.visibleFiles()) != 5 {
		t.Fatal("first Esc should clear active filter without leaving Files")
	}
	m = press(m, "Esc")
	if m.focus != FocusTerm {
		t.Fatal("second Esc should return focus to the shell")
	}

	// Changing directories clears any active filter.
	m = press(m, "^G", "Tab", "/", "q", "Enter")
	m.updateDirectory(directoryInfo{path: "/srv/other", rawPath: "/srv/other", files: []fileRow{{name: "a.txt", rawName: "a.txt"}}})
	if m.panelFilters[PanelFiles] != "" || m.filterActive {
		t.Fatal("directory change should clear stale file filter")
	}
}

func TestFilesCopyAndInsertPath(t *testing.T) {
	m := resize(NewModel(), 120, 36)
	screen := cvt.NewEmulator(m.rects().Term.W, m.rects().Term.H)
	defer screen.Close()
	m.shell = &shellSession{screen: screen}
	sent := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(screen)
		sent <- string(data)
	}()

	m.directory = directoryInfo{
		path:    "/srv/app",
		rawPath: "/srv/app",
		files: []fileRow{
			{name: "conf.d/", rawName: "conf.d", dir: true},
			{name: "my 'file' $(id).txt", rawName: "my 'file' $(id).txt"},
			{name: "bad?name", rawName: "bad\nrm -rf /"},
		},
	}

	// Copy selected path via OSC 52 clipboard command.
	m = press(m, "^G", "Tab")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m = next.(Model)
	if m.notice != "Copied path" || cmd == nil {
		t.Fatalf("expected clipboard copy and notice, got notice=%q cmd=%v", m.notice, cmd != nil)
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 || batch[0]() != tea.SetClipboard("/srv/app/conf.d")() {
		t.Fatal("expected OSC 52 clipboard write with full selected path")
	}

	// Insert directory name without newline and return focus to shell.
	m = press(m, "i")
	if m.focus != FocusTerm {
		t.Fatal("inserting a path should return focus to the shell")
	}

	// Insert a filename with spaces, quotes and shell syntax: must be single-quoted, never executed.
	m = press(m, "^G", "Tab", "j", "i")
	if m.focus != FocusTerm {
		t.Fatal("inserting a quoted filename should return focus to the shell")
	}

	// Filenames containing newlines or control characters must be refused.
	m = press(m, "^G", "Tab", "j", "j", "i")
	if m.focus != FocusPanel || m.notice != "Cannot insert name" {
		t.Fatalf("unsafe filename should be refused, focus=%d notice=%q", m.focus, m.notice)
	}

	// Read-only mode must never insert into any shell.
	ro := press(NewModel(), "^G", "Tab")
	ro.Mode = ModeProduction
	ro.directory = m.directory
	ro = press(ro, "i")
	if ro.focus != FocusPanel {
		t.Fatal("read-only mode should ignore insert")
	}

	// Custom shortcuts take precedence over built-in Files actions.
	custom := press(NewModel(), "^G", "Tab")
	custom.directory = m.directory
	custom.shortcuts["close"] = "c"
	custom = press(custom, "c")
	if custom.filesOpen {
		t.Fatal("Files copy key shadowed custom close shortcut")
	}

	screen.Close()
	want := "conf.d/'my '\\''file'\\'' $(id).txt'"
	if got := <-sent; got != want || strings.ContainsAny(got, "\r\n") {
		t.Fatalf("unexpected inserted PTY text %q, want %q", got, want)
	}
}

func TestBrowseFiles(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"home", "logs/-old", "other"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "logs"), filepath.Join(root, "home", "current")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "home"))
	m := testShell(t)
	m.panelLayout = panelLayout{filesOpen: true}
	m.pendingTicks[PanelFiles] = true
	read := func(cmd tea.Cmd) {
		t.Helper()
		if cmd == nil {
			t.Fatal("expected a directory read")
		}
		next, _ := m.Update(cmd())
		m = next.(Model)
	}
	key := func(msg tea.KeyPressMsg) {
		t.Helper()
		next, cmd := m.Update(msg)
		m = next.(Model)
		read(cmd)
	}
	selected := func() string { return m.visibleFiles()[m.selectedRow[PanelFiles]].rawName }
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	up := tea.KeyPressMsg{Code: 'h', Text: "h"}
	read(m.refreshDirectory())
	m = press(m, "^G", "Tab")

	// The parent selects the directory just left. A link opens its target.
	key(up)
	if m.directory.rawPath != root || selected() != "home" || m.browsing != root {
		t.Fatalf("up opened %q at %q", m.directory.rawPath, selected())
	}
	key(enter)
	if m.browsing != "" || selected() != "current" {
		t.Fatal("returning to the shell directory should follow the shell again")
	}
	key(enter)
	if m.directory.rawPath != filepath.Join(root, "home", "current") || selected() != "-old" {
		t.Fatalf("link opened %q", m.directory.rawPath)
	}
	if frame := ansi.Strip(m.View().Content); !strings.Contains(frame, "[browse]") || !strings.Contains(frame, "Esc Shell dir") {
		t.Fatalf("browsing is not marked:\n%s", frame)
	}

	// A read for the previous directory must not replace the open one.
	next, _ := m.Update(directoryInfo{path: "/stale", rawPath: "/stale"})
	if m = next.(Model); m.directory.rawPath == "/stale" {
		t.Fatal("accepted a stale directory")
	}

	// Esc steps back to the shell directory, then to the terminal.
	key(tea.KeyPressMsg{Code: tea.KeyEsc})
	if filepath.Base(m.directory.rawPath) != "home" || m.focus != FocusPanel {
		t.Fatal("Esc did not return to the shell directory")
	}

	// A cd in the shell ends browsing.
	key(up)
	m.shell.screen.SendText("cd ../other\r")
	for deadline := time.Now().Add(5 * time.Second); filepath.Base(m.directory.rawPath) != "other"; {
		if time.Now().After(deadline) {
			t.Fatalf("Files stayed at %q after cd", m.directory.rawPath)
		}
		read(m.refreshDirectory())
	}
	if m.browsing != "" {
		t.Fatal("still browsing after cd")
	}
	if m = press(m, "Esc"); m.focus != FocusTerm {
		t.Fatal("Esc did not return to the terminal")
	}

	m.Mode = ModeProduction
	if m.browse("/", "") != nil || m.browsing != "" {
		t.Fatal("read-only mode left the startup directory")
	}
}

func TestInsertedNames(t *testing.T) {
	for name, want := range map[string]string{"-rf": "./-rf", "- a": "'./- a'", "a-b": "a-b"} {
		if got, ok := shellQuote(name); !ok || got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", name, got, want)
		}
	}
}

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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

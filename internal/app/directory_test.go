package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

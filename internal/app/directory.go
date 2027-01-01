package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

type fileRow struct {
	name, rawName, size, perm, owner string
	dir, err                         bool
	openable                         bool // a directory or a link to one
	regular                          os.FileInfo
}

type directoryInfo struct {
	path, rawPath          string
	shellPath, browsing    string // shell directory and the browsed one this answers
	files                  []fileRow
	mounts                 []mountInfo
	truncated, unreadable  bool
	total, available, used uint64
}

func (d directoryInfo) usedPercent() int { return usedPercent(d.used, d.available) }

// A command may keep writing files long after the Enter refresh. Refresh
// the filesystem and visible entries even if the shell hasn't moved.
func (m *Model) refreshDirectory() tea.Cmd {
	visible := m.visiblePanels()
	files, disk := visible[PanelFiles], visible[PanelDisk]
	if (!m.readOnly() && m.shell == nil) || (!files && !disk) {
		return nil
	}
	if m.dirLoading {
		m.dirRefreshPending = true
		return nil
	}
	m.dirLoading = true
	pid := m.panelShellPID
	if !m.readOnly() {
		pid = m.shell.cmd.Process.Pid
	} else if pid == 0 {
		return func() tea.Msg {
			path, _ := os.Getwd()
			info := readDirectory(path, files)
			if disk {
				info.mounts = diskMounts()
			}
			return info
		}
	}
	previous, browsing := m.directory.shellPath, m.browsing
	return func() tea.Msg {
		shell := shellDirectory(pid)
		if runtime.GOOS == "darwin" && shell == "" {
			if previous == "" {
				// A cold lsof can time out as the login shell starts. Retry once.
				time.Sleep(250 * time.Millisecond)
				shell = shellDirectory(pid)
			} else {
				shell = previous // keep the list through a slow lsof
			}
		}
		path := shell
		if browsing != "" && shell == previous {
			path = browsing
		}
		info := readDirectoryWithin(path, files)
		info.shellPath, info.browsing = shell, browsing
		if disk {
			info.mounts = diskMounts()
		}
		return info
	}
}

// Listing a directory can block on a dead network mount inside it.
func readDirectoryWithin(path string, files bool) directoryInfo {
	info, ok := callWithin(3*time.Second, "directory:"+path, func() directoryInfo {
		return readDirectory(path, files)
	})
	if !ok {
		return directoryInfo{path: displayText(path), rawPath: path, unreadable: true}
	}
	return info
}

// browse shows another directory in Files without moving the shell. Files
// follows the shell again after Esc or the next directory change there.
func (m *Model) browse(path, selected string) tea.Cmd {
	if m.readOnly() || m.shell == nil || !filepath.IsAbs(path) {
		return nil
	}
	if path == m.directory.shellPath {
		path = ""
	}
	m.browsing, m.browseSelect = path, selected
	return m.refreshDirectory()
}

func (m *Model) browseParent() tea.Cmd {
	path := m.directory.rawPath
	if path == "" || path == "/" {
		return nil
	}
	return m.browse(filepath.Dir(path), filepath.Base(path))
}

func (m Model) visibleFiles() []fileRow {
	filter := m.panelFilters[PanelFiles]
	if !m.hideDotfiles && filter == "" {
		return m.directory.files
	}
	needle := strings.ToLower(filter)
	out := make([]fileRow, 0, len(m.directory.files))
	for _, row := range m.directory.files {
		raw := row.rawName
		if raw == "" {
			raw = row.name
		}
		if m.hideDotfiles && strings.HasPrefix(raw, ".") {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(row.name), needle) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (m *Model) clampSelection(kind PanelKind) {
	n := m.rowCount(kind)
	if n == 0 {
		m.selectedRow[kind] = 0
		return
	}
	m.selectedRow[kind] = min(max(0, m.selectedRow[kind]), n-1)
}

func (m *Model) updateDirectory(next directoryInfo) {
	if next.browsing != m.browsing {
		return // the user has opened another directory since this read began
	}
	if next.rawPath != m.browsing {
		m.browsing = "" // the shell changed directory
	}
	previous := m.directory
	oldFiles := m.visibleFiles()
	oldMount := ""
	if di := m.selectedRow[PanelDisk]; di >= 0 && di < len(previous.mounts) {
		oldMount = previous.mounts[di].rawMount
	}
	m.directory = next
	if len(next.mounts) == 0 {
		m.selectedRow[PanelDisk] = 0
	} else if oldMount != "" {
		if idx := slices.IndexFunc(next.mounts, func(mt mountInfo) bool { return mt.rawMount == oldMount }); idx >= 0 {
			m.selectedRow[PanelDisk] = idx
		} else {
			m.selectedRow[PanelDisk] = min(m.selectedRow[PanelDisk], len(next.mounts)-1)
		}
	} else {
		m.selectedRow[PanelDisk] = min(max(0, m.selectedRow[PanelDisk]), len(next.mounts)-1)
	}
	i := m.selectedRow[PanelFiles]
	if previous.rawPath != next.rawPath || previous.path != next.path {
		m.panelFilters[PanelFiles] = ""
		if m.activePanel == PanelFiles {
			m.filterActive = false
		}
		m.selectedRow[PanelFiles] = 0
		if i := slices.IndexFunc(m.visibleFiles(), func(row fileRow) bool {
			return m.browseSelect != "" && row.rawName == m.browseSelect
		}); i >= 0 {
			m.selectedRow[PanelFiles] = i
		}
		m.browseSelect = ""
		m.preview = nil
		return
	}
	newFiles := m.visibleFiles()
	if i >= len(oldFiles) {
		m.clampSelection(PanelFiles)
		m.preview = nil
		return
	}
	// Track the original name, since control characters in display labels
	// can make two different files look alike.
	old := oldFiles[i]
	index := slices.IndexFunc(newFiles, func(row fileRow) bool { return row.rawName == old.rawName })
	if index < 0 {
		m.selectedRow[PanelFiles] = min(i, max(0, len(newFiles)-1))
		m.preview = nil
		return
	}
	m.selectedRow[PanelFiles] = index
	if current := newFiles[index].regular; m.preview != nil &&
		(old.regular == nil || current == nil || !os.SameFile(old.regular, current)) {
		m.preview = nil
	}
}

func shellDirectory(pid int) string {
	if runtime.GOOS == "linux" {
		path, _ := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
		return path
	}
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn0").Output()
		if err == nil {
			for field := range bytes.SplitSeq(out, []byte{0}) {
				if bytes.HasPrefix(field, []byte("n/")) {
					return string(field[1:])
				}
			}
		}
	}
	return ""
}

func readDirectory(path string, files bool) directoryInfo {
	var info directoryInfo
	if !filepath.IsAbs(path) {
		return info
	}
	info.path = displayText(path)
	info.rawPath = path
	var stat syscall.Statfs_t
	if syscall.Statfs(path, &stat) == nil && stat.Blocks >= stat.Bfree {
		block := uint64(stat.Bsize)
		info.used = (stat.Blocks - stat.Bfree) * block
		info.total = stat.Blocks * block
		info.available = stat.Bavail * block
	}
	if !files {
		return info
	}
	dir, err := os.OpenFile(path, os.O_RDONLY|syscall.O_DIRECTORY, 0)
	if err != nil {
		info.unreadable = true
		return info
	}
	defer dir.Close()
	const limit = 256
	entries, err := dir.ReadDir(limit + 1)
	if err != nil && err != io.EOF {
		info.unreadable = true
		return info
	}
	if len(entries) > limit {
		info.truncated = true
		entries = entries[:limit]
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int {
		if a.IsDir() != b.IsDir() {
			if a.IsDir() {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name(), b.Name())
	})
	for _, entry := range entries {
		row := fileRow{name: displayText(entry.Name()), rawName: entry.Name(), dir: entry.IsDir(), size: "-"}
		row.openable = row.dir
		if entry.Type()&os.ModeSymlink != 0 {
			target, err := os.Stat(filepath.Join(path, entry.Name()))
			row.openable = err == nil && target.IsDir()
		}
		if row.dir {
			row.name += "/"
		}
		if meta, err := entry.Info(); err == nil {
			if meta.Mode().IsRegular() {
				row.size = formatBytes(uint64(meta.Size()))
				row.regular = meta
			}
			row.perm = meta.Mode().Perm().String()[1:]
			if stat, ok := meta.Sys().(*syscall.Stat_t); ok {
				row.owner = strconv.FormatUint(uint64(stat.Uid), 10)
			}
		} else {
			row.err = true
		}
		info.files = append(info.files, row)
	}
	return info
}

func displayText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '?'
		}
		return r
	}, s)
}

func formatBytes(n uint64) string {
	if n < 1024 {
		return fmt.Sprintf("%dB", n)
	}
	v := float64(n)
	for _, unit := range "KMGTPE" {
		v /= 1024
		if v < 1024 {
			return fmt.Sprintf("%.1f%c", v, unit)
		}
	}
	return "-"
}

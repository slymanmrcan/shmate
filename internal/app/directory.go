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
	name, size, perm, owner string
	dir, err                bool
	regular                 os.FileInfo
}

type directoryInfo struct {
	path, rawPath          string
	unchanged              bool
	files                  []fileRow
	truncated, unreadable  bool
	total, available, used uint64
}

func (d directoryInfo) usedPercent() int {
	if d.total == 0 {
		return -1
	}
	return int(float64(d.used) * 100 / float64(d.total))
}

func (m *Model) refreshDirectory() tea.Cmd {
	return m.queryDirectory(false)
}

// A delayed cd may finish long after the Enter refresh. On a timer, check
// only the shell path unless it changed. Never block input on filesystem I/O.
func (m *Model) queryDirectory(checkPath bool) tea.Cmd {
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
	if m.readOnly() {
		// The read-only view has no shell PID to inspect.
		return func() tea.Msg {
			path, _ := os.Getwd()
			return readDirectory(path, files)
		}
	}
	pid := m.shell.cmd.Process.Pid
	previous := m.directory.rawPath
	return func() tea.Msg {
		path := shellDirectory(pid)
		if runtime.GOOS == "darwin" && previous == "" && path == "" {
			// A cold lsof can time out as the login shell starts. Retry once.
			time.Sleep(250 * time.Millisecond)
			path = shellDirectory(pid)
		}
		if checkPath && path == previous {
			return directoryInfo{unchanged: true}
		}
		return readDirectory(path, files)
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
		row := fileRow{name: displayText(entry.Name()), dir: entry.IsDir(), size: "-"}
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

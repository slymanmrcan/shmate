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
}

type directoryInfo struct {
	path                   string
	files                  []fileRow
	truncated, unreadable  bool
	total, available, used uint64
}

func (m Model) directoryPanels() (files, disk bool) {
	layout := m.rects().Effective
	if layout == LayoutPure {
		return false, false
	}
	first, _ := m.primary.Active()
	second, _ := m.secondary.Active()
	return first == PanelFiles || layout == LayoutDual && second == PanelFiles,
		first == PanelDisk || layout == LayoutDual && second == PanelDisk
}

// Read only when a panel opens, after a submitted command, or on explicit
// refresh. Neither a slow filesystem nor process lookup should block typing.
func (m *Model) refreshDirectory() tea.Cmd {
	files, disk := m.directoryPanels()
	if m.shell == nil || (!files && !disk) {
		return nil
	}
	if m.loading {
		m.refreshPending = true
		return nil
	}
	m.loading = true
	pid := m.shell.cmd.Process.Pid
	return func() tea.Msg {
		return readDirectory(shellDirectory(pid), files)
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
	dir, err := os.Open(path)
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

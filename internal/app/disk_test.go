package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestReadLinuxMounts(t *testing.T) {
	procMounts := strings.Join([]string{
		"proc /proc proc rw,nosuid 0 0",
		"sysfs /sys sysfs rw 0 0",
		"tmpfs /run tmpfs rw 0 0",
		"overlay / overlay rw 0 0",
		"/dev/sda1 /var/lib/my\\040data ext4 rw 0 0",
		"/dev/sda2 /home xfs rw 0 0",
		"/dev/sda2 /home xfs rw 0 0",
		"/dev/loop0 /snap/core squashfs ro 0 0",
		"overlay /var/lib/docker/overlay2/abc overlay rw 0 0",
		"/dev/sdb1 /mnt/empty ext4 rw 0 0",
	}, "\n")
	stats := map[string][3]uint64{
		"/":                 {100 << 30, 40 << 30, 55 << 30},
		"/home":             {200 << 30, 150 << 30, 45 << 30},
		"/var/lib/my data":  {50 << 30, 10 << 30, 40 << 30},
		"/mnt/empty":        {0, 0, 0},
	}
	mounts := readLinuxMounts(strings.NewReader(procMounts), func(path string) (uint64, uint64, uint64, bool) {
		v, ok := stats[path]
		return v[0], v[1], v[2], ok
	})
	if len(mounts) != 3 {
		t.Fatalf("expected 3 real mounts, got %+v", mounts)
	}
	if mounts[0].rawMount != "/" || mounts[1].rawMount != "/home" || mounts[2].rawMount != "/var/lib/my data" {
		t.Fatalf("unexpected mount order or unescaping: %+v", mounts)
	}
	if mounts[0].usedPercent() != 40 || mounts[1].usedPercent() != 75 || mounts[2].fsType != "ext4" {
		t.Fatalf("unexpected mount metrics: %+v", mounts)
	}
}

func TestDiskPanelMultiMountAndCopy(t *testing.T) {
	m := resize(NewModel(), 120, 36)
	m.directory = directoryInfo{
		path:      "/home/user",
		rawPath:   "/home/user",
		total:     200 << 30,
		used:      150 << 30,
		available: 45 << 30,
		mounts: []mountInfo{
			{mount: "/", rawMount: "/", fsType: "ext4", total: 100 << 30, used: 40 << 30, available: 55 << 30},
			{mount: "/home", rawMount: "/home", fsType: "xfs", total: 200 << 30, used: 150 << 30, available: 45 << 30},
		},
	}
	m = press(m, "^G", "4", "^G", "Tab")
	if m.activePanel != PanelDisk || m.rowCount(PanelDisk) != 2 {
		t.Fatalf("expected focused Disk with 2 mounts, panel=%v rows=%d", m.activePanel, m.rowCount(PanelDisk))
	}
	m = press(m, "j")
	if m.selectedRow[PanelDisk] != 1 {
		t.Fatal("j did not select the second mount")
	}
	frame := ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "/home") || !strings.Contains(frame, "xfs") {
		t.Fatalf("missing selected mount or filesystem detail:\n%s", frame)
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m = next.(Model)
	if m.notice != "Copied mount" || cmd == nil {
		t.Fatalf("expected mount copy notice, got %q", m.notice)
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 || batch[0]() != tea.SetClipboard("/home")() {
		t.Fatal("expected OSC 52 clipboard write with selected mount path")
	}
	// Refresh preserves selected mount identity when a new mount is inserted before it.
	reordered := m.directory
	reordered.mounts = []mountInfo{
		{mount: "/", rawMount: "/", fsType: "ext4", total: 100 << 30, used: 40 << 30, available: 55 << 30},
		{mount: "/boot", rawMount: "/boot", fsType: "vfat", total: 1 << 30, used: 200 << 20, available: 800 << 20},
		{mount: "/home", rawMount: "/home", fsType: "xfs", total: 200 << 30, used: 150 << 30, available: 45 << 30},
	}
	m.updateDirectory(reordered)
	if m.selectedRow[PanelDisk] != 2 {
		t.Fatalf("mount selection did not follow /home across refresh, got %d", m.selectedRow[PanelDisk])
	}
}

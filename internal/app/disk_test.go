package app

import (
	"strings"
	"testing"
	"time"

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
		"/":                {100 << 30, 40 << 30, 55 << 30},
		"/home":            {200 << 30, 150 << 30, 45 << 30},
		"/var/lib/my data": {50 << 30, 10 << 30, 40 << 30},
		"/mnt/empty":       {0, 0, 0},
	}
	mounts := readLinuxMounts(strings.NewReader(procMounts), func(path string) (mountInfo, bool) {
		v, ok := stats[path]
		return mountInfo{total: v[0], used: v[1], available: v[2]}, ok && v[0] > 0
	})
	if len(mounts) != 3 {
		t.Fatalf("expected 3 real mounts, got %+v", mounts)
	}
	if mounts[0].rawMount != "/" || mounts[1].rawMount != "/home" || mounts[2].rawMount != "/var/lib/my data" {
		t.Fatalf("unexpected mount order or unescaping: %+v", mounts)
	}
	if mounts[0].usedPercent() != 43 || mounts[1].usedPercent() != 77 || mounts[2].fsType != "ext4" {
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

func TestMountsSharingDevice(t *testing.T) {
	stat := func(path string) (mountInfo, bool) {
		if path == "/mnt/nas" {
			return mountInfo{stalled: true}, true
		}
		return mountInfo{total: 100, used: 50, available: 50}, true
	}
	mounts := readLinuxMounts(strings.NewReader(strings.Join([]string{
		"/dev/vdb1 /etc/resolv.conf ext4 rw 0 0",
		"/dev/vdb1 /data ext4 rw 0 0",
		"/dev/vdb1 /etc/hosts ext4 rw 0 0",
		"nas:/export /mnt/nas nfs4 rw 0 0",
		"tank/a /tank/a zfs rw 0 0",
		"tank/b /tank/b zfs rw 0 0",
	}, "\n")), stat)
	var got []string
	for _, mount := range mounts {
		got = append(got, mount.rawMount)
	}
	if want := "/data /mnt/nas /tank/a /tank/b"; strings.Join(got, " ") != want {
		t.Fatalf("got %v, want %s", got, want)
	}
	if mounts[1].usedPercent() != -1 || !mounts[1].stalled {
		t.Fatal("a stalled mount must not claim to be empty")
	}
}

func TestUsedPercentMatchesDF(t *testing.T) {
	// 5% is reserved for root. Ordinary users have no space left.
	if got := usedPercent(95, 0); got != 100 {
		t.Fatalf("a full disk shows %d%%", got)
	}
	if usedPercent(1, 199) != 1 || usedPercent(0, 100) != 0 || usedPercent(0, 0) != -1 {
		t.Fatal("expected rounding up, an empty disk and an unknown disk")
	}
}

func TestCallWithinSkipsStuckCalls(t *testing.T) {
	release, finished := make(chan bool), make(chan bool)
	calls := 0
	call := func() int {
		calls++
		<-release
		defer close(finished)
		return 7
	}
	if _, ok := callWithin(time.Millisecond, t.Name(), call); ok {
		t.Fatal("a blocked call reported a result")
	}
	if _, ok := callWithin(time.Minute, t.Name(), call); ok {
		t.Fatal("a second call was not skipped")
	}
	close(release)
	<-finished
	if calls != 1 {
		t.Fatalf("started %d calls for one stuck mount", calls)
	}
	if v, ok := callWithin(time.Minute, t.Name()+"ok", func() int { return 3 }); !ok || v != 3 {
		t.Fatal("a prompt call lost its result")
	}
}

func TestDiskColumnsAlign(t *testing.T) {
	m := resize(NewModel(), 120, 36)
	m.directory = directoryInfo{path: "/", rawPath: "/", mounts: []mountInfo{
		{mount: "/", fsType: "ext4", total: 1 << 40, used: 999 << 30, available: 25 << 30},
		{mount: "/boot", fsType: "vfat", total: 1 << 20, used: 0, available: 1 << 20},
		{mount: "/mnt/nas", fsType: "nfs4", stalled: true},
	}}
	lines := m.renderDisk(82, 7, true)
	column := strings.Index(ansi.Strip(lines[0]), "USAGE")
	for _, line := range lines[1:4] {
		bar := strings.IndexAny(ansi.Strip(line), m.theme.Glyphs.BarFill+m.theme.Glyphs.BarEmpty)
		if got := ansi.StringWidth(ansi.Strip(line)[:max(0, bar)]); got != column {
			t.Errorf("bar at column %d, want %d: %q", got, column, ansi.Strip(line))
		}
	}
	if !strings.Contains(ansi.Strip(lines[3]), "not responding") {
		t.Fatal("missing the stalled mount state")
	}
}

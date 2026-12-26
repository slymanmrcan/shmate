package app

import (
	"net"
	"strings"
	"testing"
	"testing/fstest"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestLocalIP(t *testing.T) {
	var addrs []net.Addr
	for _, ip := range []string{"127.0.0.1", "fe80::1", "2001:db8::1", "172.17.0.1", "10.0.0.5"} {
		addrs = append(addrs, &net.IPNet{IP: net.ParseIP(ip)})
	}
	for _, tc := range []struct {
		count     int
		ssh, want string
	}{
		{2, "", "-"},
		{3, "", "2001:db8::1"},
		{5, "", "172.17.0.1"},
		{5, "192.0.2.1 123 10.0.0.5 22", "10.0.0.5"},
		{5, "192.0.2.1 123 192.0.2.2 22", "172.17.0.1"},
	} {
		if got := localIP(addrs[:tc.count], tc.ssh); got != tc.want {
			t.Errorf("localIP(%q) = %s, want %s", tc.ssh, got, tc.want)
		}
	}
}

func TestLinuxSystemDetails(t *testing.T) {
	root := t.TempDir()
	info := readSystem(fstest.MapFS{})
	info.readLinuxDetails(root)
	if info.updates != -1 || info.reboot != "Not flagged" || info.osName != "" {
		t.Fatalf("unexpected missing data: %+v", info)
	}
	writeSystemFixture(t, root, "etc/os-release", "ID=ubuntu\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\n")
	writeSystemFixture(t, root, "var/lib/update-notifier/updates-available", "12 updates can be applied immediately.\n3 updates are standard security updates.\n")
	writeSystemFixture(t, root, "run/reboot-required", "")
	info.readLinuxDetails(root)
	if info.osName != "Ubuntu 24.04 LTS" || info.updates != 12 || info.reboot != "Required" {
		t.Fatalf("unexpected Linux details: %+v", info)
	}
	m := NewModel()
	info.ip = "10.0.0.5"
	m.system = info
	for _, size := range []Rect{{80, 24}, {144, 32}} {
		m = resize(m, size.W, size.H)
		view := ansi.Strip(m.renderSplitPane(PanelSys, m.rects().System, false))
		for _, want := range []string{"HOST", "Ubuntu 24.04 LTS", "IP", info.ip, "UPDATES", "12 available", "REBOOT", "Required"} {
			if !strings.Contains(view, want) {
				t.Errorf("missing %q at %v: %s", want, size, view)
			}
		}
		if strings.Contains(view, "COLORS") || strings.Contains(view, "PID") ||
			lipgloss.Width(view) != m.rects().System.W || lipgloss.Height(view) != m.rects().System.H {
			t.Fatalf("bad system panel at %v: %s", size, view)
		}
	}
}

func TestUpdateCount(t *testing.T) {
	for input, want := range map[string]int{
		"0 updates can be applied immediately.":    0,
		"1 update can be applied immediately.":     1,
		"\n  23 packages can be updated.\n":        23,
		"7 updates are standard security updates.": -1,
		"-1 packages can be updated.":              -1,
		"unavailable":                              -1,
	} {
		if got := updateCount(input); got != want {
			t.Errorf("count(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestSystemMetrics(t *testing.T) {
	proc := fstest.MapFS{
		"uptime":  {Data: []byte("93780.20 123.45\n")},
		"loadavg": {Data: []byte("0.04 0.25 0.87 1/320 1701\n")},
		"meminfo": {Data: []byte("MemTotal: 8388608 kB\nMemFree: 256 kB\nMemAvailable: 2097152 kB\n")},
	}
	if got := readSystem(proc); got.load != "0.04 0.25 0.87" || got.uptime != "1d 02h 03m" || got.memory != "6.0G / 8.0G" || got.ram != 75 {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
	delete(proc, "uptime")
	proc["loadavg"].Data = []byte("NaN 0.25 0.87")
	proc["meminfo"].Data = []byte("MemTotal: 100 kB\nMemAvailable: 101 kB\n")
	if got := readSystem(proc); got.load != "-" || got.memory != "-" || got.uptime != "-" {
		t.Fatalf("missing or invalid data shown as valid: %+v", got)
	}
}

func TestCPUTicks(t *testing.T) {
	stat := &fstest.MapFile{Data: []byte("cpu  15 1 4 60 10 4 2 4 9 1\ncpu0 1 2 3 4\n")}
	proc := fstest.MapFS{"stat": stat}
	first := readSystem(proc)
	if first.busy != 30 || first.total != 100 || first.cpuUsage(systemInfo{}) != -1 {
		t.Fatalf("bad baseline %+v", first)
	}
	stat.Data = []byte("cpu 35 1 4 120 30 4 2 4 10 1\n")
	second := readSystem(proc)
	if second.cpuUsage(first) != 20 || first.cpuUsage(second) != -1 || first.cpuUsage(first) != -1 {
		t.Fatal("invalid deltas or guest/idle accounting")
	}
	for _, bad := range []string{"cpu", "cpu0 0 1 2 3", "cpu 1 x 3 4", "cpu 1 2 3 -1"} {
		if _, n := cpuTicks(bad); n != 0 {
			t.Errorf("accepted malformed counters %q", bad)
		}
	}
}

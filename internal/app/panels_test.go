package app

import (
	"net"
	"net/netip"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSocketSnapshot(t *testing.T) {
	if runtime.GOOS == "linux" {
		for _, table := range []string{"tcp", "udp"} {
			if _, err := os.Stat("/proc/net/" + table); err != nil {
				t.Skipf("%s table unavailable", table)
			}
		}
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	got := portsSnapshot()
	for _, want := range []portRow{
		{"tcp", netip.MustParseAddrPort(listener.Addr().String())},
		{"udp", netip.MustParseAddrPort(udp.LocalAddr().String())},
	} {
		if slices.Contains(got.rows, want) {
			owner := strconv.Itoa(os.Getpid()) + "/"
			if !slices.ContainsFunc(got.owners[want], func(s string) bool { return strings.HasPrefix(s, owner) }) {
				t.Errorf("missing process for our own %s listener", want.proto)
			}
			continue
		}
		if got.partial && len(got.rows) == maxPortRows {
			t.Skip("socket table exceeds panel limit")
		}
		t.Errorf("missing test socket in local %s snapshot", want.proto)
	}
}

func TestPanelRefresh(t *testing.T) {
	m := resize(testShell(t), 120, 36)
	m = press(m, "^G", "1", "^G", "2", "^G", "3")
	if m.refreshPanels(panelSet{}) != nil {
		t.Fatal("hidden panels should not request data")
	}
	m = press(m, "^G")
	next, cmd := m.Update(tea.KeyPressMsg{Code: '3', Text: "3"})
	m = next.(Model)
	if cmd == nil || !m.portsLoading || m.sysLoading || m.refreshPanels(panelSet{}) != nil {
		t.Fatal("expected only one pending socket snapshot")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 || !m.pendingTicks[PanelPorts] {
		t.Fatal("expected a single snapshot and timer")
	}
	next, cmd = m.Update(batch[0]())
	m = next.(Model)
	if cmd != nil || m.portsLoading {
		t.Fatal("snapshot completion should not start a second timer")
	}
	m = press(m, "^G", "2")
	if !m.sysLoading || m.portsLoading {
		t.Fatal("only the newly visible panel should refresh")
	}
	m = press(m, "^G", "z")
	if m.refreshPanels(panelSet{}) != nil {
		t.Fatal("Zen should not trigger any reads")
	}
	for _, kind := range []PanelKind{PanelSys, PanelPorts, PanelFiles} {
		next, cmd := m.Update(panelTick(kind))
		m = next.(Model)
		if cmd != nil || m.pendingTicks[kind] {
			t.Fatalf("hidden %v still polling", kind)
		}
	}
}

func TestVisibleTimers(t *testing.T) {
	m := NewModel()
	m.Mode = ModeProduction
	next, _ := m.Update(refreshPanelsMsg{})
	m = next.(Model)
	if m.pendingTicks != (panelSet{PanelFiles: true, PanelSys: true, PanelPorts: true}) {
		t.Fatal("expected shared directory, System and Ports timers in production")
	}
	next, _ = m.Update(panelTick(PanelSys))
	m = next.(Model)
	if !m.sysLoading || !m.pendingTicks[PanelSys] || m.refreshPanels(m.visiblePanels()) != nil {
		t.Fatal("slow read should keep one timer")
	}
	next, _ = m.Update(systemInfo{total: 100, busy: 30})
	next, _ = next.Update(portsInfo{})
	next, cmd := next.Update(panelTick(PanelSys))
	m = next.(Model)
	if cmd == nil || !m.sysLoading || m.portsLoading {
		t.Fatal("system tick should only read system data")
	}
	next, _ = m.Update(systemInfo{total: 200, busy: 75})
	m = next.(Model)
	if m.system.cpu != 45 {
		t.Fatalf("unexpected usage %d", m.system.cpu)
	}
	m = resize(m, 79, 24)
	if m.pollPanel(PanelSys) != nil || m.pollPanel(PanelPorts) != nil || m.system.total != 0 {
		t.Fatal("narrow mode should pause polling and discard CPU baseline")
	}
}

func TestSystemTrendsUseOnlyVisibleSamples(t *testing.T) {
	for _, test := range []struct{ locale, want string }{
		{"C", ".:-=+*#%"},
		{"en_US.UTF-8", "▁▂▃▄▅▆▇█"},
	} {
		t.Setenv("LC_ALL", test.locale)
		m := NewModel()
		m.Mode = ModeSafe
		for _, cpu := range []int{-1, 100, 0, 13, 25, 38, 50, 63, 75, 100} {
			next, _ := m.Update(systemInfo{cpu: cpu, ram: -1})
			m = next.(Model)
		}
		if len(m.cpuHistory) != trendWidth || m.trend(m.cpuHistory) != test.want ||
			m.trend(m.ramHistory) != "        " {
			t.Fatalf("unexpected trends: %v / %v", m.cpuHistory, m.ramHistory)
		}
		m = press(m, "^G", "z")
		next, _ := m.Update(systemInfo{cpu: 21, ram: 45})
		m = next.(Model)
		if len(m.cpuHistory)+len(m.ramHistory) != 0 {
			t.Fatal("a hidden panel retained previous or late samples")
		}
	}
}

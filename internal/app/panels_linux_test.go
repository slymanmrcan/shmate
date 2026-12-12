package app

import (
	"net"
	"net/netip"
	"os"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestLinuxSocketSnapshot(t *testing.T) {
	if _, err := os.Stat("/proc/net/tcp"); err != nil {
		t.Skip("TCP table unavailable")
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	want := portRow{"tcp", netip.MustParseAddrPort(listener.Addr().String())}
	got := readPorts(os.DirFS("/proc/net"))
	if !slices.Contains(got.rows, want) {
		if got.partial && len(got.rows) == maxPortRows {
			t.Skip("socket table exceeds panel limit")
		}
		t.Fatal("missing test listener in local TCP snapshot")
	}
}

func TestLinuxPanelRefresh(t *testing.T) {
	m := resize(testShell(t), 120, 36)
	m = press(m, "^G", "1", "^G", "2", "^G", "3")
	if m.refreshPanels(panelSet{}) != nil {
		t.Fatal("hidden panels should not read procfs")
	}
	m = press(m, "^G")
	next, cmd := m.Update(tea.KeyPressMsg{Code: '3', Text: "3"})
	m = next.(Model)
	if cmd == nil || !m.portsLoading || m.sysLoading || m.refreshPanels(panelSet{}) != nil {
		t.Fatal("expected only one pending socket snapshot")
	}
	next, cmd = m.Update(cmd())
	m = next.(Model)
	if cmd != nil || m.portsLoading {
		t.Fatal("snapshot should complete without polling")
	}
	m = press(m, "^G", "2")
	if !m.sysLoading || m.portsLoading {
		t.Fatal("only the newly visible panel should refresh")
	}
	m = press(m, "^G", "z")
	if m.refreshPanels(panelSet{}) != nil {
		t.Fatal("Zen should not trigger any reads")
	}
}

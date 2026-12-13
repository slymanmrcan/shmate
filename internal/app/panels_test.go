package app

import (
	"net"
	"net/netip"
	"os"
	"runtime"
	"slices"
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

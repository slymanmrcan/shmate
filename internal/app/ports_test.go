package app

import (
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const socketHeader = "  sl  local_address rem_address st\n"

func TestSocketTables(t *testing.T) {
	tables := fstest.MapFS{
		"tcp": {Data: []byte(socketHeader +
			"0: 0100007F:1538 00000000:0000 0A\n" +
			"1: 0100007F:1538 0100007F:BEEF 01\n")},
		"tcp6": {Data: []byte(socketHeader + "0: 00000000000000000000000001000000:01BB 0:0000 0A\n")},
		"udp": {Data: []byte(socketHeader +
			"0: 00000000:0035 00000000:0000 07\n" +
			"1: 0100007F:0035 0100007F:9876 01\n")},
		"udp6": {Data: []byte(socketHeader)},
	}
	got := readPorts(tables)
	want := []portRow{
		{"udp", netip.MustParseAddrPort("0.0.0.0:53")},
		{"tcp6", netip.MustParseAddrPort("[::1]:443")},
		{"tcp", netip.MustParseAddrPort("127.0.0.1:5432")},
	}
	if got.partial || got.unavailable || len(got.rows) != len(want) {
		t.Fatalf("unexpected socket list: %+v", got)
	}
	for i, row := range want {
		if got.rows[i] != row {
			t.Errorf("row %d = %+v, want %+v", i, got.rows[i], row)
		}
	}
}

func TestSocketTableLimits(t *testing.T) {
	if got := readPorts(fstest.MapFS{}); !got.unavailable {
		t.Fatal("missing tables must not look empty")
	}
	const row = "0: 0100007F:01BB 00000000:0000 0A\n"
	var many strings.Builder
	many.WriteString(socketHeader)
	for i := 1; i <= maxPortRows+1; i++ {
		fmt.Fprintf(&many, "0: 0100007F:%04X 00000000:0000 0A\n", i)
	}
	for _, test := range []struct {
		text  string
		count int
	}{
		{socketHeader + row, 1},
		{socketHeader + "invalid\n0: ZZZZZZZZ:AAAA 0:0 0A\n" + row, 1},
		{many.String(), maxPortRows},
		{socketHeader + strings.Repeat(row, maxPortRows+1), 1}, // same endpoint, many sockets
		{socketHeader + strings.Repeat("0: 0100007F:01BB 0100007F:ABCD 01\n", 40000) + row, 0},
	} {
		got := readPorts(fstest.MapFS{"tcp": {Data: []byte(test.text)}})
		if !got.partial || got.unavailable || len(got.rows) != test.count {
			t.Errorf("partial=%t unavailable=%t count=%d, want %d",
				got.partial, got.unavailable, len(got.rows), test.count)
		}
	}
}

func TestProcOwners(t *testing.T) {
	const record = "0: 0100007F:01BB 00000000:0000 0A 0:0 0:0 0 1000 0 12345 1\n"
	info := readPorts(fstest.MapFS{"tcp": {Data: []byte(socketHeader + record)}})
	dir := t.TempDir()
	for _, pid := range []string{"11", "12"} {
		fd := filepath.Join(dir, pid, "fd")
		if err := os.MkdirAll(fd, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, pid, "comm"), []byte("demo\x1b\n"), 0600); err != nil {
			t.Fatal(err)
		}
		for name, target := range map[string]string{"1": "socket:[12345]", "2": "socket:[12345]", "3": "socket:[54321]"} {
			if err := os.Symlink(target, filepath.Join(fd, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	info.readOwners(filepath.Join(dir, "missing"))
	if len(info.rows) != 1 || len(info.owners) != 0 {
		t.Fatal("missing process data should preserve endpoints")
	}
	info.readOwners(dir)
	owners := info.owners[info.rows[0]]
	slices.Sort(owners)
	if !slices.Equal(owners, []string{"11/demo?", "12/demo?"}) {
		t.Fatalf("unexpected owners %q", owners)
	}
}

func TestPortIdentityOnLiveUpdate(t *testing.T) {
	m := NewModel()
	m.ports = fixturePorts()
	m = press(m, "^G", "Tab", "3", "G")
	row := m.ports.rows[1]
	info := portsInfo{rows: []portRow{row}}
	info.addOwner(row, "123", "db")
	next, _ := m.Update(info)
	m = next.(Model)
	if m.selectedRow[PanelPorts] != 0 || !strings.Contains(m.View().Content, "loopback  PID 123/db") {
		t.Fatal("refresh lost selected endpoint or process details")
	}
	next, _ = m.Update(fixturePorts())
	m = next.(Model)
	if m.selectedRow[PanelPorts] != 1 || strings.Contains(m.View().Content, "123/db") {
		t.Fatal("reordering switched endpoint or retained a stale process")
	}
}

func TestPortSelectionAndWarnings(t *testing.T) {
	m := NewModel()
	m.ports = fixturePorts()
	m.ports.partial = true
	m.ports.rows[1].local = netip.MustParseAddrPort("[2001:db8:aaaa:bbbb:cccc:dddd:eeee:ffff]:65432")
	m = press(m, "^G", "Tab", "3", "G")
	lines := m.renderPorts(24, 2, true)
	if len(lines) != 2 || !strings.Contains(lines[0], "Partial list") ||
		!strings.HasSuffix(ansi.Strip(lines[1]), ":65432") || lipgloss.Width(lines[1]) != 24 {
		t.Fatalf("warning or selected IPv6 port lost: %q", lines)
	}
	next, _ := m.Update(portsInfo{unavailable: true})
	m = next.(Model)
	if m.selectedRow[PanelPorts] != 0 || !strings.Contains(m.View().Content, "Socket data unavailable") {
		t.Fatal("refresh left stale results")
	}
}

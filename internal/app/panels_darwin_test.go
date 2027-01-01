package app

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestDarwinMemory(t *testing.T) {
	info := systemSnapshot()
	if !strings.Contains(info.memory, " / ") {
		t.Fatalf("expected macOS used and total memory, got %q", info.memory)
	}
	m := NewModel()
	m.system = info
	if !strings.Contains(m.View().Content, info.memory) {
		t.Fatal("the System panel should show RAM on macOS")
	}
}

func TestIOStat(t *testing.T) {
	const first = "  cpu    load average\n us sy id   1m   5m   15m\n  9 4 87  2.4 2.1 3.2\n"
	if parseIOStat(first+" 12  6 82  2.4 2.1 3.2\n") != 18 {
		t.Fatal("expected busy CPU from the second sample")
	}
	for _, s := range []string{"", first, first + "1 2 101 4 5 6", first + "1 2 bad 4 5 6"} {
		if parseIOStat(s) != -1 {
			t.Errorf("accepted bad sample %q", s)
		}
	}
}

func TestLsofPorts(t *testing.T) {
	listener := "f9\ntIPv4\nPTCP\nn127.0.0.1:8080\n"
	got := parseLsofPorts("p12\ncserver\n" + listener + "p13\nctest\x1b\n" + listener +
		"f4\ntIPv6\nPTCP\nn[::1]:443\n" +
		"f3\ntIPv6\nPTCP\nn127.0.0.1:8554\n" + // dual-stack socket
		"f5\ntIPv4\nPUDP\nn*:53\n" +
		"f6\ntIPv6\nPUDP\nn*:5353\n" +
		"f7\ntIPv4\nPUDP\nn*:*\n" +
		"f8\ntIPv4\nPUDP\nn127.0.0.1:1234->127.0.0.1:53\n")
	want := []portRow{
		{"udp", netip.MustParseAddrPort("0.0.0.0:53")},
		{"tcp6", netip.MustParseAddrPort("[::1]:443")},
		{"udp6", netip.MustParseAddrPort("[::]:5353")},
		{"tcp", netip.MustParseAddrPort("127.0.0.1:8080")},
		{"tcp6", netip.MustParseAddrPort("[::ffff:127.0.0.1]:8554")},
	}
	if got.partial || got.unavailable || !slices.Equal(got.rows, want) {
		t.Fatalf("unexpected lsof rows: %+v", got)
	}
	if scope, _ := want[4].bindScope(); scope != "LOCAL" {
		t.Fatalf("a mapped loopback address is %s", scope)
	}
	if !slices.Equal(got.owners[want[3]], []string{"12/server", "13/test?"}) {
		t.Fatal("shared endpoint lost process information")
	}
}

func TestLsofPortLimits(t *testing.T) {
	const prefix = "f4\ntIPv4\nPTCP\nn"
	for _, input := range []string{"f1\nn*:53\n", prefix + "*:65536\n", prefix + "*:80", prefix + "[::1]:80\n"} {
		if got := parseLsofPorts(input); !got.partial || len(got.rows) != 0 {
			t.Errorf("accepted malformed record %q", input)
		}
	}
	var data strings.Builder
	for n := 1; n <= maxPortRows+1; n++ {
		data.WriteString(prefix + "*:" + strconv.Itoa(n) + "\n")
	}
	if got := parseLsofPorts(data.String()); !got.partial || len(got.rows) != maxPortRows {
		t.Fatalf("partial=%v, rows=%d", got.partial, len(got.rows))
	}
}

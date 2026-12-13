package app

import (
	"bufio"
	"cmp"
	"encoding/binary"
	"io"
	"io/fs"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

const maxPortRows = 256

type portRow struct {
	proto string
	local netip.AddrPort
}

type portsInfo struct {
	rows                 []portRow
	partial, unavailable bool
}

// Read only local socket tables. A bind address says nothing about firewall
// rules or reachability from another machine.
func readPorts(netDir fs.FS) portsInfo {
	var info portsInfo
	tables := 0
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, err := netDir.Open(proto)
		if err != nil {
			info.partial = true
			continue
		}
		ok := info.readTable(f, proto)
		f.Close()
		if ok {
			tables++
		} else {
			info.partial = true
		}
		if len(info.rows) == maxPortRows {
			info.partial = true
			break
		}
	}
	info.unavailable = tables == 0
	info.sortRows()
	return info
}

func (info *portsInfo) sortRows() {
	slices.SortFunc(info.rows, func(a, b portRow) int {
		return cmp.Or(cmp.Compare(a.local.Port(), b.local.Port()), strings.Compare(a.proto, b.proto), a.local.Addr().Compare(b.local.Addr()))
	})
}

func (info *portsInfo) readTable(r io.Reader, proto string) bool {
	// Busy hosts can have very large tables of established connections.
	limited := &io.LimitedReader{R: r, N: 1 << 20}
	scanner := bufio.NewScanner(limited)
	if !scanner.Scan() || !strings.Contains(scanner.Text(), "local_address") {
		return false
	}
	state := "0A" // TCP_LISTEN
	if strings.HasPrefix(proto, "udp") {
		state = "07" // bound UDP socket without a connected peer
	}
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			info.partial = true
			continue
		}
		if fields[3] != state {
			continue
		}
		local, ok := parseLocalAddress(fields[1], strings.HasSuffix(proto, "6"))
		if !ok {
			info.partial = true
			continue
		}
		info.rows = append(info.rows, portRow{proto, local})
		if len(info.rows) == maxPortRows {
			break
		}
	}
	if scanner.Err() != nil || limited.N == 0 {
		info.partial = true
	}
	return true
}

// procfs prints each 32-bit word in host byte order, including in IPv6.
func parseLocalAddress(field string, ipv6 bool) (netip.AddrPort, bool) {
	address, port, _ := strings.Cut(field, ":")
	n, err := strconv.ParseUint(port, 16, 16)
	if err != nil || n == 0 || len(port) != 4 {
		return netip.AddrPort{}, false
	}
	var buf [16]byte
	size := 4
	if ipv6 {
		size = 16
	}
	if len(address) != size*2 {
		return netip.AddrPort{}, false
	}
	for i := 0; i < size; i += 4 {
		word, err := strconv.ParseUint(address[2*i:2*i+8], 16, 32)
		if err != nil {
			return netip.AddrPort{}, false
		}
		binary.NativeEndian.PutUint32(buf[i:], uint32(word))
	}
	addr, _ := netip.AddrFromSlice(buf[:size])
	return netip.AddrPortFrom(addr, uint16(n)), true
}

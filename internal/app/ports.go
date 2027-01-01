package app

import (
	"bufio"
	"cmp"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const maxPortRows = 256

type portRow struct {
	proto string
	local netip.AddrPort
}

func (r portRow) bindScope() (string, string) {
	addr := r.local.Addr().Unmap()
	if addr.IsLoopback() {
		return "LOCAL", "loopback"
	}
	if addr.IsUnspecified() {
		return "ANY", "all interfaces"
	}
	return "BOUND", "specific address"
}

type portsInfo struct {
	rows                 []portRow
	owners               map[portRow][]string
	inodes               map[string]portRow
	partial, unavailable bool
}

func (m Model) visiblePorts() []portRow {
	filter := m.panelFilters[PanelPorts]
	if filter == "" {
		return m.ports.rows
	}
	needle := strings.ToLower(filter)
	out := make([]portRow, 0, len(m.ports.rows))
	for _, row := range m.ports.rows {
		scope, _ := row.bindScope()
		if strings.Contains(strings.ToLower(row.proto), needle) ||
			strings.Contains(strings.ToLower(row.local.String()), needle) ||
			strings.Contains(strings.ToLower(scope), needle) {
			out = append(out, row)
			continue
		}
		for _, owner := range m.ports.owners[row] {
			if strings.Contains(strings.ToLower(owner), needle) {
				out = append(out, row)
				break
			}
		}
	}
	return out
}

func (info *portsInfo) addOwner(row portRow, pid, name string) {
	n, err := strconv.ParseUint(pid, 10, 31)
	if err != nil || n == 0 {
		return
	}
	if info.owners == nil {
		info.owners = make(map[portRow][]string)
	}
	label := pid
	if name != "" {
		label += "/" + displayText(name)
	}
	owners := info.owners[row]
	if len(owners) < 32 && !slices.Contains(owners, label) {
		info.owners[row] = append(owners, label)
	}
}

// Match socket inodes to visible descriptors. A process can disappear or
// deny access at any step. Keep its endpoint even when attribution fails.
func (info *portsInfo) readOwners(proc string) {
	if len(info.inodes) == 0 {
		return
	}
	root, err := os.Open(proc)
	if err != nil {
		return
	}
	defer root.Close()
	deadline := time.Now().Add(200 * time.Millisecond)
	remaining := 16384
	entries, _ := root.Readdirnames(4096)
	for _, pid := range entries {
		if remaining <= 0 || time.Now().After(deadline) {
			return
		}
		if _, err := strconv.ParseUint(pid, 10, 31); err != nil {
			continue
		}
		dir := filepath.Join(proc, pid, "fd")
		fds, err := os.Open(dir)
		if err != nil {
			continue
		}
		names, _ := fds.Readdirnames(remaining)
		fds.Close()
		remaining -= len(names)
		for i, fd := range names {
			if i%64 == 0 && time.Now().After(deadline) {
				return
			}
			target, err := os.Readlink(filepath.Join(dir, fd))
			if err != nil {
				continue
			}
			if row, ok := info.inodes[target]; ok {
				comm, _ := os.ReadFile(filepath.Join(proc, pid, "comm"))
				info.addOwner(row, pid, strings.TrimSuffix(string(comm), "\n"))
			}
		}
	}
}

// Read only local socket tables. A bind address says nothing about firewall
// rules or reachability from another machine.
func readPorts(netDir fs.FS) portsInfo {
	var info portsInfo
	tables := 0
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, err := netDir.Open(proto)
		if err != nil {
			// With IPv6 disabled the kernel has no tcp6 and udp6 tables.
			if !strings.HasSuffix(proto, "6") || !errors.Is(err, fs.ErrNotExist) {
				info.partial = true
			}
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
	info.rows = slices.Compact(info.rows)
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
		row := portRow{proto, local}
		if len(fields) > 9 {
			if inode, err := strconv.ParseUint(fields[9], 10, 64); err == nil && inode != 0 {
				if info.inodes == nil {
					info.inodes = make(map[string]portRow)
				}
				info.inodes["socket:["+fields[9]+"]"] = row
			}
		}
		info.rows = append(info.rows, row)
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

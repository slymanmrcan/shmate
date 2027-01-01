package app

import (
	"context"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func systemSnapshot() systemInfo {
	info := systemInfo{memory: "-", cpu: -1, ram: -1}
	// With zero disk columns the second CPU sample covers one second.
	// The first is the average since boot. Keep release builds CGO-free.
	ctx, cancel := context.WithTimeout(context.Background(), 1800*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/sbin/iostat", "-n", "0", "-c", "2", "-w", "1")
	cmd.Env = []string{"LC_ALL=C"}
	if out, err := cmd.Output(); err == nil {
		info.cpu = parseIOStat(string(out))
	}
	total, totalErr := unix.SysctlUint64("hw.memsize")
	free, freeErr := unix.SysctlUint32("vm.page_free_count")
	fileBacked, fileErr := unix.SysctlUint32("vm.page_pageable_external_count")
	if totalErr != nil || freeErr != nil || fileErr != nil {
		return info
	}
	// Estimate usage excluding free pages and the file cache.
	available := (uint64(free) + uint64(fileBacked)) * uint64(os.Getpagesize())
	info.setMemory(total, available)
	return info
}

func parseIOStat(data string) int {
	lines := strings.Split(strings.TrimSpace(data), "\n")
	if len(lines) < 4 || !strings.HasPrefix(strings.Join(strings.Fields(lines[1]), " "), "us sy id ") {
		return -1
	}
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) != 6 {
		return -1
	}
	idle, err := strconv.Atoi(fields[2])
	if err != nil || idle < 0 || idle > 100 {
		return -1
	}
	return 100 - idle
}

func portsSnapshot() portsInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Request only the executable name, never command arguments.
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-iUDP", "-FpcftPn")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return portsInfo{unavailable: true}
	}
	const limit = 1 << 20
	data, readErr := io.ReadAll(io.LimitReader(out, limit+1))
	out.Close()
	waitErr := cmd.Wait()
	info := parseLsofPorts(string(data))
	if readErr != nil || waitErr != nil || len(data) > limit {
		info.partial = true
		info.unavailable = len(info.rows) == 0
	}
	return info
}

func parseLsofPorts(data string) portsInfo {
	var info portsInfo
	var family, proto, pid, name string
	seen := make(map[portRow]bool)
	for record := range strings.Lines(data) {
		line, complete := strings.CutSuffix(record, "\n")
		if !complete {
			info.partial = true
			break
		}
		if line == "" {
			continue
		}
		value := line[1:]
		switch line[0] {
		case 'p':
			pid, name, family, proto = value, "", "", ""
		case 'c':
			name = value
		case 'f':
			family, proto = "", ""
		case 't':
			family = value
		case 'P':
			proto = strings.ToLower(value)
		case 'n':
			if strings.Contains(value, "->") || strings.HasSuffix(value, ":*") {
				continue // connected or unbound UDP
			}
			if (proto != "tcp" && proto != "udp") || (family != "IPv4" && family != "IPv6") {
				info.partial = true
				continue
			}
			if family == "IPv6" {
				proto += "6"
				value = strings.Replace(value, "*:", "[::]:", 1)
			} else {
				value = strings.Replace(value, "*:", "0.0.0.0:", 1)
			}
			local, err := netip.ParseAddrPort(displayText(value))
			if err == nil && family == "IPv6" && local.Addr().Is4() {
				// lsof prints an IPv4-mapped address of a dual-stack socket in
				// dotted form. Keep it mapped, as in /proc/net/tcp6.
				local = netip.AddrPortFrom(netip.AddrFrom16(local.Addr().As16()), local.Port())
			}
			if err != nil || local.Port() == 0 || local.Addr().Is6() != (family == "IPv6") {
				info.partial = true
				continue
			}
			row := portRow{proto, local}
			info.addOwner(row, pid, name)
			if seen[row] {
				continue // shared descriptors can appear in several processes
			}
			seen[row] = true
			info.rows = append(info.rows, row)
		}
		if len(info.rows) == maxPortRows {
			info.partial = true
			break
		}
	}
	info.sortRows()
	return info
}

func diskMounts() []mountInfo {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n <= 0 {
		return nil
	}
	buf := make([]unix.Statfs_t, n+4)
	n, err = unix.Getfsstat(buf, unix.MNT_NOWAIT)
	if err != nil || n <= 0 {
		return nil
	}
	seen := make(map[string]bool)
	var mounts []mountInfo
	for _, st := range buf[:n] {
		if st.Blocks == 0 || st.Blocks < st.Bfree {
			continue
		}
		fsType := unix.ByteSliceToString(st.Fstypename[:])
		rawMount := unix.ByteSliceToString(st.Mntonname[:])
		if rawMount == "" || seen[rawMount] || isVirtualFS(fsType) {
			continue
		}
		if strings.HasPrefix(rawMount, "/System/Volumes/") || strings.HasPrefix(rawMount, "/private/var/vm") || rawMount == "/dev" {
			continue
		}
		seen[rawMount] = true
		block := uint64(st.Bsize)
		mounts = append(mounts, mountInfo{
			mount:     displayText(rawMount),
			rawMount:  rawMount,
			fsType:    displayText(fsType),
			total:     st.Blocks * block,
			used:      (st.Blocks - st.Bfree) * block,
			available: st.Bavail * block,
		})
		if len(mounts) >= maxMountRows {
			break
		}
	}
	sortMounts(mounts)
	return mounts
}

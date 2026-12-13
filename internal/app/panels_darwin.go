package app

import (
	"context"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func systemSnapshot() systemInfo {
	info := systemInfo{memory: "-"}
	total, totalErr := unix.SysctlUint64("hw.memsize")
	free, freeErr := unix.SysctlUint32("vm.page_free_count")
	fileBacked, fileErr := unix.SysctlUint32("vm.page_pageable_external_count")
	if totalErr != nil || freeErr != nil || fileErr != nil {
		return info
	}
	// Estimate usage excluding free pages and the file cache.
	available := (uint64(free) + uint64(fileBacked)) * uint64(os.Getpagesize())
	if total > 0 && available <= total {
		info.memory = formatBytes(total-available) + " / " + formatBytes(total)
	}
	return info
}

func portsSnapshot() portsInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Numeric, machine-readable fields only. Filter TCP in lsof and UDP below.
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-iUDP", "-FftPn")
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
	var family, proto string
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
			if err != nil || local.Port() == 0 || local.Addr().Is6() != (family == "IPv6") {
				info.partial = true
				continue
			}
			row := portRow{proto, local}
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

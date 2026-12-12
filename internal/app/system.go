package app

import (
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
)

type systemInfo struct {
	load, memory, uptime string
}

// Fail independently so a missing proc file never turns into a zero reading.
func readSystem(proc fs.FS) systemInfo {
	info := systemInfo{load: "-", memory: "-", uptime: "-"}
	if data, err := fs.ReadFile(proc, "loadavg"); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 3 {
			var loads []string
			for _, field := range fields[:3] {
				n, err := strconv.ParseFloat(field, 64)
				if err != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
					break
				}
				loads = append(loads, fmt.Sprintf("%.2f", n))
			}
			if len(loads) == 3 {
				info.load = strings.Join(loads, " ")
			}
		}
	}
	if data, err := fs.ReadFile(proc, "uptime"); err == nil {
		seconds, _, _ := strings.Cut(string(data), ".")
		if n, err := strconv.ParseUint(seconds, 10, 64); err == nil {
			info.uptime = fmt.Sprintf("%dd %02dh %02dm", n/86400, n/3600%24, n/60%60)
		}
	}
	if data, err := fs.ReadFile(proc, "meminfo"); err == nil {
		var total, available uint64
		var haveAvailable bool
		for line := range strings.SplitSeq(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) != 3 || fields[2] != "kB" {
				continue
			}
			kb, err := strconv.ParseUint(fields[1], 10, 54)
			if err != nil {
				continue
			}
			switch fields[0] {
			case "MemTotal:":
				total = kb * 1024
			case "MemAvailable:":
				available, haveAvailable = kb*1024, true
			}
		}
		if total > 0 && haveAvailable && total >= available {
			info.memory = formatBytes(total-available) + " / " + formatBytes(total)
		}
	}
	return info
}

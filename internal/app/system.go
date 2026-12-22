package app

import (
	"bufio"
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
)

type systemInfo struct {
	load, memory, uptime string
	cpu, ram             int // percentages, -1 when unavailable
	busy, total          uint64
}

const trendWidth = 8

func appendSample(history []int, pct int) []int {
	return append(history[max(0, len(history)-trendWidth+1):], pct)
}

func (s *systemInfo) setMemory(total, available uint64) {
	if total > 0 && available <= total {
		s.memory = formatBytes(total-available) + " / " + formatBytes(total)
		s.ram = int(100 * float64(total-available) / float64(total))
	}
}

// Linux includes guest time in user and nice. Exclude idle and I/O wait.
func cpuTicks(line string) (busy, total uint64) {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0
	}
	for i, s := range fields[1:min(len(fields), 9)] {
		n, err := strconv.ParseUint(s, 10, 60)
		if err != nil {
			return 0, 0
		}
		total += n
		if i != 3 && i != 4 {
			busy += n
		}
	}
	return busy, total
}

func (s systemInfo) cpuUsage(prev systemInfo) int {
	if prev.total == 0 || s.total <= prev.total || s.busy < prev.busy || s.busy-prev.busy > s.total-prev.total {
		return -1
	}
	return int(math.Round(100 * float64(s.busy-prev.busy) / float64(s.total-prev.total)))
}

// Fail independently so a missing proc file never turns into a zero reading.
func readSystem(proc fs.FS) systemInfo {
	info := systemInfo{load: "-", memory: "-", uptime: "-", cpu: -1, ram: -1}
	if stat, err := proc.Open("stat"); err == nil {
		scanner := bufio.NewScanner(stat)
		if scanner.Scan() {
			info.busy, info.total = cpuTicks(scanner.Text())
		}
		stat.Close()
	}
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
		if haveAvailable {
			info.setMemory(total, available)
		}
	}
	return info
}

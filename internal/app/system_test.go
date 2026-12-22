package app

import (
	"testing"
	"testing/fstest"
)

func TestSystemMetrics(t *testing.T) {
	proc := fstest.MapFS{
		"uptime":  {Data: []byte("93780.20 123.45\n")},
		"loadavg": {Data: []byte("0.04 0.25 0.87 1/320 1701\n")},
		"meminfo": {Data: []byte("MemTotal: 8388608 kB\nMemFree: 256 kB\nMemAvailable: 2097152 kB\n")},
	}
	if got := readSystem(proc); got.load != "0.04 0.25 0.87" || got.uptime != "1d 02h 03m" || got.memory != "6.0G / 8.0G" || got.ram != 75 {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
	delete(proc, "uptime")
	proc["loadavg"].Data = []byte("NaN 0.25 0.87")
	proc["meminfo"].Data = []byte("MemTotal: 100 kB\nMemAvailable: 101 kB\n")
	if got := readSystem(proc); got.load != "-" || got.memory != "-" || got.uptime != "-" {
		t.Fatalf("missing or invalid data shown as valid: %+v", got)
	}
}

func TestCPUTicks(t *testing.T) {
	stat := &fstest.MapFile{Data: []byte("cpu  15 1 4 60 10 4 2 4 9 1\ncpu0 1 2 3 4\n")}
	proc := fstest.MapFS{"stat": stat}
	first := readSystem(proc)
	if first.busy != 30 || first.total != 100 || first.cpuUsage(systemInfo{}) != -1 {
		t.Fatalf("bad baseline %+v", first)
	}
	stat.Data = []byte("cpu 35 1 4 120 30 4 2 4 10 1\n")
	second := readSystem(proc)
	if second.cpuUsage(first) != 20 || first.cpuUsage(second) != -1 || first.cpuUsage(first) != -1 {
		t.Fatal("invalid deltas or guest/idle accounting")
	}
	for _, bad := range []string{"cpu", "cpu0 0 1 2 3", "cpu 1 x 3 4", "cpu 1 2 3 -1"} {
		if _, n := cpuTicks(bad); n != 0 {
			t.Errorf("accepted malformed counters %q", bad)
		}
	}
}

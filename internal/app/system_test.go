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
	if got := readSystem(proc); got.load != "0.04 0.25 0.87" || got.uptime != "1d 02h 03m" || got.memory != "6.0G / 8.0G" {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
	delete(proc, "uptime")
	proc["loadavg"].Data = []byte("NaN 0.25 0.87")
	proc["meminfo"].Data = []byte("MemTotal: 100 kB\nMemAvailable: 101 kB\n")
	if got := readSystem(proc); got.load != "-" || got.memory != "-" || got.uptime != "-" {
		t.Fatalf("missing or invalid data shown as valid: %+v", got)
	}
}

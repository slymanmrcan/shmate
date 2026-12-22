//go:build !darwin

package app

import "os"

func systemSnapshot() systemInfo { return readSystem(os.DirFS("/proc")) }
func portsSnapshot() portsInfo {
	info := readPorts(os.DirFS("/proc/net"))
	info.readOwners("/proc")
	return info
}

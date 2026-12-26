//go:build !darwin

package app

import "os"

func systemSnapshot() systemInfo {
	info := readSystem(os.DirFS("/proc"))
	info.readLinuxDetails("/")
	return info
}

func portsSnapshot() portsInfo {
	info := readPorts(os.DirFS("/proc/net"))
	info.readOwners("/proc")
	return info
}

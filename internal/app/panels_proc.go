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

func diskMounts() []mountInfo {
	f, err := os.Open("/proc/mounts")
	if err != nil {
		return nil
	}
	defer f.Close()
	return readLinuxMounts(f, statMountWithin)
}

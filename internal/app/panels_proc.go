//go:build !darwin

package app

import "os"

func systemSnapshot() systemInfo { return readSystem(os.DirFS("/proc")) }
func portsSnapshot() portsInfo   { return readPorts(os.DirFS("/proc/net")) }

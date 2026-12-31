package app

import (
	"bufio"
	"cmp"
	"io"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const maxMountRows = 32

type mountInfo struct {
	mount, rawMount, fsType string
	total, available, used  uint64
}

func (m mountInfo) usedPercent() int {
	if m.total == 0 {
		return -1
	}
	return int(float64(m.used) * 100 / float64(m.total))
}

func isVirtualFS(fsType string) bool {
	switch fsType {
	case "proc", "sysfs", "tmpfs", "devtmpfs", "devpts", "devfs",
		"cgroup", "cgroup2", "pstore", "securityfs", "debugfs", "tracefs",
		"configfs", "fusectl", "mqueue", "hugetlbfs", "autofs", "squashfs",
		"nsfs", "ramfs", "rpc_pipefs", "efivarfs", "bpf", "binfmt_misc",
		"selinuxfs", "fuse.portal", "fuse.gvfsd-fuse", "fuse.lxcfs",
		"nullfs", "volfs", "fdesc":
		return true
	}
	return false
}

func unescapeProcMount(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				out.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

func statMount(path string) (total, used, available uint64, ok bool) {
	var stat syscall.Statfs_t
	if syscall.Statfs(path, &stat) != nil || stat.Blocks < stat.Bfree || stat.Blocks == 0 {
		return 0, 0, 0, false
	}
	block := uint64(stat.Bsize)
	return stat.Blocks * block, (stat.Blocks - stat.Bfree) * block, stat.Bavail * block, true
}

func readLinuxMounts(r io.Reader, statFn func(string) (total, used, available uint64, ok bool)) []mountInfo {
	limited := io.LimitReader(r, 256<<10)
	scanner := bufio.NewScanner(limited)
	seen := make(map[string]bool)
	var mounts []mountInfo
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}
		rawMount := unescapeProcMount(fields[1])
		fsType := fields[2]
		if rawMount == "" || seen[rawMount] {
			continue
		}
		if rawMount != "/" && (isVirtualFS(fsType) || fsType == "overlay") {
			continue
		}
		if rawMount == "/" && isVirtualFS(fsType) {
			continue
		}
		seen[rawMount] = true
		total, used, available, ok := statFn(rawMount)
		if !ok || total == 0 {
			continue
		}
		mounts = append(mounts, mountInfo{
			mount:     displayText(rawMount),
			rawMount:  rawMount,
			fsType:    displayText(fsType),
			total:     total,
			used:      used,
			available: available,
		})
		if len(mounts) >= maxMountRows {
			break
		}
	}
	sortMounts(mounts)
	return mounts
}

func sortMounts(mounts []mountInfo) {
	slices.SortFunc(mounts, func(a, b mountInfo) int {
		if a.mount == "/" && b.mount != "/" {
			return -1
		}
		if b.mount == "/" && a.mount != "/" {
			return 1
		}
		return cmp.Compare(a.mount, b.mount)
	})
}

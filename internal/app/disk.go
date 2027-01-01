package app

import (
	"bufio"
	"cmp"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const maxMountRows = 32

type mountInfo struct {
	mount, rawMount, fsType string
	total, available, used  uint64
	stalled                 bool // the filesystem did not answer in time
}

func (m mountInfo) usedPercent() int { return usedPercent(m.used, m.available) }

// Match df. Space reserved for root is neither used nor available, so a
// filesystem that ordinary users cannot write to any more shows 100%.
func usedPercent(used, available uint64) int {
	if used+available == 0 {
		return -1
	}
	return int(math.Ceil(float64(used) * 100 / float64(used+available)))
}

// A dead network mount can block a filesystem call forever. Stop waiting after
// the limit and do not start another call for the same key while one is stuck.
var stuckCalls sync.Map

func callWithin[T any](limit time.Duration, key string, call func() T) (result T, ok bool) {
	if _, stuck := stuckCalls.LoadOrStore(key, true); stuck {
		return result, false
	}
	done := make(chan T, 1)
	go func() {
		value := call()
		stuckCalls.Delete(key)
		done <- value
	}()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case result = <-done:
		return result, true
	case <-timer.C:
		return result, false
	}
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

// statMount reports no filesystem for pseudo mounts, which have no blocks.
func statMount(path string) (mountInfo, bool) {
	var stat syscall.Statfs_t
	if syscall.Statfs(path, &stat) != nil || stat.Blocks < stat.Bfree || stat.Blocks == 0 {
		return mountInfo{}, false
	}
	block := uint64(stat.Bsize)
	return mountInfo{
		total:     stat.Blocks * block,
		used:      (stat.Blocks - stat.Bfree) * block,
		available: stat.Bavail * block,
	}, true
}

func statMountWithin(path string) (mountInfo, bool) {
	type result struct {
		mount mountInfo
		ok    bool
	}
	got, answered := callWithin(time.Second, "mount:"+path, func() result {
		mount, ok := statMount(path)
		return result{mount, ok}
	})
	if !answered {
		return mountInfo{stalled: true}, true
	}
	return got.mount, got.ok
}

func readLinuxMounts(r io.Reader, statFn func(string) (mountInfo, bool)) []mountInfo {
	limited := io.LimitReader(r, 256<<10)
	scanner := bufio.NewScanner(limited)
	seen := make(map[string]bool)
	devices := make(map[string]int)
	var found []mountInfo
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
		mount := mountInfo{mount: displayText(rawMount), rawMount: rawMount, fsType: displayText(fsType)}
		// Bind mounts and subvolumes repeat the same device and the same
		// totals. Like df, keep the one closest to the root.
		if device := fields[0]; strings.HasPrefix(device, "/") {
			if i, repeated := devices[device]; repeated {
				if len(rawMount) < len(found[i].rawMount) {
					found[i] = mount
				}
				continue
			}
			devices[device] = len(found)
		}
		found = append(found, mount)
	}
	var mounts []mountInfo
	for _, mount := range found {
		stat, ok := statFn(mount.rawMount)
		if !ok {
			continue
		}
		mount.total, mount.used, mount.available, mount.stalled = stat.total, stat.used, stat.available, stat.stalled
		mounts = append(mounts, mount)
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

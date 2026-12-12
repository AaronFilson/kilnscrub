//go:build unix

package control

import (
	"os"
	"syscall"
)

// preserveLatchOwner copies uid/gid from the existing latch file (or its parent directory when
// creating a new latch file) onto tmpPath when running as root, preventing `sudo kilnscrub daemon --reset`
// from stranding a 0640 root:root file that an unprivileged `User=kilnscrub` service cannot read.
func preserveLatchOwner(tmpPath, targetPath, dirPath string) {
	if os.Geteuid() != 0 {
		return
	}
	info, err := os.Stat(targetPath)
	if err != nil {
		info, err = os.Stat(dirPath)
		if err != nil {
			return
		}
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return
	}
	_ = os.Chown(tmpPath, int(st.Uid), int(st.Gid))
}

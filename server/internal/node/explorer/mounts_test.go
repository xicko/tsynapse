package explorer

import (
	"testing"

	"github.com/shirou/gopsutil/v4/disk"
)

func TestOnlyTheDisksOfAPersonAreShown(t *testing.T) {
	t.Parallel()
	for _, one := range []struct {
		system, device, folder string
		want                   bool
	}{
		{"linux", "/dev/sda2", "/", false},
		{"linux", "/dev/sda1", "/boot/efi", false},
		{"linux", "/dev/loop3", "/snap/core/1", false},
		{"linux", "overlay", "/var/lib/docker/overlay2/a/merged", false},
		{"linux", "tmpfs", "/run/user/1000", false},
		{"linux", "/dev/sdb1", "/run/media/ada/STICK", true},
		{"linux", "/dev/sdb1", "/media/ada/STICK", true},
		{"linux", "nas:/share", "/mnt/nas", true},
		{"linux", `C:\`, "/mnt/c", true},
		{"linux", "none", "/mnt/wslg/doc", false},
		{"linux", "/dev/sdc1", "/data", true},
		{"linux", "cgroup2", "/sys/fs/cgroup", false},
		{"darwin", "/dev/disk3s1", "/System/Volumes/Data", false},
		{"darwin", "/dev/disk4s1", "/Volumes/STICK", true},
		{"windows", "D:", "D:", true},
	} {
		if got := isDiskOfPerson(disk.PartitionStat{Device: one.device, Mountpoint: one.folder}, one.system); got != one.want {
			t.Errorf("%s at %s on %s is shown: %v", one.device, one.folder, one.system, got)
		}
	}
}

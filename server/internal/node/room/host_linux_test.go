package room

import (
	"maps"
	"testing"
)

func TestTheDrivesOfWindowsAreFoundWhereTheyAreMounted(t *testing.T) {
	t.Parallel()
	mounts := `/dev/sdd / ext4 rw,relatime 0 0
drivers /usr/lib/wsl/drivers 9p ro,aname=drivers 0 0
C:\134 /mnt/c 9p rw,noatime,aname=drvfs;path=C:\ 0 0
E: /windows/e drvfs rw 0 0
tag /mnt/f virtiofs rw 0 0
share /srv/media 9p rw 0 0
/dev/sdb /mnt/g ext4 rw 0 0
`
	want := map[string]string{"C:": "/mnt/c", "E:": "/windows/e", "F:": "/mnt/f"}
	if drives := windowsDrives(mounts); !maps.Equal(drives, want) {
		t.Fatalf("the drives are %v, want %v", drives, want)
	}
}

func TestTheDriveWithTheDiskFileOfThisLinux(t *testing.T) {
	t.Parallel()
	registry := "\r\nHKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Lxss\r\n" +
		"    DefaultDistribution    REG_SZ    {one}\r\n    DefaultVersion    REG_DWORD    0x2\r\n\r\n" +
		"HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Lxss\\{two}\r\n" +
		"    DistributionName    REG_SZ    Debian of mine\r\n    BasePath    REG_SZ    \\\\?\\e:\\linux\\my disk\r\n\r\n" +
		"HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Lxss\\{one}\r\n" +
		"    DistributionName    REG_SZ    Ubuntu\r\n    BasePath    REG_SZ    D:\\wsl\\{one}\r\n"
	for name, test := range map[string]struct{ registry, ownName, want string }{
		"the name of this one":      {registry, "Debian of mine", "E:"},
		"no name, so the usual one": {registry, "", "D:"},
		"a name that is not there":  {registry, "Arch", "D:"},
		"no answer":                 {"", "Ubuntu", "C:"},
		"an error in other words":   {"ERROR: The system was unable to find the key.", "", "C:"},
	} {
		if drive := driveOfLinux(test.registry, test.ownName); drive != test.want {
			t.Errorf("%s: %s, want %s", name, drive, test.want)
		}
	}
}

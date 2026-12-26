//go:build unix

package install

import "os"

func openKeyboard() (person, bool) {
	keyboard, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	return keyboard, err == nil
}

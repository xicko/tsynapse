package vitals

import (
	"os"
	"path/filepath"
)

const networkClass = "/sys/class/net"

func realCards() (func(name string) bool, error) {
	return func(name string) bool {
		_, err := os.Stat(filepath.Join(networkClass, filepath.Base(name), "device"))
		return err == nil
	}, nil
}

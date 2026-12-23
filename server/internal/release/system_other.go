//go:build !darwin

package release

import "runtime"

func ThisSystem() (System, error) {
	return System{OS: runtime.GOOS, Arch: runtime.GOARCH}, nil
}

//go:build !windows

package notifications

func seal(line []byte) ([]byte, error) {
	return line, nil
}

func unseal(line []byte) ([]byte, error) {
	return line, nil
}

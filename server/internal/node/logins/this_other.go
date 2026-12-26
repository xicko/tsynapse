//go:build !linux

package logins

func thisComputer() source {
	return nil
}

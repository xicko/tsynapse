//go:build !linux && !darwin

package logins

func thisComputer() ([]sessions, reader) {
	return nil, nil
}

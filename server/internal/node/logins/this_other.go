//go:build !linux

package logins

func thisComputer() (sessions, reader) {
	return nil, nil
}

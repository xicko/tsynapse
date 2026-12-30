package logins

const openTerminals = "/var/run/utmpx"

func thisComputer() ([]sessions, reader) {
	return []sessions{&terminals{file: openTerminals}}, nil
}

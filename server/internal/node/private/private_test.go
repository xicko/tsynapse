package private

import "testing"

func TestKeysAndLoginsArePrivate(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		"/home/ada/.ssh/id_ed25519":             true,
		"/home/ada/project/.env":                true,
		"/home/ada/project/production.env":      true,
		"/home/ada/.mozilla/firefox/x/key4.db":  true,
		"/Users/ada/Library/Keychains/login.db": true,
		"/mnt/c/Users/Ada/AppData/Local/a.txt":  true,
		"/mnt/c/Users/Ada/APPDAT~1/Local/a.txt": true,
		"/home/ada/Backup/ID_RSA":               true,
		"/home/ada/Documents/server.PEM":        true,
		"/home/ada/Documents/passwords.kdbx":    true,
		"/home/ada/Pictures/2026/boat.jpg":      false,
		"/home/ada/project/library.go":          false,
		"/home/ada/project/environment.ts":      false,
		"/home/ada/notes~.txt":                  false,
	} {
		if got := IsPrivate(path); got != want {
			t.Errorf("%s is private: %v, want %v", path, got, want)
		}
	}
}

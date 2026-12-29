package private

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	folders = []string{"appdata", "library", "keychains"}
	files   = []string{
		"cookies", "cookies.sqlite", "cookies.sqlite-wal", "key4.db", "logins.json", "logins-backup.json",
		"login data", "login data for account", "web data", "credentials", "credentials.json",
		"id_rsa", "id_ecdsa", "id_ed25519", "id_dsa",
	}
	endings = []string{
		".asc", ".env", ".gpg", ".jks", ".kdb", ".kdbx", ".key", ".keystore", ".ovpn", ".p12", ".pem", ".pfx", ".ppk", ".rdp",
	}
	shortName = regexp.MustCompile(`~\d`)
)

func IsPrivate(path string) bool {
	parts := strings.Split(strings.ToLower(filepath.ToSlash(path)), "/")
	name := parts[len(parts)-1]
	return slices.ContainsFunc(parts, isPrivateFolder) || slices.Contains(files, name) || slices.Contains(endings, filepath.Ext(name))
}

func isPrivateFolder(name string) bool {
	isHidden := strings.HasPrefix(name, ".") && name != "." && name != ".."
	return isHidden || slices.Contains(folders, name) || shortName.MatchString(name)
}

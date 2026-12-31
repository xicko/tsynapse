package folders

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
)

const (
	oursBegin   = "// tsynapse writes the lines from here on again and again. Write yours below them."
	oursEnd     = "// These were the lines of tsynapse."
	escapeWord  = "#escape"
	oursBefore  = "(?d).DS_Store\n(?d)Thumbs.db\n(?d)desktop.ini\n.git\n"
	anyLetters  = "(?i)"
	mayBeErased = "(?d)"

	halfIgnoreFile = marker + "/" + ignoreFile + unfinished
)

var (
	leftoversOfSystems = []string{".DS_Store", "Thumbs.db", "desktop.ini"}
	staysOut           = []string{
		repository, "/" + ignoreFile, "/" + marker, "/.stversions",
		"/bin", "/shims", "/PowerShell", "/WindowsPowerShell", "Documents/PowerShell", "Documents/WindowsPowerShell",
		".ssh", ".gnupg", ".pki", ".aws", ".azure", ".kube", ".docker/config.json", ".password-store", ".netrc", ".git-credentials", "hub.env",
		".config", ".local", ".cache", ".var",
		".mozilla", ".thunderbird", "cookies.sqlite", "cookies.sqlite-wal", "key4.db", "logins.json", "logins-backup.json", "sessionstore-backups",
		"Login Data", "Login Data For Account", "Web Data", "Network/Cookies", "Default/Cookies", "Profile */Cookies",
	}
)

func ourLines() string {
	lines := []string{oursBegin}
	for _, name := range leftoversOfSystems {
		lines = append(lines, mayBeErased+anyLetters+name)
	}
	for _, name := range staysOut {
		lines = append(lines, anyLetters+name)
	}
	return strings.Join(append(lines, oursEnd), "\n") + "\n"
}

func withOurLines(content string) string {
	lines := strings.SplitAfter(withoutOurLines(content), "\n")
	escape := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(strings.TrimSpace(line), escapeWord) })
	if escape < 0 {
		return ourLines() + strings.Join(lines, "")
	}
	first := strings.TrimSpace(lines[escape]) + "\n"
	return first + ourLines() + strings.Join(slices.Delete(lines, escape, escape+1), "")
}

func withoutOurLines(content string) string {
	lines := strings.SplitAfter(content, "\n")
	placeOf := func(mark string) int {
		return slices.IndexFunc(lines, func(line string) bool { return strings.TrimSpace(line) == mark })
	}
	if begin, end := placeOf(oursBegin), placeOf(oursEnd); begin >= 0 && end > begin {
		lines = slices.Delete(lines, begin, end+1)
	}
	return strings.TrimPrefix(strings.Join(lines, ""), oursBefore)
}

func keepOut(root *os.Root) error {
	content, err := root.ReadFile(ignoreFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errNoLines
	}
	if wanted := withOurLines(string(content)); wanted != string(content) {
		return replace(root, wanted)
	}
	return nil
}

func takeOurLinesOut(root *os.Root) error {
	content, err := root.ReadFile(ignoreFile)
	if err != nil {
		return err
	}
	switch rest := withoutOurLines(string(content)); rest {
	case string(content):
		return nil
	case "":
		return root.Remove(ignoreFile)
	default:
		return replace(root, rest)
	}
}

func replace(root *os.Root, content string) error {
	if err := writeWhole(root, halfIgnoreFile, []byte(content)); err != nil {
		return err
	}
	if known, err := root.Stat(ignoreFile); err == nil {
		if err := root.Chmod(halfIgnoreFile, known.Mode().Perm()); err != nil {
			return err
		}
	}
	return root.Rename(halfIgnoreFile, ignoreFile)
}

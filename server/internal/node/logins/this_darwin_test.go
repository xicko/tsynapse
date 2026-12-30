package logins

import (
	"os"
	"testing"
)

func TestTheTerminalsOfThisMacCanBeRead(t *testing.T) {
	t.Parallel()
	file, err := os.Open(openTerminals)
	if err != nil {
		t.Skipf("this Mac has no list of open terminals: %v", err)
	}
	defer func() { _ = file.Close() }()
	if _, err := remoteTerminals(file); err != nil {
		t.Error(err)
	}
}

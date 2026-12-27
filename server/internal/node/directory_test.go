package node_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/logfile"
	"github.com/xicko/tsynapse/server/internal/node"
)

func TestAFolderThatIsMissingHasNoNameInTheLog(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "letters")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"letters", file, file + "-away"} {
		_, err := node.RealDirectory(path)
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("the reason for %s is %v", path, err)
			continue
		}
		if said := logfile.Say(fmt.Errorf("offer files: %w", err)); strings.Contains(said, "letters") || !strings.Contains(said, "offer files: ") {
			t.Errorf("the log says %q", said)
		}
	}
}

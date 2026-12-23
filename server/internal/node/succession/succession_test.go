package succession

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWhatIsKnownCountsForOneHub(t *testing.T) {
	t.Parallel()
	folder := filepath.Join(t.TempDir(), "tsynapse")
	if known := Read(folder, "nOLD1CNTRL"); known.MovedTo != "" || !known.IsAt("nOLD1CNTRL") || known.IsAt("") {
		t.Fatalf("known without a file: %+v", known)
	}
	for _, movedTo := range []string{"", "nNEW2CNTRL"} {
		if err := Write(folder, Hub{Device: "nOLD1CNTRL", PublicKey: []byte("a key"), MovedTo: movedTo}); err != nil {
			t.Fatal(err)
		}
	}
	known := Read(folder, "nOLD1CNTRL")
	if string(known.PublicKey) != "a key" || !known.IsAt("nNEW2CNTRL") || !known.IsAt("nOLD1CNTRL") || known.IsAt("nOTHER3CNTRL") {
		t.Fatalf("known: %+v", known)
	}
	if other := Read(folder, "nOTHER3CNTRL"); len(other.PublicKey) > 0 || other.IsAt("nNEW2CNTRL") {
		t.Fatalf("another hub got %+v", other)
	}
	path := filepath.Join(folder, fileName)
	if information, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && information.Mode().Perm() != fileMode {
		t.Fatalf("the file is %v, %v", information, err)
	}
	if err := os.WriteFile(path, []byte("{"), fileMode); err != nil {
		t.Fatal(err)
	}
	if broken := Read(folder, "nOLD1CNTRL"); broken.MovedTo != "" || len(broken.PublicKey) > 0 {
		t.Fatalf("a broken file says %+v", broken)
	}
}

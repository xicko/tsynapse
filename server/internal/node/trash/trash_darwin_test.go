package trash

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestTheTrashOfAMacGivesAFileBack(t *testing.T) {
	if os.Getenv("TSYN_TRY_TRASH") == "" {
		t.Skip("set TSYN_TRY_TRASH to put a file into the real trash of this account and bring it back")
	}
	folder := t.TempDir()
	path := filepath.Join(folder, `a "quoted" é.txt`)
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	paths := []string{path, filepath.Join(folder, "nothing")}
	for number := range 250 {
		another := filepath.Join(folder, "another "+strconv.Itoa(number))
		if err := os.WriteFile(another, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, another)
	}
	Put(t.Context(), paths, func(string) error { return nil }, func(asked string, thrown Thrown, err error) {
		if asked == paths[1] {
			if err == nil {
				t.Errorf("nothing was thrown away as %+v", thrown)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := Back(thrown); err != nil {
			t.Errorf("%s does not come back: %v", thrown.Kept, err)
		}
	})
	if content, err := os.ReadFile(path); string(content) != "content" {
		t.Errorf("the file is %q, %v", content, err)
	}
}

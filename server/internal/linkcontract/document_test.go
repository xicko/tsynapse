package linkcontract_test

import (
	"bytes"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/xicko/tsynapse/server/internal/linkcontract"
)

func TestTheWrittenLinkIsCurrent(t *testing.T) {
	t.Parallel()
	document, err := linkcontract.Document(os.DirFS("../nodelink"), os.DirFS("../backuplink"))
	if err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile("link.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(document, written) {
		t.Error("link.json is not current, run make generate")
	}
}

func TestAMethodAndATypeCannotBeForgotten(t *testing.T) {
	t.Parallel()
	source := `package nodelink

const MethodNew = "agent.new"

type Forgotten struct {
	Name string ` + "`json:\"name\"`" + `
}
`
	added := fstest.MapFS{"new.go": {Data: []byte(source), Mode: fs.ModePerm}}
	_, err := linkcontract.Document(added)
	for _, name := range []string{"agent.new", "Forgotten"} {
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("Document() = %v, want a word about %s", err, name)
		}
	}
}

package tsync

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var allowedCalls = map[string][]string{
	"os":      {"OpenRoot", "SameFile"},
	"mongo":   {"Connect"},
	"options": {"Client", "Find", "Logger"},
}

var allowedMethods = []string{
	"Find", "Next", "Err", "Close", "Database", "Collection", "Disconnect",
}

var writingMethods = []string{
	"InsertOne", "InsertMany", "UpdateOne", "UpdateMany", "UpdateByID", "ReplaceOne", "DeleteOne", "DeleteMany",
	"FindOneAndDelete", "FindOneAndReplace", "FindOneAndUpdate", "BulkWrite", "Aggregate", "Drop", "Indexes",
	"SearchIndexes", "RunCommand", "RunCommandCursor", "CreateCollection", "CreateView", "StartSession", "UseSession",
	"OpenFile", "Create", "Mkdir", "MkdirAll", "Remove", "RemoveAll", "Rename", "WriteFile", "Chmod", "Chown", "Chtimes",
	"Link", "Symlink", "Truncate", "Write", "WriteString", "WriteAt", "Post", "PostForm",
}

func TestTheOldSideHasNoCallThatWrites(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		files := token.NewFileSet()
		source, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(source, func(node ast.Node) bool {
			call, isCall := node.(*ast.CallExpr)
			if !isCall {
				return true
			}
			selector, isSelector := call.Fun.(*ast.SelectorExpr)
			if !isSelector {
				return true
			}
			name := selector.Sel.Name
			used[name] = true
			if slices.Contains(writingMethods, name) {
				t.Errorf("%s calls %s", files.Position(call.Pos()), name)
			}
			if owner, isName := selector.X.(*ast.Ident); isName {
				if allowed, listed := allowedCalls[owner.Name]; listed && !slices.Contains(allowed, name) {
					t.Errorf("%s calls %s.%s, which is not on the list", files.Position(call.Pos()), owner.Name, name)
				}
			}
			return true
		})
	}
	for _, name := range allowedMethods {
		if !used[name] {
			t.Errorf("the check saw no call of %s, so it does not see the calls", name)
		}
	}
}

func TestOnlyTheOldSideKnowsTheDriver(t *testing.T) {
	server, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	here, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	err = filepath.WalkDir(server, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range source.Imports {
			if !strings.Contains(imported.Path.Value, "go.mongodb.org") {
				continue
			}
			seen++
			if !strings.HasPrefix(path, here) && !strings.HasSuffix(path, "_test.go") {
				t.Errorf("%s imports the MongoDB driver", path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("the check saw no import of the driver at all")
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

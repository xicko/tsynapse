package clock_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEveryComparisonWithNowSaysWhetherASleepCounts(t *testing.T) {
	t.Parallel()
	sources := token.NewFileSet()
	for _, folder := range []string{"../../cmd", "../../internal"} {
		if err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			source, err := parser.ParseFile(sources, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			ast.Inspect(source, func(node ast.Node) bool {
				if comparison, found := node.(*ast.SelectorExpr); found && comparesNow(comparison) {
					t.Errorf("%s: time.Now().%s hides which clock counts. Take clock.Until when a sleep of the computer counts, and clock.AwakeUntil when it does not",
						sources.Position(node.Pos()), comparison.Sel.Name)
				}
				return true
			})
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func comparesNow(comparison *ast.SelectorExpr) bool {
	if !slices.Contains([]string{"After", "Before", "Compare", "Sub"}, comparison.Sel.Name) {
		return false
	}
	call, isCall := comparison.X.(*ast.CallExpr)
	if !isCall {
		return false
	}
	asked, isMethod := call.Fun.(*ast.SelectorExpr)
	if !isMethod || asked.Sel.Name != "Now" {
		return false
	}
	of, isName := asked.X.(*ast.Ident)
	return isName && of.Name == "time"
}

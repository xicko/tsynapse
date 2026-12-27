package push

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

var (
	waysToAComputer = []string{"OnlyPushed", "OnComputers", "OnlyDeviceID"}
	readFromAList   = map[string]string{
		"../agents/notify.go":           "requests of agents",
		"../notifications/announcer.go": "notifications of other devices",
	}
)

func TestEveryMessageSaysHowComputersShowIt(t *testing.T) {
	t.Parallel()
	files := token.NewFileSet()
	checked := 0
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		named, unnamed := messagesIn(file)
		checked += named + len(unnamed)
		if readFromAList[filepath.ToSlash(path)] != "" && len(unnamed) == 1 {
			return nil
		}
		for _, at := range unnamed {
			t.Errorf("%s: no computer shows this message. Say OnlyPushed, or OnComputers when tsyn news finds it in a list", files.Position(at))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 25 {
		t.Fatalf("found only %d messages", checked)
	}
}

func messagesIn(file *ast.File) (named int, unnamed []token.Pos) {
	saidLater := false
	var open []token.Pos
	ast.Inspect(file, func(node ast.Node) bool {
		switch found := node.(type) {
		case *ast.AssignStmt:
			saidLater = saidLater || slices.ContainsFunc(found.Lhs, namesAWay)
		case *ast.CompositeLit:
			if isNamed(found.Type, "message") {
				return false
			}
			made, isSelected := found.Type.(*ast.SelectorExpr)
			if !isSelected || made.Sel.Name != "Message" || !isNamed(made.X, "core") || len(found.Elts) == 0 {
				return true
			}
			if slices.ContainsFunc(found.Elts, saysAWay) {
				named++
			} else {
				open = append(open, found.Pos())
			}
		default:
		}
		return true
	})
	if saidLater {
		return named + len(open), nil
	}
	return named, open
}

func isNamed(expression ast.Expr, name string) bool {
	found, isName := expression.(*ast.Ident)
	return isName && found.Name == name
}

func namesAWay(target ast.Expr) bool {
	field, isField := target.(*ast.SelectorExpr)
	return isField && slices.Contains(waysToAComputer, field.Sel.Name)
}

func saysAWay(element ast.Expr) bool {
	pair, isPair := element.(*ast.KeyValueExpr)
	if !isPair {
		return false
	}
	return slices.ContainsFunc(waysToAComputer, func(way string) bool { return isNamed(pair.Key, way) })
}

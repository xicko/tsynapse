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
		for _, at := range strangeCategories(file) {
			t.Errorf("%s: give the message a category of core/categories.go, there the linter asks which page it opens", files.Position(at))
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
	sent := map[token.Pos]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch found := node.(type) {
		case *ast.AssignStmt:
			saidLater = saidLater || slices.ContainsFunc(found.Lhs, namesAWay)
		case *ast.CallExpr:
			if way, isMethod := found.Fun.(*ast.SelectorExpr); isMethod && way.Sel.Name == "Send" {
				for _, argument := range found.Args {
					sent[argument.Pos()] = true
				}
			}
		case *ast.CompositeLit:
			if isNamed(found.Type, "message") {
				return false
			}
			if !isMessage(found.Type) || len(found.Elts) == 0 {
				return true
			}
			switch {
			case slices.ContainsFunc(found.Elts, saysAWay):
				named++
			case sent[found.Pos()]:
				unnamed = append(unnamed, found.Pos())
			default:
				open = append(open, found.Pos())
			}
		default:
		}
		return true
	})
	if saidLater {
		return named + len(open), unnamed
	}
	return named, append(unnamed, open...)
}

func strangeCategories(file *ast.File) []token.Pos {
	var found []token.Pos
	ast.Inspect(file, func(node ast.Node) bool {
		made, isLiteral := node.(*ast.CompositeLit)
		if !isLiteral || !isMessage(made.Type) {
			return true
		}
		for _, element := range made.Elts {
			pair, isPair := element.(*ast.KeyValueExpr)
			if !isPair || !isNamed(pair.Key, "Category") {
				continue
			}
			if chosen, isSelected := pair.Value.(*ast.SelectorExpr); !isSelected || !strings.HasPrefix(chosen.Sel.Name, "Category") {
				found = append(found, pair.Value.Pos())
			}
		}
		return true
	})
	return found
}

func isMessage(expression ast.Expr) bool {
	made, isSelected := expression.(*ast.SelectorExpr)
	return isSelected && made.Sel.Name == "Message" && isNamed(made.X, "core")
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

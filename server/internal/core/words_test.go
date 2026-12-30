package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	oldNames = regexp.MustCompile(`(?i)\bnodes?\b|\btsyn\b`)
	stillSo  = regexp.MustCompile(`\btsyn (heavy|send)\b|\bnode-versions\b|macOS .*\btsyn\b|\bNode\.js\b`)

	readElsewhere = []string{"commandline", "install", "linkcontract", "node/bell"}
	writtenToALog = []string{"Debug", "Error", "Info", "Warn", "report"}
	onlyInTheAPI  = []string{"Description", "Summary", "summary"}
)

func TestTheHubUsesTheNamesOfTheApp(t *testing.T) {
	t.Parallel()
	files := token.NewFileSet()
	checked := 0
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		folder := strings.TrimPrefix(filepath.ToSlash(path), "../")
		if entry.IsDir() {
			if entry.Name() == "store" || slices.Contains(readElsewhere, folder) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			text, isText := node.(*ast.BasicLit)
			if !isText {
				return isShown(node)
			}
			words, err := strconv.Unquote(text.Value)
			if err != nil || !strings.Contains(strings.TrimSpace(words), " ") {
				return true
			}
			checked++
			if oldNames.MatchString(words) && !stillSo.MatchString(words) {
				t.Errorf("%s: %q. The app says “computer” and “tsynapse”, and for a computer that lacks something core.TooOld", files.Position(text.Pos()), words)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 1_000 {
		t.Fatalf("found only %d texts", checked)
	}
}

func isShown(node ast.Node) bool {
	switch found := node.(type) {
	case *ast.CallExpr:
		return !isCallOf(found.Fun, "fmt", "Errorf") && !isCallOf(found.Fun, "core", "Operation") && !isLogged(found.Fun)
	case *ast.KeyValueExpr:
		name, isName := found.Key.(*ast.Ident)
		return !isName || !slices.Contains(onlyInTheAPI, name.Name)
	case *ast.Field:
		return found.Tag == nil
	default:
		return true
	}
}

func isCallOf(called ast.Expr, home, name string) bool {
	way, isSelected := called.(*ast.SelectorExpr)
	if !isSelected || way.Sel.Name != name {
		return false
	}
	from, isName := way.X.(*ast.Ident)
	return isName && from.Name == home
}

func isLogged(called ast.Expr) bool {
	way, isSelected := called.(*ast.SelectorExpr)
	return isSelected && slices.Contains(writtenToALog, way.Sel.Name)
}

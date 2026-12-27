package care

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const exampleName = "studio-mac"

var verb = regexp.MustCompile(`%[.0-9]*([a-z])`)

type written struct {
	named map[string]wording.Text
	files []*ast.File
}

func TestEveryProblemFitsALockScreen(t *testing.T) {
	t.Parallel()
	files := token.NewFileSet()
	folders := map[string]*written{}
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		folder := filepath.Dir(path)
		if folders[folder] == nil {
			folders[folder] = &written{named: map[string]wording.Text{}}
		}
		folders[folder].read(file)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, folder := range folders {
		for _, file := range folder.files {
			for _, said := range folder.saidIn(file) {
				checked++
				for _, spoken := range wording.Languages {
					coretest.WantOnALockScreen(t, files.Position(said.at).String(), said.title.In(spoken), said.body.In(spoken))
				}
			}
		}
	}
	if checked < 30 {
		t.Fatalf("found only %d texts of problems", checked)
	}
}

type said struct {
	at          token.Pos
	title, body wording.Text
}

func (w *written) read(file *ast.File) {
	makesProblems := false
	ast.Inspect(file, func(node ast.Node) bool {
		switch known := node.(type) {
		case *ast.ValueSpec:
			for index, value := range known.Values {
				if text, isSaid := saidBy(value); isSaid {
					w.named[known.Names[index].Name] = text
				}
			}
		case *ast.CompositeLit:
			selector, isSelector := known.Type.(*ast.SelectorExpr)
			makesProblems = makesProblems || isSelector && selector.Sel.Name == "Finding"
		}
		return true
	})
	if makesProblems {
		w.files = append(w.files, file)
	}
}

func (w *written) saidIn(file *ast.File) []said {
	var found []said
	var action wording.Text
	note := func(at token.Pos, field string, value ast.Expr) {
		switch field {
		case "Title":
			found = append(found, said{at: at, title: w.words(value, action)})
		case "Action":
			action = w.words(value, action)
			found = append(found, said{at: at, body: action})
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch known := node.(type) {
		case *ast.KeyValueExpr:
			if field, isName := known.Key.(*ast.Ident); isName {
				note(known.Pos(), field.Name, known.Value)
			}
		case *ast.AssignStmt:
			if field, isField := known.Lhs[0].(*ast.SelectorExpr); isField && len(known.Lhs) == len(known.Rhs) {
				note(known.Pos(), field.Sel.Name, known.Rhs[0])
			}
		}
		return true
	})
	return found
}

func (w *written) words(value ast.Expr, action wording.Text) wording.Text {
	if text, isSaid := saidBy(value); isSaid {
		return text
	}
	switch known := value.(type) {
	case *ast.Ident:
		if text, isNamed := w.named[known.Name]; isNamed {
			return text
		}
	case *ast.SelectorExpr:
		if known.Sel.Name == "Action" {
			return action
		}
	case *ast.CallExpr:
		if joins, isName := known.Fun.(*ast.Ident); isName && joins.Name == "sentences" {
			var texts []wording.Text
			for _, part := range known.Args {
				texts = append(texts, w.words(part, action))
			}
			return wording.Join(texts, " ")
		}
	}
	return wording.AsIs(exampleName)
}

func saidBy(value ast.Expr) (wording.Text, bool) {
	call, isCall := value.(*ast.CallExpr)
	if !isCall || len(call.Args) == 0 {
		return wording.Text{}, false
	}
	said, isSelected := call.Fun.(*ast.SelectorExpr)
	literal, isLiteral := call.Args[0].(*ast.BasicLit)
	if !isSelected || said.Sel.Name != "Say" || !isLiteral {
		return wording.Text{}, false
	}
	english, err := strconv.Unquote(literal.Value)
	if err != nil {
		return wording.Text{}, false
	}
	var values []any
	for _, found := range verb.FindAllStringSubmatch(english, -1) {
		values = append(values, map[string]any{"d": 10, "f": 100.0, "s": exampleName}[found[1]])
	}
	return wording.Say(english, values...), true
}

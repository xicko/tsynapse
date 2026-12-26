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
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

const exampleName = "studio-mac"

var verb = regexp.MustCompile(`%[.0-9]*[a-z]`)

type wording struct {
	constants map[string]string
	files     []*ast.File
}

func TestEveryProblemFitsALockScreen(t *testing.T) {
	t.Parallel()
	files := token.NewFileSet()
	folders := map[string]*wording{}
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
			folders[folder] = &wording{constants: map[string]string{}}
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
				coretest.WantOnALockScreen(t, files.Position(said.at).String(), said.title, said.body)
			}
		}
	}
	if checked < 30 {
		t.Fatalf("found only %d texts of problems", checked)
	}
}

type said struct {
	at          token.Pos
	title, body string
}

func (w *wording) read(file *ast.File) {
	makesProblems := false
	ast.Inspect(file, func(node ast.Node) bool {
		switch known := node.(type) {
		case *ast.ValueSpec:
			for index, value := range known.Values {
				if text, isText := textIn(value); isText {
					w.constants[known.Names[index].Name] = text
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

func (w *wording) saidIn(file *ast.File) []said {
	var found []said
	action := ""
	note := func(at token.Pos, field string, value ast.Expr, isMore bool) {
		switch field {
		case "Title":
			found = append(found, said{at: at, title: w.words(value)})
		case "Action":
			if !isMore {
				action = ""
			}
			action += w.words(value)
			found = append(found, said{at: at, body: action})
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch known := node.(type) {
		case *ast.KeyValueExpr:
			if field, isName := known.Key.(*ast.Ident); isName {
				note(known.Pos(), field.Name, known.Value, false)
			}
		case *ast.AssignStmt:
			if field, isField := known.Lhs[0].(*ast.SelectorExpr); isField && len(known.Lhs) == len(known.Rhs) {
				note(known.Pos(), field.Sel.Name, known.Rhs[0], known.Tok == token.ADD_ASSIGN)
			}
		}
		return true
	})
	return found
}

func (w *wording) words(value ast.Expr) string {
	if text, isText := textIn(value); isText {
		return text
	}
	switch known := value.(type) {
	case *ast.BinaryExpr:
		return w.words(known.X) + w.words(known.Y)
	case *ast.Ident:
		if text, isConstant := w.constants[known.Name]; isConstant {
			return text
		}
	case *ast.CallExpr:
		if len(known.Args) > 0 {
			if format, isText := textIn(known.Args[0]); isText {
				return verb.ReplaceAllString(format, exampleName)
			}
		}
	}
	return exampleName
}

func textIn(value ast.Expr) (string, bool) {
	literal, isLiteral := value.(*ast.BasicLit)
	if !isLiteral || literal.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(literal.Value)
	return text, err == nil && utf8.ValidString(text)
}

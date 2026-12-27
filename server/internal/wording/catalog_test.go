package wording

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

var place = regexp.MustCompile(`%(?:\[(\d+)\])?[.0-9]*([a-z])`)

func TestEveryTextIsInTheCatalogAndNothingElse(t *testing.T) {
	t.Parallel()
	said := textsOfTheHub(t)
	if len(said) < 50 {
		t.Fatalf("found only %d texts", len(said))
	}
	for text, at := range said {
		if _, isTranslated := catalogs[Mongolian][text]; !isTranslated && hasWords(text) {
			t.Errorf("%s: add this text to server/internal/wording/mongolian.json: %q", at, text)
		}
	}
	for text := range read(mongolian) {
		if _, isSaid := said[text]; !isSaid {
			t.Errorf("nothing says this text any more, take it out of server/internal/wording/mongolian.json: %q", text)
		}
	}
}

func TestATranslationTakesTheSameValues(t *testing.T) {
	t.Parallel()
	for text, translated := range catalogs[Mongolian] {
		if strings.TrimSpace(translated) == "" {
			t.Errorf("%q has no translation", text)
		}
		if want, got := valuesOf(text), valuesOf(translated); !maps.Equal(want, got) {
			t.Errorf("%q takes %v, its translation %q takes %v", text, want, translated, got)
		}
	}
}

func textsOfTheHub(t *testing.T) map[string]string {
	t.Helper()
	said := map[string]string{}
	inspectTheCode(t, func(node ast.Node, folder, at string) {
		call, isCall := node.(*ast.CallExpr)
		if !isCall || !isSay(call.Fun, folder) {
			return
		}
		if text, isWritten := written(call.Args[0]); isWritten {
			said[text] = at
		} else {
			t.Errorf("%s: write the text itself here, so that it is found for the catalog", at)
		}
	})
	return said
}

func inspectTheCode(t *testing.T, look func(node ast.Node, folder, at string)) {
	t.Helper()
	files := token.NewFileSet()
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if node != nil {
				look(node, file.Name.Name, files.Position(node.Pos()).String())
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func written(value ast.Expr) (string, bool) {
	literal, isLiteral := value.(*ast.BasicLit)
	if !isLiteral || literal.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(literal.Value)
	return text, err == nil
}

func isSay(called ast.Expr, folder string) bool {
	if name, isName := called.(*ast.Ident); isName {
		return folder == "wording" && name.Name == "Say"
	}
	selected, isSelected := called.(*ast.SelectorExpr)
	if !isSelected || selected.Sel.Name != "Say" {
		return false
	}
	from, isName := selected.X.(*ast.Ident)
	return isName && from.Name == "wording"
}

func hasWords(text string) bool {
	return strings.ContainsFunc(place.ReplaceAllString(text, ""), unicode.IsLetter)
}

func valuesOf(text string) map[int]string {
	values := map[int]string{}
	for index, found := range place.FindAllStringSubmatch(text, -1) {
		number := index + 1
		if found[1] != "" {
			number, _ = strconv.Atoi(found[1])
		}
		values[number] = found[2]
	}
	return values
}

func TestNearestLanguage(t *testing.T) {
	t.Parallel()
	for wanted, want := range map[string]Language{
		"": English, "en-GB": English, "ru": English, "not a tag": English,
		"mn": Mongolian, "mn-MN": Mongolian, "mn-Cyrl-MN": Mongolian, "fr;q=0.9, mn;q=0.8": Mongolian,
	} {
		if got := Nearest(wanted); got != want {
			t.Errorf("%q is answered in %v, want %v", wanted, tags[got], tags[want])
		}
	}
	if len(Languages) != len(tags) || !slices.Contains(Languages, Mongolian) {
		t.Errorf("Languages has %d of %d languages", len(Languages), len(tags))
	}
}

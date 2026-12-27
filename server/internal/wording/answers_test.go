package wording

import (
	"fmt"
	"go/ast"
	"regexp"
	"strings"
	"testing"
)

const mostWithoutPartner = 25

var refusals = map[string]int{
	"huma.NewError": 1, "core.Problem": 2, "core.TooOld": 1, "nodelink.Errorf": 1,
	"refusal": 0, "gone": 0, "refused": 1, "invalid": 1,
}

var humaRefusal = regexp.MustCompile(`^huma\.Error\d{3}`)

func TestAnswersAreTranslated(t *testing.T) {
	t.Parallel()
	inCode, alone := map[string]bool{}, map[string]string{}
	inspectTheCode(t, func(node ast.Node, _, at string) {
		if value, isValue := node.(ast.Expr); isValue {
			if text, isWritten := written(value); isWritten {
				inCode[text] = true
			}
		}
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return
		}
		if text, isAnswer := answerOf(call); isAnswer && strings.Contains(text, " ") && catalogs[Mongolian][text] == "" {
			alone[text] = at + ": add this answer to"
		}
	})
	texts := read(mongolian)
	for text := range answers {
		if !inCode[text] {
			alone[text] = "nothing answers this any more, take it out of"
		}
		if texts[text] != "" {
			t.Errorf("this is in mongolian.json already, take it out of mongolian-answers.json: %q", text)
		}
	}
	if len(alone) <= mostWithoutPartner {
		return
	}
	for text, wrong := range alone {
		t.Errorf("%s server/internal/wording/mongolian-answers.json: %q", wrong, text)
	}
}

func answerOf(call *ast.CallExpr) (string, bool) {
	name := calledName(call.Fun)
	index, isRefusal := refusals[name]
	if !isRefusal && !humaRefusal.MatchString(name) || len(call.Args) <= index {
		return "", false
	}
	filled, isCall := call.Args[index].(*ast.CallExpr)
	if isCall && calledName(filled.Fun) == "fmt.Sprintf" {
		return written(filled.Args[0])
	}
	return written(call.Args[index])
}

func calledName(called ast.Expr) string {
	switch called := called.(type) {
	case *ast.Ident:
		return called.Name
	case *ast.SelectorExpr:
		if from, isName := called.X.(*ast.Ident); isName {
			return from.Name + "." + called.Sel.Name
		}
	}
	return ""
}

func TestAnAnswerIsKnownWithItsValues(t *testing.T) {
	t.Parallel()
	for english, translated := range answers {
		var values []any
		for index, found := range places.FindAllStringSubmatch(english, -1) {
			switch found[2] {
			case "d":
				values = append(values, 40+index)
			case "f":
				values = append(values, 1.5)
			default:
				values = append(values, fmt.Sprintf("Kettle%d", index))
			}
		}
		text, want := fmt.Sprintf(english, values...), fmt.Sprintf(translated, values...)
		if got := Known(text).In(Mongolian); got != want {
			t.Errorf("%q is answered with %q, want %q", text, got, want)
		}
	}
}

func TestKnown(t *testing.T) {
	t.Parallel()
	for english, want := range map[string]string{
		"tsynapse on this computer is too old to show pages. Update it under Devices.": "энэ компьютер дээрх tsynapse хэт хуучин тул хуудас харуулах боломжгүй. “Төхөөрөмж” дээр шинэчилнэ үү.",
		"On Attic: there is a file with this name, not a folder":                       "Attic: ийм нэртэй фолдер биш, файл байна",
		"no agent can start now: something that nobody translated":                     "одоогоор агент эхлэх боломжгүй: something that nobody translated",
		"something that nobody translated":                                             "something that nobody translated",
		"":                                                                             "",
	} {
		if got := Known(english); got.In(Mongolian) != want || got.String() != english {
			t.Errorf("%q is %q in English and %q in Mongolian, want %q", english, got, got.In(Mongolian), want)
		}
	}
}

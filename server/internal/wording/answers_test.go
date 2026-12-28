package wording

import (
	"fmt"
	"go/ast"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var refusals = map[string]int{
	"huma.NewError": 1, "core.Problem": 2, "core.TooOld": 1, "nodelink.Errorf": 1,
	"refusal": 0, "gone": 0, "refused": 1, "invalid": 1,
}

var (
	reasons       = []string{"problem", "reason", "refusal", "failure", "obstacle", "message", "deliveryProblem"}
	translations  = []string{"yes", "no", "some"}
	notForTheApps = []string{"nodelink", "backuplink", "push", "install"}
)

var humaRefusal = regexp.MustCompile(`^huma\.Error\d{3}`)

func TestAnswersAreTranslated(t *testing.T) {
	t.Parallel()
	inCode := map[string]bool{}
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
			t.Errorf("%s: add this answer to server/internal/wording/mongolian-answers.json: %q", at, text)
		}
	})
	texts := read(mongolian)
	for text := range answers {
		if !inCode[text] {
			t.Errorf("nothing answers this any more. Take it out of server/internal/wording/mongolian-answers.json, or change it there too: %q", text)
		}
		if texts[text] != "" {
			t.Errorf("this is in mongolian.json already, take it out of mongolian-answers.json: %q", text)
		}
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
		text, want := fmt.Sprintf(withoutWrapping(english), values...), fmt.Sprintf(withoutWrapping(translated), values...)
		if got := Known(text).In(Mongolian); got != want {
			t.Errorf("%q is answered with %q, want %q", text, got, want)
		}
	}
}

func withoutWrapping(pattern string) string {
	return strings.ReplaceAll(pattern, "%w", "%s")
}

func TestKnown(t *testing.T) {
	t.Parallel()
	for english, want := range map[string]string{
		"tsynapse on this computer is too old to show pages. Update it under Devices.": "энэ компьютер дээрх tsynapse хэт хуучин тул хуудас харуулах боломжгүй. “Төхөөрөмж” дээр шинэчилнэ үү.",
		"On Attic: there is a file with this name, not a folder":                       "Attic: ийм нэртэй фолдер биш, файл байна",
		"no agent can start now: something that nobody translated":                     "одоогоор агент эхлэх боломжгүй: something that nobody translated",
		"something that nobody translated":                                             "something that nobody translated",
		"Attic is not connected":                                                       "Attic холбогдоогүй байна",
		"denied from Home":                                                             "Home дээрээс татгалзсан",
		"changed to opus, high effort, asks first":                                     "opus, чармайлт: high, эхлээд асууна болгож өөрчилсөн",
		"tea and cake, then a walk":                                                    "tea and cake, then a walk",
		"":                                                                             "",
	} {
		if got := Known(english); got.In(Mongolian) != want || got.String() != english {
			t.Errorf("%q is %q in English and %q in Mongolian, want %q", english, got, got.In(Mongolian), want)
		}
	}
}

func TestAValueThatSomebodyWroteStays(t *testing.T) {
	t.Parallel()
	const own = "nobody answered in time"
	for english, want := range map[string]string{
		"Started " + own:             own + " эхэллээ",
		"denied from " + own:         own + " дээрээс татгалзсан",
		own + " is not connected":    own + " холбогдоогүй байна",
		"New device: " + own:         "Шинэ төхөөрөмж: " + own,
		"an agent at work in " + own: own + " дотор ажиллаж байгаа агент",
	} {
		if got := Known(english).In(Mongolian); got != want {
			t.Errorf("%q is told as %q, want %q", english, got, want)
		}
	}
	reason := "no agent can start now: " + own
	if got := Known(reason).In(Mongolian); strings.Contains(got, own) {
		t.Errorf("the reason in %q stays English: %q", reason, got)
	}
}

func TestWhatAProgramWroteStays(t *testing.T) {
	t.Parallel()
	for _, own := range []string{
		"Runs out of memory", "When the computer is back, it goes on", "Sent 4 of 7 files", "Sends “hello” twice", "Asked too often",
		"Waking up the server", "When the build is done, merge it", "When an agent is done, read its answer", "ask an agent for help",
		"Rings twice", "Rang nobody", "Wakes nothing", "run tests first", "ring buffer is full", "wake lock is held", "send buffer is full",
	} {
		if got := Known(own); got != AsIs(own) {
			t.Errorf("%q is told as %q", own, got.In(Mongolian))
		}
	}
}

func TestAReasonSaysWhetherItIsTranslated(t *testing.T) {
	t.Parallel()
	inspectTheCode(t, func(node ast.Node, folder, at string) {
		field, isField := node.(*ast.Field)
		if !isField || field.Tag == nil || !isText(field.Type) || slices.Contains(notForTheApps, folder) || strings.Contains(at, "/internal/node/") {
			return
		}
		text, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			t.Fatal(err)
		}
		tag := reflect.StructTag(text)
		name, _, _ := strings.Cut(tag.Get("json"), ",")
		isChosenOrTyped := tag.Get("enum") != "" || tag.Get("maxLength") != ""
		if slices.Contains(reasons, name) && !isChosenOrTyped && !slices.Contains(translations, tag.Get("translate")) {
			t.Errorf(`%s: add translate:"yes" to %q when the hub or a computer writes it, "no" when a person does, and "some" with a ToldIn when both do`, at, name)
		}
	})
}

func isText(kind ast.Expr) bool {
	if pointer, isPointer := kind.(*ast.StarExpr); isPointer {
		kind = pointer.X
	}
	name, isName := kind.(*ast.Ident)
	return isName && name.Name == "string"
}

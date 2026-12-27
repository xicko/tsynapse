package wording

import (
	"go/ast"
	"slices"
	"strings"
	"testing"
)

var onlyForPrograms = []string{"agents.whyCrewFailed", "agenttest.classifies", "leftovers.WhyItStays"}

func TestAReasonIsNotToldAsItIs(t *testing.T) {
	t.Parallel()
	inspectTheCode(t, func(node ast.Node, _, at string) {
		call, isCall := node.(*ast.CallExpr)
		if !isCall || calledName(call.Fun) != "wording.AsIs" {
			return
		}
		ast.Inspect(call.Args[0], func(inner ast.Node) bool {
			if name, isName := inner.(*ast.Ident); isName && (name.Name == "Error" || isReason(name.Name) && name.Name != "Message") {
				t.Errorf("%s: the hub may have written %s itself, so tell it with wording.Known", at, name.Name)
			}
			return true
		})
	})
}

func TestAReturnedReasonIsTranslated(t *testing.T) {
	t.Parallel()
	constants := constantsOfTheHub(t)
	found := 0
	inspectTheCode(t, func(node ast.Node, folder, at string) {
		function, isFunction := node.(*ast.FuncDecl)
		if !isFunction || function.Body == nil || !givesAReason(function) || slices.Contains(onlyForPrograms, folder+"."+function.Name.Name) {
			return
		}
		ast.Inspect(function.Body, func(inner ast.Node) bool {
			given, isReturn := inner.(*ast.ReturnStmt)
			if !isReturn {
				return true
			}
			for _, value := range given.Results {
				text, _ := written(value)
				if name, isName := value.(*ast.Ident); isName {
					text = constants[folder+"."+name.Name]
				}
				if !strings.Contains(text, " ") {
					continue
				}
				found++
				if catalogs[Mongolian][text] == "" {
					t.Errorf("%s: %s returns a reason without a translation, add it to server/internal/wording/mongolian-answers.json: %q", at, function.Name.Name, text)
				}
			}
			return true
		})
	})
	if found < 20 {
		t.Errorf("found only %d reasons", found)
	}
}

func constantsOfTheHub(t *testing.T) map[string]string {
	t.Helper()
	constants := map[string]string{}
	inspectTheCode(t, func(node ast.Node, folder, _ string) {
		declared, isDeclared := node.(*ast.ValueSpec)
		if !isDeclared || len(declared.Names) != len(declared.Values) {
			return
		}
		for index, name := range declared.Names {
			if text, isWritten := written(declared.Values[index]); isWritten {
				constants[folder+"."+name.Name] = text
			}
		}
	})
	return constants
}

func givesAReason(function *ast.FuncDecl) bool {
	if isReason(function.Name.Name) {
		return true
	}
	if function.Type.Results == nil {
		return false
	}
	return slices.ContainsFunc(function.Type.Results.List, func(result *ast.Field) bool {
		return slices.ContainsFunc(result.Names, func(name *ast.Ident) bool { return isReason(name.Name) })
	})
}

func isReason(name string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(name, "why") || slices.ContainsFunc(reasons, func(reason string) bool { return strings.HasSuffix(name, strings.ToLower(reason)) })
}

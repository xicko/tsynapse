package danger

import (
	"errors"
	"io"
	"maps"
	"path"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

const (
	longestText = 64 << 10
	deepest     = 6

	longestValue  = 1 << 10
	mostVariants  = 200
	lettersInStep = 64
	openName      = "value_that_is_not_known"
	openValue     = "${" + openName + "}"
)

var (
	errOpen   = errors.New("only running it tells the value")
	languages = []syntax.LangVariant{syntax.LangBash, syntax.LangZsh}
)

type field struct {
	text   string
	isOpen bool
}

func (f field) program() string {
	return strings.TrimPrefix(strings.ToLower(path.Base(f.text)), "=")
}

func (f field) isFlag() bool {
	return strings.HasPrefix(f.text, "-")
}

type input struct {
	text    string
	isGiven bool
	isKnown bool
}

type reader struct {
	place    Place
	folder   string
	values   map[string]string
	unsteady map[string]bool
	depth    int
	found    *findings
}

func (r *reader) inside() *reader {
	inner := *r
	inner.values = maps.Clone(r.values)
	return &inner
}

func (r *reader) text(text string) {
	r.depth++
	defer func() { r.depth-- }()
	if len(text) > longestText || r.depth > deepest {
		r.found.add(Unreadable)
		return
	}
	if !r.found.wait(1 + len(text)/lettersInStep) {
		return
	}
	for _, language := range languages {
		file, err := syntax.NewParser(syntax.Variant(language)).Parse(strings.NewReader(text), "")
		if err == nil {
			r.unsteady = changedTwice(file, r.values)
			r.statements(file.Stmts)
			return
		}
	}
	r.found.add(Unreadable)
}

func changedTwice(file *syntax.File, before map[string]string) map[string]bool {
	times := map[string]int{}
	for name := range before {
		times[name]++
	}
	syntax.Walk(file, func(node syntax.Node) bool {
		switch node := node.(type) {
		case *syntax.Assign:
			if node.Name != nil {
				times[node.Name.Value]++
			}
			if node.Name != nil && (node.Append || node.Index != nil || node.Array != nil) {
				times[node.Name.Value]++
			}
		case *syntax.WordIter:
			names := node.Names
			if node.Name != nil {
				names = []*syntax.Lit{node.Name}
			}
			for _, name := range names {
				times[name.Value] += 2
			}
		case *syntax.CallExpr:
			for _, word := range node.Args {
				if name := word.Lit(); syntax.ValidName(name) && readsValues.has(node.Args[0].Lit()) {
					times[name] += 2
				}
			}
		}
		return true
	})
	maps.DeleteFunc(times, func(_ string, changes int) bool { return changes < 2 })
	unsteady := map[string]bool{}
	for name := range times {
		unsteady[name] = true
	}
	return unsteady
}

func (r *reader) statements(statements []*syntax.Stmt) {
	for _, statement := range statements {
		r.statement(statement, input{})
	}
}

func (r *reader) statement(statement *syntax.Stmt, given input) {
	if !r.found.wait(1) {
		return
	}
	for _, redirect := range statement.Redirs {
		if told := r.redirect(redirect); told.isGiven {
			given = told
		}
	}
	switch command := statement.Cmd.(type) {
	case *syntax.CallExpr:
		r.call(command, given)
	case *syntax.BinaryCmd:
		r.statement(command.X, given)
		if command.Op == syntax.Pipe || command.Op == syntax.PipeAll {
			given = r.said(command.X)
		}
		r.statement(command.Y, given)
	case nil:
	default:
		r.parts(command)
	}
}

func (r *reader) parts(node syntax.Node) {
	syntax.Walk(node, func(part syntax.Node) bool {
		if part == node {
			if shell, isOwn := node.(*syntax.Subshell); isOwn {
				r.inside().statements(shell.Stmts)
				return false
			}
			return true
		}
		switch part := part.(type) {
		case *syntax.Stmt:
			r.statement(part, input{})
			return false
		case *syntax.CmdSubst:
			r.inside().statements(part.Stmts)
			return false
		case *syntax.ProcSubst:
			r.inside().statements(part.Stmts)
			return false
		case *syntax.Assign:
			r.assign(part)
		}
		return true
	})
}

func (r *reader) assign(assign *syntax.Assign) {
	if assign.Name == nil || assign.Value == nil {
		return
	}
	value := r.whole(assign.Value)
	if value.isOpen || len(value.text) > longestValue || r.unsteady[assign.Name.Value] {
		return
	}
	if r.values == nil {
		r.values = map[string]string{}
	}
	r.values[assign.Name.Value] = value.text
}

func (r *reader) call(call *syntax.CallExpr, given input) {
	for _, assign := range call.Assigns {
		r.parts(assign)
		r.assign(assign)
	}
	var command []field
	for _, word := range call.Args {
		r.parts(word)
		command = append(command, r.fields(word)...)
	}
	r.judge(command, given)
}

func (r *reader) redirect(redirect *syntax.Redirect) input {
	if redirect.Word == nil {
		return input{}
	}
	r.parts(redirect.Word)
	if isDocument(redirect) {
		return r.document(redirect)
	}
	if redirect.Op == syntax.RdrIn {
		text, isScript := r.scriptAt(r.whole(redirect.Word))
		return input{text: text, isGiven: true, isKnown: isScript}
	}
	if isDisk(r.whole(redirect.Word)) {
		r.found.add(WritesDisk)
	}
	return input{}
}

func isDocument(redirect *syntax.Redirect) bool {
	return redirect.Op == syntax.Hdoc || redirect.Op == syntax.DashHdoc || redirect.Op == syntax.WordHdoc
}

func (r *reader) document(redirect *syntax.Redirect) input {
	told := input{isGiven: true, isKnown: true}
	switch {
	case redirect.Op == syntax.WordHdoc:
		told.text = r.whole(redirect.Word).text
	case redirect.Hdoc == nil:
	case redirect.Word.Lit() == "":
		told.text = rawText(redirect.Hdoc)
	default:
		r.parts(redirect.Hdoc)
		told.text = r.whole(redirect.Hdoc).text
	}
	return told
}

func (r *reader) said(statement *syntax.Stmt) input {
	silent := input{isGiven: true}
	for _, redirect := range statement.Redirs {
		if isDocument(redirect) {
			return r.document(redirect)
		}
	}
	call, isCall := statement.Cmd.(*syntax.CallExpr)
	if !isCall || len(call.Args) == 0 || !speakers.has(call.Args[0].Lit()) {
		return silent
	}
	var words []string
	for _, word := range call.Args[1:] {
		for _, said := range r.fields(word) {
			if !said.isFlag() {
				words = append(words, said.text)
			}
		}
	}
	return input{text: strings.Join(words, " "), isGiven: true, isKnown: true}
}

func (r *reader) settings() *expand.Config {
	return &expand.Config{
		Env: expand.FuncEnviron(r.valueOf), NoUnset: true,
		CmdSubst:  func(io.Writer, *syntax.CmdSubst) error { return errOpen },
		ProcSubst: func(*syntax.ProcSubst) (string, error) { return "", errOpen },
	}
}

func (r *reader) valueOf(name string) string {
	value, isSet := r.values[name]
	switch {
	case r.unsteady[name]:
		return ""
	case isSet:
		return value
	case name == "HOME":
		return r.place.Home
	case name == "PWD":
		return r.folder
	case name == "TMPDIR" && len(r.place.Temporary) > 0:
		return r.place.Temporary[0]
	}
	return ""
}

func (r *reader) fields(word *syntax.Word) []field {
	split := *word
	if syntax.SplitBraces(&split) && variants(split.Parts) > mostVariants {
		return []field{{text: openValue, isOpen: true}}
	}
	texts, err := expand.Fields(r.settings(), word)
	if err != nil {
		return []field{{text: r.partly(word.Parts), isOpen: true}}
	}
	fields := make([]field, 0, len(texts))
	for _, text := range texts {
		fields = append(fields, field{text: text})
	}
	return fields
}

func variants(parts []syntax.WordPart) int {
	product := 1
	for _, part := range parts {
		braces, isBraces := part.(*syntax.BraceExp)
		if !isBraces {
			continue
		}
		if braces.Sequence {
			return mostVariants + 1
		}
		sum := 0
		for _, word := range braces.Elems {
			sum += variants(word.Parts)
		}
		product = min(product*max(sum, 1), mostVariants+1)
	}
	return product
}

func (r *reader) whole(word *syntax.Word) field {
	text, err := expand.Literal(r.settings(), word)
	if err != nil {
		return field{text: r.partly(word.Parts), isOpen: true}
	}
	return field{text: text}
}

func (r *reader) partly(parts []syntax.WordPart) string {
	var known strings.Builder
	for _, part := range parts {
		if quoted, isQuoted := part.(*syntax.DblQuoted); isQuoted {
			known.WriteString(r.partly(quoted.Parts))
			continue
		}
		text, err := expand.Literal(r.settings(), &syntax.Word{Parts: []syntax.WordPart{part}})
		if err != nil {
			text = openValue
		}
		known.WriteString(text)
	}
	return known.String()
}

func rawText(word *syntax.Word) string {
	var text strings.Builder
	for _, part := range word.Parts {
		if literal, isLiteral := part.(*syntax.Lit); isLiteral {
			text.WriteString(literal.Value)
		}
	}
	return text.String()
}

func textsOf(fields []field) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, one := range fields {
			if !yield(one.text) {
				return
			}
		}
	})
}

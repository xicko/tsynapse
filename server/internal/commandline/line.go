package commandline

import (
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"mvdan.cc/sh/v3/syntax"
)

type Refusal string

const (
	NotFixed    Refusal = "not_fixed"
	RunsAny     Refusal = "runs_any"
	MayDelete   Refusal = "may_delete"
	SendsOut    Refusal = "sends_out"
	HoldsSecret Refusal = "holds_secret"
	longestLine         = 500
	nowhere             = "/dev/null"
	aroundLine          = " \t\n"
	bareMarks           = "-_@%+=:,./"
)

var (
	wrappingShells = list{"bash", "zsh", "sh"}
	systemPlaces   = list{"/bin/", "/usr/bin/"}
	wrappingFlags  = []string{"-lc", "-c"}
	joints         = []syntax.BinCmdOperator{syntax.AndStmt, syntax.OrStmt, syntax.Pipe}
	outputs        = []syntax.RedirOperator{syntax.RdrOut, syntax.AppOut, syntax.RdrAll, syntax.AppAll}
)

type Verdict struct {
	Line      string
	Never     Refusal
	OnlyReads bool
}

func Judge(text string) Verdict {
	line := strings.Trim(text, aroundLine)
	commands, isFixed := read(line)
	if inner, isWrapped := unwrap(commands); isFixed && isWrapped {
		line = strings.Trim(inner, aroundLine)
		commands, isFixed = read(line)
	}
	if !isFixed {
		return Verdict{Line: line, Never: NotFixed}
	}
	for _, command := range commands {
		if refusal := whyNever(command); refusal != "" {
			return Verdict{Line: line, Never: refusal}
		}
	}
	return Verdict{Line: line, OnlyReads: !slices.ContainsFunc(commands, mayChange)}
}

func unwrap(commands [][]string) (inner string, isWrapped bool) {
	if len(commands) != 1 || len(commands[0]) != 3 {
		return "", false
	}
	command := commands[0]
	isWrapped = isSystem(command[0], wrappingShells) && slices.Contains(wrappingFlags, command[1])
	return command[2], isWrapped
}

func isSystem(program string, known list) bool {
	folder, name := path.Split(program)
	return known.has(name) && (folder == "" || systemPlaces.has(folder))
}

func read(line string) (commands [][]string, isFixed bool) {
	if line == "" || utf8.RuneCountInString(line) > longestLine || strings.ContainsFunc(line, isHidden) {
		return nil, false
	}
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash), syntax.KeepComments(true)).Parse(strings.NewReader(line), "")
	if err != nil || len(file.Last) > 0 {
		return nil, false
	}
	for _, statement := range file.Stmts {
		found, isFixed := commandsOf(statement)
		if !isFixed {
			return nil, false
		}
		commands = append(commands, found...)
	}
	return commands, len(commands) > 0
}

func isHidden(letter rune) bool {
	return !unicode.IsPrint(letter) || letter == utf8.RuneError
}

func commandsOf(statement *syntax.Stmt) (commands [][]string, isFixed bool) {
	if len(statement.Comments) > 0 || statement.Negated || statement.Background || statement.Coprocess || statement.Disown {
		return nil, false
	}
	if slices.ContainsFunc(statement.Redirs, leavesSomething) {
		return nil, false
	}
	switch command := statement.Cmd.(type) {
	case *syntax.CallExpr:
		words, isFixed := wordsOf(command)
		return [][]string{words}, isFixed
	case *syntax.BinaryCmd:
		first, isFirstFixed := commandsOf(command.X)
		second, isSecondFixed := commandsOf(command.Y)
		return slices.Concat(first, second), isFirstFixed && isSecondFixed && slices.Contains(joints, command.Op)
	default:
		return nil, false
	}
}

func leavesSomething(redirect *syntax.Redirect) bool {
	if redirect.N != nil && !isNumber(redirect.N.Value) || redirect.Word == nil {
		return true
	}
	target := redirect.Word.Lit()
	if redirect.Op == syntax.DplOut {
		return !isNumber(target)
	}
	return target != nowhere || !slices.Contains(outputs, redirect.Op)
}

func isNumber(text string) bool {
	return text != "" && strings.Trim(text, "0123456789") == ""
}

func wordsOf(call *syntax.CallExpr) (words []string, isFixed bool) {
	if len(call.Assigns) > 0 || len(call.Args) == 0 {
		return nil, false
	}
	for _, argument := range call.Args {
		word, isFixed := textOf(argument.Parts)
		if !isFixed {
			return nil, false
		}
		words = append(words, word)
	}
	return words, true
}

func textOf(parts []syntax.WordPart) (text string, isFixed bool) {
	var whole strings.Builder
	for index, part := range parts {
		switch part := part.(type) {
		case *syntax.Lit:
			if strings.ContainsFunc(part.Value, isSpecial) || index == 0 && strings.HasPrefix(part.Value, "=") {
				return "", false
			}
			whole.WriteString(part.Value)
		case *syntax.SglQuoted:
			if part.Dollar {
				return "", false
			}
			whole.WriteString(part.Value)
		case *syntax.DblQuoted:
			quoted, isFixed := quotedText(part)
			if !isFixed {
				return "", false
			}
			whole.WriteString(quoted)
		default:
			return "", false
		}
	}
	return whole.String(), true
}

func isSpecial(letter rune) bool {
	isPlain := letter < utf8.RuneSelf && (unicode.IsLetter(letter) || unicode.IsDigit(letter) || strings.ContainsRune(bareMarks, letter))
	return !isPlain
}

func quotedText(quoted *syntax.DblQuoted) (text string, isFixed bool) {
	if quoted.Dollar || len(quoted.Parts) > 1 {
		return "", false
	}
	if len(quoted.Parts) == 0 {
		return "", true
	}
	literal, isLiteral := quoted.Parts[0].(*syntax.Lit)
	if !isLiteral || escapesSomething(literal.Value) {
		return "", false
	}
	return literal.Value, true
}

func escapesSomething(text string) bool {
	_, after, found := strings.Cut(text, `\`)
	return found && (after == "" || strings.ContainsRune("$`\"\\", rune(after[0])) || escapesSomething(after))
}

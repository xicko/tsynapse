package simulated

import (
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	quote       = "'"
	quoteInside = `'\''`
	mostWords   = 16
	longestLine = 8 << 10
)

var (
	allowedPrograms = []string{"input", "am"}
	refusals        = []string{"Error", "apksim shell:", "Exception"}
)

func lineOf(command []string) (string, error) {
	if len(command) == 0 || len(command) > mostWords || !slices.Contains(allowedPrograms, command[0]) {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "this command is not allowed on a simulated phone")
	}
	if slices.ContainsFunc(command, func(word string) bool { return strings.ContainsAny(word, "\x00\r\n") }) {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "a command for a simulated phone has one line")
	}
	line := quoted(command...)
	if len(line) > longestLine {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "a command for a simulated phone is too long")
	}
	return line, nil
}

func quoted(words ...string) string {
	each := make([]string, 0, len(words))
	for _, word := range words {
		each = append(each, quote+strings.ReplaceAll(word, quote, quoteInside)+quote)
	}
	return strings.Join(each, " ")
}

func saysNo(output string) bool {
	return slices.ContainsFunc(refusals, func(refusal string) bool {
		return strings.HasPrefix(output, refusal) || strings.Contains(output, "\n"+refusal)
	})
}

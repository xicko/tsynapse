package care

import (
	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func textsOf(problem store.Problem) core.ProblemTexts {
	return core.ProblemTexts{
		Title:  spoken(problem.Texts.Title, problem.Title),
		Detail: spoken(problem.Texts.Detail, problem.Detail),
		Action: spoken(problem.Texts.Action, problem.Action),
		Over:   spoken(problem.Texts.Over, problem.Over),
	}
}

func spoken(kept wording.Text, english string) wording.Text {
	if kept.String() == english {
		return kept
	}
	return wording.AsIs(english)
}

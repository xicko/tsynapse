package wording

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"sync"
)

var places = regexp.MustCompile(`%(\[\d+\])?[.\d]*([a-z])`)

type answer struct {
	english string
	shape   *regexp.Regexp
}

var filledAnswers = sync.OnceValue(func() []answer {
	var found []answer
	for english := range answers {
		if places.MatchString(english) {
			found = append(found, answer{english: english, shape: shapeOf(english)})
		}
	}
	slices.SortFunc(found, func(one, other answer) int {
		return cmp.Or(cmp.Compare(ownLetters(other.english), ownLetters(one.english)), strings.Compare(one.english, other.english))
	})
	return found
})

func Known(text string) Text {
	said := AsIs(text)
	for spoken, catalog := range catalogs {
		said.in[spoken] = cmp.Or(catalog[text], said.in[spoken])
	}
	if said != AsIs(text) {
		return said
	}
	for _, known := range filledAnswers() {
		if parts := known.shape.FindStringSubmatch(text); parts != nil {
			return refilled(text, known.english, parts[1:])
		}
	}
	return said
}

func refilled(text, english string, parts []string) Text {
	values := make([]any, 0, len(parts))
	for _, part := range parts {
		values = append(values, Known(part))
	}
	said := AsIs(text)
	for spoken, catalog := range catalogs {
		if pattern, isTranslated := catalog[english]; isTranslated {
			said.in[spoken] = fill(places.ReplaceAllString(pattern, "%${1}s"), Language(spoken), values)
		}
	}
	return said
}

func shapeOf(english string) *regexp.Regexp {
	var shape strings.Builder
	shape.WriteString(`(?s)^`)
	last := 0
	for _, at := range places.FindAllStringSubmatchIndex(english, -1) {
		shape.WriteString(regexp.QuoteMeta(english[last:at[0]]))
		if english[at[4]:at[5]] == "d" {
			shape.WriteString(`(-?\d+)`)
		} else {
			shape.WriteString(`(.+?)`)
		}
		last = at[1]
	}
	shape.WriteString(regexp.QuoteMeta(english[last:]) + `$`)
	return regexp.MustCompile(shape.String())
}

func ownLetters(english string) int {
	return len(places.ReplaceAllString(english, ""))
}

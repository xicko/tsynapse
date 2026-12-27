package wording

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

const (
	fewestLetters      = 4
	fewestBeforeWords  = 8
	fewestAfterAnother = 12
	listed             = ", "
)

var (
	places = regexp.MustCompile(`%(\[\d+\])?[.\d]*([a-z])`)

	beforeOurs   = []string{", and ", "because ", "changed to ", "tsynapse on ", "too old to ", " about ", " after ", " ran ", " within "}
	beforeReason = []string{": ", ". "}
	afterOurs    = []string{", because ", ", but ", ". It continues afterwards", " ago"}

	sentencesOfRules = []string{"When ", "Asks an agent ", "ask an agent "}
)

type answer struct {
	english string
	begins  string
	ends    string
	shape   *regexp.Regexp
	ours    []bool
}

var filledAnswers = sync.OnceValue(func() []answer {
	var found []answer
	for english := range catalogs[Mongolian] {
		if places.MatchString(english) && (answers[english] != "" || isTelling(english)) {
			own := places.Split(english, -1)
			found = append(found, answer{english: english, begins: plainly(own[0]), ends: plainly(own[len(own)-1]), shape: shapeOf(english), ours: oursIn(english)})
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
		if !strings.HasPrefix(text, known.begins) || !strings.HasSuffix(text, known.ends) {
			continue
		}
		if parts := known.shape.FindStringSubmatch(text); parts != nil {
			return refilled(text, known, parts[1:])
		}
	}
	return said
}

func refilled(text string, known answer, parts []string) Text {
	values := make([]any, 0, len(parts))
	for index, part := range parts {
		if known.ours[index] {
			values = append(values, knownPart(part))
		} else {
			values = append(values, AsIs(part))
		}
	}
	said := AsIs(text)
	for spoken, catalog := range catalogs {
		if pattern, isTranslated := catalog[known.english]; isTranslated {
			said.in[spoken] = fill(places.ReplaceAllString(pattern, "%${1}s"), Language(spoken), values)
		}
	}
	return said
}

func oursIn(english string) []bool {
	openings := beforeOurs
	if answers[english] != "" {
		openings = slices.Concat(beforeOurs, beforeReason)
	}
	var ours []bool
	last := 0
	for _, at := range places.FindAllStringSubmatchIndex(english, -1) {
		before, after, verb := english[last:at[0]], english[at[1]:], english[at[4]:at[5]]
		ours = append(ours, verb == "w" || verb == "v" ||
			slices.ContainsFunc(openings, func(words string) bool { return strings.HasSuffix(before, words) }) ||
			slices.ContainsFunc(afterOurs, func(words string) bool { return strings.HasPrefix(after, words) }))
		last = at[1]
	}
	return ours
}

func knownPart(part string) Text {
	if !strings.Contains(part, " ") && answers[part] == "" {
		return AsIs(part)
	}
	said := Known(part)
	if said != AsIs(part) || !strings.Contains(part, listed) {
		return said
	}
	var each []Text
	for one := range strings.SplitSeq(part, listed) {
		each = append(each, knownPart(one))
	}
	return Join(each, listed)
}

func isTelling(english string) bool {
	letters := 0
	for _, character := range places.ReplaceAllString(english, "") {
		if unicode.IsLetter(character) {
			letters++
		}
	}
	switch {
	case slices.ContainsFunc(sentencesOfRules, func(begins string) bool { return strings.HasPrefix(english, begins) }):
		return false
	case takesOnlyNumbers(english):
		return letters >= fewestLetters
	case places.FindStringIndex(english)[0] > 0:
		return letters >= fewestBeforeWords
	default:
		return letters >= fewestAfterAnother
	}
}

func takesOnlyNumbers(english string) bool {
	return !slices.ContainsFunc(places.FindAllStringSubmatch(english, -1), func(place []string) bool { return place[2] != "d" })
}

func shapeOf(english string) *regexp.Regexp {
	var shape strings.Builder
	shape.WriteString(`(?s)^`)
	last := 0
	for _, at := range places.FindAllStringSubmatchIndex(english, -1) {
		shape.WriteString(regexp.QuoteMeta(plainly(english[last:at[0]])))
		if english[at[4]:at[5]] == "d" {
			shape.WriteString(`(-?\d+)`)
		} else {
			shape.WriteString(`(.+?)`)
		}
		last = at[1]
	}
	shape.WriteString(regexp.QuoteMeta(plainly(english[last:])) + `$`)
	return regexp.MustCompile(shape.String())
}

func plainly(part string) string {
	return strings.ReplaceAll(part, "%%", "%")
}

func ownLetters(english string) int {
	return len(places.ReplaceAllString(english, ""))
}

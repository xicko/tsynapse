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
	fewestAfterAnother = 12
	listed             = ", "
)

var places = regexp.MustCompile(`%(\[\d+\])?[.\d]*([a-z])`)

type answer struct {
	english string
	begins  string
	ends    string
	shape   *regexp.Regexp
}

var filledAnswers = sync.OnceValue(func() []answer {
	var found []answer
	for english := range catalogs[Mongolian] {
		if places.MatchString(english) && (answers[english] != "" || isTelling(english)) {
			own := places.Split(english, -1)
			found = append(found, answer{english: english, begins: plainly(own[0]), ends: plainly(own[len(own)-1]), shape: shapeOf(english)})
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
			return refilled(text, known.english, parts[1:])
		}
	}
	return said
}

func refilled(text, english string, parts []string) Text {
	values := make([]any, 0, len(parts))
	for _, part := range parts {
		values = append(values, knownPart(part))
	}
	said := AsIs(text)
	for spoken, catalog := range catalogs {
		if pattern, isTranslated := catalog[english]; isTranslated {
			said.in[spoken] = fill(places.ReplaceAllString(pattern, "%${1}s"), Language(spoken), values)
		}
	}
	return said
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
	for _, one := range strings.Split(part, listed) {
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
	first := places.FindStringIndex(english)
	return letters >= fewestAfterAnother || letters >= fewestLetters && (first[0] > 0 || takesOnlyNumbers(english))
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

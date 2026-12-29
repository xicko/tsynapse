package wording

import (
	_ "embed"
	"encoding/json"
	"maps"

	"golang.org/x/text/language"
)

type Language int

const (
	English Language = iota
	Mongolian
)

var Languages = []Language{English, Mongolian}

var (
	//go:embed mongolian.json
	mongolian []byte
	//go:embed mongolian-answers.json
	mongolianAnswers []byte

	tags     = [...]language.Tag{English: language.English, Mongolian: language.Mongolian}
	nearest  = language.NewMatcher(tags[:])
	answers  = read(mongolianAnswers)
	catalogs = [len(tags)]map[string]string{Mongolian: joined(read(mongolian), answers)}
)

func Nearest(wanted string) Language {
	_, index := language.MatchStrings(nearest, wanted)
	return Language(index)
}

func (l Language) Tag() string {
	return tags[l].String()
}

func joined(said, answered map[string]string) map[string]string {
	all := maps.Clone(said)
	maps.Copy(all, answered)
	return all
}

func read(catalog []byte) map[string]string {
	texts := map[string]string{}
	if err := json.Unmarshal(catalog, &texts); err != nil {
		panic("read a catalog of texts: " + err.Error())
	}
	return texts
}

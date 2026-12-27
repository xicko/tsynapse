package wording

import (
	_ "embed"
	"encoding/json"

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

	tags     = [...]language.Tag{English: language.English, Mongolian: language.Mongolian}
	nearest  = language.NewMatcher(tags[:])
	catalogs = [len(tags)]map[string]string{Mongolian: read(mongolian)}
)

func Nearest(wanted string) Language {
	_, index := language.MatchStrings(nearest, wanted)
	return Language(index)
}

func read(catalog []byte) map[string]string {
	texts := map[string]string{}
	if err := json.Unmarshal(catalog, &texts); err != nil {
		panic("read a catalog of texts: " + err.Error())
	}
	return texts
}

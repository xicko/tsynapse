package secrecy

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
)

//go:embed rules.json
var written []byte

type rules struct {
	SecretWords []string `json:"secretWords"`
	CodeWords   []string `json:"codeWords"`
	Keys        []shape  `json:"keys"`
	SecretFiles []string `json:"secretFiles"`
	OpenFiles   []string `json:"openFiles"`
	Free        []shape  `json:"free"`
}

type shape struct {
	Name    string   `json:"name"`
	Pattern string   `json:"pattern"`
	InFiles []string `json:"inFiles"`
	Named   bool     `json:"named"`
}

type shapes []*regexp.Regexp

var (
	known       = readRules()
	secretWords = NewWords(known.SecretWords...)
	codeWords   = NewWords(known.CodeWords...)
	keys        = compiled(known.Keys)
	free        = compiled(known.Free)
)

func readRules() rules {
	var read rules
	if err := json.Unmarshal(written, &read); err != nil {
		panic("the rules about secrets cannot be read: " + err.Error())
	}
	return read
}

func compiled(wanted []shape) shapes {
	made := make(shapes, 0, len(wanted))
	for _, one := range wanted {
		made = append(made, regexp.MustCompile(one.Pattern))
	}
	return made
}

func (s shapes) match(text string) bool {
	return slices.ContainsFunc(s, func(one *regexp.Regexp) bool { return one.MatchString(text) })
}

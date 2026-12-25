package secrecy

import (
	_ "embed"
	"encoding/json"
)

//go:embed rules.json
var written []byte

type rules struct {
	SecretWords []string `json:"secretWords"`
	CodeWords   []string `json:"codeWords"`
}

var (
	known       = readRules()
	secretWords = NewWords(known.SecretWords...)
	codeWords   = NewWords(known.CodeWords...)
)

func readRules() rules {
	var read rules
	if err := json.Unmarshal(written, &read); err != nil {
		panic("the rules about secrets cannot be read: " + err.Error())
	}
	return read
}

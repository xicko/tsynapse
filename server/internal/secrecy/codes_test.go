package secrecy

import (
	_ "embed"
	"encoding/json"
	"slices"
	"testing"
)

//go:embed cases.json
var writtenCases []byte

type examples struct {
	HoldsCode   []string `json:"holdsCode"`
	HoldsNoCode []string `json:"holdsNoCode"`
	Guessed     []struct {
		Text string `json:"text"`
		Kind Kind   `json:"kind"`
	} `json:"guessed"`
}

func readCases(t *testing.T) examples {
	t.Helper()
	var read examples
	if err := json.Unmarshal(writtenCases, &read); err != nil {
		t.Fatal(err)
	}
	if len(read.HoldsCode) == 0 || len(read.HoldsNoCode) == 0 {
		t.Fatal("there are no cases")
	}
	return read
}

func TestCodesAndPasswordsAreFound(t *testing.T) {
	for _, text := range readCases(t).HoldsCode {
		if !HoldsCode(text) {
			t.Errorf("missed %q", text)
		}
	}
}

func TestOrdinaryTextsHoldNoCode(t *testing.T) {
	for _, text := range readCases(t).HoldsNoCode {
		if HoldsCode(text) {
			t.Errorf("took %q for a code", text)
		}
	}
}

func TestASpaceInTheListsIsTheEdgeOfAWord(t *testing.T) {
	pin, bank := NewWords(" pin ", " bank"), " bank"
	for text, want := range map[string]bool{"Your PIN": true, "Spinning": false, "Banking": true, "Databank": false} {
		if got := pin.In(Folded(text)); got != want {
			t.Errorf("found the words in %q: %v, want %v", text, got, want)
		}
	}
	if !slices.Contains(pin, bank) {
		t.Errorf("%q lost the edge in front of a word", pin)
	}
}

func TestSecretsAreNamedInEveryWayToWriteThem(t *testing.T) {
	for text, want := range map[string]bool{
		"Pass\u200bword": true,
		"ＯＴＰ":            true,
		"PASSWORT":       true,
		"Notes":          false,
	} {
		if got := NamesSecret(text); got != want {
			t.Errorf("%q names a secret: %v, want %v", text, got, want)
		}
	}
}

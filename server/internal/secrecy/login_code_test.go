package secrecy

import (
	_ "embed"
	"encoding/json"
	"testing"
)

//go:embed login_codes.json
var writtenLoginCodes []byte

func TestTheCodeOfALoginIsRead(t *testing.T) {
	var cases struct {
		Codes  map[string]string `json:"codes"`
		Others []string          `json:"others"`
	}
	if err := json.Unmarshal(writtenLoginCodes, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Codes) < 50 || len(cases.Others) < 30 {
		t.Fatal("there are too few cases")
	}
	for text, want := range cases.Codes {
		if got := LoginCode(text); got != want {
			t.Errorf("read %q in %q, want %q", got, text, want)
		}
	}
	for _, text := range cases.Others {
		if got := LoginCode(text); got != "" {
			t.Errorf("took %q in %q for a code", got, text)
		}
	}
}

func FuzzTheCodeOfALogin(f *testing.F) {
	f.Add("Your code is 482913")
	f.Add("\xff код 4829\n")
	f.Fuzz(func(t *testing.T, text string) {
		if code := LoginCode(text); len(code) > 12 {
			t.Errorf("%q is no code", code)
		}
	})
}

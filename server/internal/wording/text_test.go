package wording

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestATextIsSaidInTheLanguageOfItsReader(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		text      Text
		english   string
		mongolian string
	}{
		"values in another order":      {Say("%d new files from %s", 3, "laptop"), "3 new files from laptop", "laptop төхөөрөмжөөс 3 шинэ файл"},
		"a text inside of a text":      {Say("It did not answer for %s.", Say("%d minutes", 5)), "It did not answer for 5 minutes.", "5 минут хариу өгсөнгүй."},
		"without a translation":        {Say("Nobody has translated %s", Say("a minute")), "Nobody has translated a minute", "Nobody has translated a minute"},
		"words of the owner":           {AsIs("The hub is back"), "The hub is back", "The hub is back"},
		"words of the owner in a text": {Say("%s failed", "a computer 100%"), "a computer 100% failed", "a computer 100% алдаатай дууслаа"},
		"a list":                       {Listed([]Text{AsIs("one"), Say("a minute"), AsIs("three")}), "one, a minute and three", "one, нэг минут болон three"},
		"a list of one":                {Listed([]Text{AsIs("one")}), "one", "one"},
		"nothing":                      {Listed(nil), "", ""},
		"lines":                        {Join([]Text{Say("Solved"), AsIs("one")}, "\n"), "Solved\none", "Шийдэгдлээ\none"},
		"a changed text": {
			Say("Solved").Changed(func(_ Language, text string) string { return strings.ToUpper(text) }), "SOLVED", "ШИЙДЭГДЛЭЭ",
		},
	} {
		if got := test.text.In(English); got != test.english {
			t.Errorf("%s: English is %q, want %q", name, got, test.english)
		}
		if got := test.text.In(Mongolian); got != test.mongolian {
			t.Errorf("%s: Mongolian is %q, want %q", name, got, test.mongolian)
		}
		stored, err := json.Marshal(test.text)
		if err != nil {
			t.Fatal(err)
		}
		var read Text
		if err := json.Unmarshal(stored, &read); err != nil {
			t.Fatalf("%s: read %s: %v", name, stored, err)
		}
		if read.In(English) != test.english || read.In(Mongolian) != test.mongolian {
			t.Errorf("%s: %s was read as %q", name, stored, read)
		}
	}
}

func TestATextFromBeforeTheLanguagesIsRead(t *testing.T) {
	t.Parallel()
	var read Text
	if err := json.Unmarshal([]byte(`"The hub is back"`), &read); err != nil {
		t.Fatal(err)
	}
	if read != AsIs("The hub is back") {
		t.Errorf("read %q", read)
	}
	if err := json.Unmarshal([]byte(`3`), &read); err == nil {
		t.Error("a number was read as a text")
	}
}

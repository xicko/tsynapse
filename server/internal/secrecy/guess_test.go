package secrecy

import "testing"

func TestWhatACopiedTextLooksLike(t *testing.T) {
	kinds := map[Kind]int{}
	for _, one := range readCases(t).Guessed {
		kinds[one.Kind]++
		if got := Guess(one.Text); got != one.Kind {
			t.Errorf("%q looks like %q, want %q", one.Text, got, one.Kind)
		}
	}
	if len(kinds) != 4 {
		t.Errorf("the cases know only %v", kinds)
	}
}

func TestABrokenTextIsStillChecked(t *testing.T) {
	if got := Guess("4829\xff13"); got != Code {
		t.Errorf("a code with a broken letter looks like %q", got)
	}
}

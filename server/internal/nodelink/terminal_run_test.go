package nodelink

import "testing"

func TestACommandIsShownWithoutADoubt(t *testing.T) {
	t.Parallel()
	for want, arguments := range map[string][]string{
		"make test":                              {"make", "test"},
		`sh -c "cd /srv && make | tail"`:         {"sh", "-c", "cd /srv && make | tail"},
		`echo "" "a b" "a\" \"b"`:                {"echo", "", "a b", `a" "b`},
		`echo "one\ncommand: two" "\u202egnp"`:   {"echo", "one\ncommand: two", "\u202egnp"},
		"./gradlew :app:assemble --dir=~/über+1": {"./gradlew", ":app:assemble", "--dir=~/über+1"},
	} {
		if got := CommandLine(arguments); got != want {
			t.Errorf("%q is shown as %s, want %s", arguments, got, want)
		}
	}
}

package vitals

import "strings"

const cardPrefix = "en"

func realCards() (func(name string) bool, error) {
	return func(name string) bool { return strings.HasPrefix(name, cardPrefix) }, nil
}

package secrecy

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Kind string

const (
	Nothing  Kind = ""
	Code     Kind = "code"
	Key      Kind = "key"
	Password Kind = "password"

	shortestPassword  = 8
	longestPassword   = 128
	shortestScrambled = 8
	shortestOfTwo     = 12
	fewWords          = 4
	longestMessage    = 300
	mixedKinds        = 3
)

var (
	codeAlone    = regexp.MustCompile(`^(?:\p{L}-)?(?:\p{Nd}{4,8}|\p{Nd}{3,4}[ -]\p{Nd}{3,4})$`)
	wholePath    = regexp.MustCompile(`^(?:~|\.{1,2}|[A-Za-z]:)?[/\\][^/\\]+[/\\]`)
	inPath       = regexp.MustCompile(`^[\p{L}\p{N}._@+~,():/\\-]+$`)
	separators   = regexp.MustCompile(`[/\\]`)
	pathSigns    = strings.NewReplacer("/", "", `\`, "", ".", "", "_", "", "-", "", "@", "")
	afterItsName = regexp.MustCompile(`[:=：]\s*\S`)
)

func Guess(text string) Kind {
	text = strings.TrimSpace(strings.ToValidUTF8(text, ""))
	words := strings.Fields(text)
	switch {
	case len(words) == 0:
		return Nothing
	case codeAlone.MatchString(Visible(text)):
		return Code
	case keys.match(text):
		return Key
	case len(words) == 1 && isPassword(words[0]) || len(words) <= fewWords && anyScrambled(words):
		return Password
	case utf8.RuneCountInString(text) > longestMessage:
		return Nothing
	default:
		return guessMessage(Visible(text))
	}
}

func guessMessage(shown string) Kind {
	folded := Folded(shown)
	namesSecret := secretWords.In(folded)
	switch {
	case (namesSecret || codeWords.In(folded)) && hasCode(shown):
		return Code
	case namesSecret && afterItsName.MatchString(shown):
		return Password
	default:
		return Nothing
	}
}

func isPassword(word string) bool {
	length := utf8.RuneCountInString(word)
	if length < shortestPassword || length > longestPassword || free.match(word) || isPath(word) {
		return false
	}
	return kindsOf(word) >= mixedKinds
}

func anyScrambled(words []string) bool {
	for _, word := range words {
		if !free.match(word) && !isPath(word) && isScrambled(word) {
			return true
		}
	}
	return false
}

func isPath(word string) bool {
	if !separators.MatchString(word) || !inPath.MatchString(word) {
		return false
	}
	for _, part := range separators.Split(word, -1) {
		if isScrambled(part) {
			return false
		}
	}
	return wholePath.MatchString(word) || kindsOf(pathSigns.Replace(word)) < mixedKinds
}

type letterKind int

const (
	otherLetter letterKind = iota
	small
	capital
	digit
	sign
)

func kindOf(character rune) letterKind {
	switch {
	case unicode.IsLower(character):
		return small
	case unicode.IsUpper(character):
		return capital
	case unicode.IsNumber(character):
		return digit
	case unicode.IsLetter(character):
		return otherLetter
	default:
		return sign
	}
}

func kindsOf(word string) int {
	var seen [sign + 1]bool
	for _, character := range word {
		seen[kindOf(character)] = true
	}
	count := 0
	for _, kind := range []letterKind{small, capital, digit, sign} {
		if seen[kind] {
			count++
		}
	}
	return count
}

func isScrambled(word string) bool {
	length, changes, before := 0, 0, sign
	seen := map[letterKind]bool{}
	for _, character := range word {
		kind := kindOf(character)
		if kind == sign {
			continue
		}
		isStartOfWord := before == capital && kind == small
		if length > 0 && kind != before && !isStartOfWord {
			changes++
		}
		length++
		before = kind
		seen[kind] = true
	}
	shortest := shortestOfTwo
	if len(seen) >= mixedKinds {
		shortest = shortestScrambled
	}
	return length >= shortest && 3*changes >= length
}

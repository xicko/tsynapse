package secrecy

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	codeReach    = 60
	nextSentence = 40
	besideLabel  = 4
	longestRead  = 4000
	twiceThree   = 6
)

var (
	digitCode   = regexp.MustCompile(`\d{3}[ -]\d{3}|\d(?: \d){3,7}|\d{2}-\d{2}-\d{2}|\d{4,8}`)
	letterCode  = regexp.MustCompile(`[A-Z0-9]{4,5}-[A-Z0-9]{4,5}|[A-Z0-9]{4,10}`)
	codePrefix  = regexp.MustCompile(`(?:^|[^\p{L}\p{N}-])([A-Z]{1,3}-)$`)
	year        = regexp.MustCompile(`^(?:19|20)\d\d$`)
	date        = regexp.MustCompile(`^(?:[0-2]\d|3[01])-(?:[0-2]\d|3[01])-\d\d$`)
	partOfMore  = regexp.MustCompile(`(?:[\p{L}\p{N}_+$€£¥₮#@/=]|\d[ .,:-]|[*•][ -]?)$`)
	goesOn      = regexp.MustCompile(`(?i)^(?:[\p{L}\p{N}_%:/@$€£¥₮=]|[.,-]\d| \d| ?(?:[$€£¥₮]|(?:usd|eur|gbp|mnt|cny|rub|төг\p{L}*|tug\p{L}*|kb|mb|gb|km|min|minutes?|hours?|days?|минут\p{L}*|цаг\p{L}*|хоног\p{L}*|өдөр)(?:[^\p{L}]|$)))`)
	sentenceEnd = regexp.MustCompile(`[.!?。！？] |[。！？]`)
	discount    = regexp.MustCompile(`(?i)\d ?%|(?:^|\P{L})(?:off|discount|coupon|promo\p{L}*|voucher|cashback|хямдрал\p{L}*|хөнгөлөлт\p{L}*|урамшуул\p{L}*|купон\p{L}*|hyamdral\p{L}*|uramshuul\p{L}*)(?:\P{L}|$)`)
	otherCode   = regexp.MustCompile(`(?i)(?:^|\P{L})(?:zip|postal|post|area|country|dialling|dialing|error|status|exit|source|dress|product|item|style|bar|qr|promo|promotion|discount|coupon|voucher|gift|referral|invite|invitation|tracking|swift|морз\p{L}*|алдааны|шуудангийн|улсын|бүсийн|бараан\p{L}*|бар|урамшууллын|хямдралын|урилгын|aldaanii|shuudangiin)[ -]?(?:code|код|kod)\p{L}*|(?:^|\P{L})(?:barcode|баркод|qr)\p{L}*`)

	namesCode = append(NewWords(" code", " pin ", " pin код", " tan ", " kod", " kode ", " код", " código", " codice", " verif", " баталгаа", " batalgaa", " нэвтрэ", " nevtre", " пин ", "コード", "코드", "인증"), secretWords...)
	forLogin  = append(NewWords(" verif", " sign in", " log in", " login", " нэвтрэ", " баталгаа", " nevtre", " batalgaa"), secretWords...)
	notBefore = NewWords(" card ", " cards ", " order ", " account ", " acc ", " amount ", " phone ", " tel ", " call ", " room ", " flight ", " invoice ", " parcel ", " ref ", " reference ", " ending ", " ending in ", " ends with ", " ending with ",
		" карт ", " картын ", " данс ", " дансны ", " данснаас ", " дүн ", " утас ", " утасны ", " захиалга ", " захиалгын ", " илгээмж ", " тасалбар ", " лавлах ", " kart ", " dans ", " dun ", " utas ", " zahialga ", " lavlah ")
	notAfter = NewWords(" number ", " numbers ", " дугаар", " дансны ", " данснаас ", " дансанд ", " тоот ", " dugaar", " dans", " утас", " utas")
)

func LoginCode(text string) string {
	text = strings.ReplaceAll(text[:min(len(text), longestRead)], "\n", "。")
	shown := otherCode.ReplaceAllString(withLatinDigits(Visible(text)), " ")
	folded := Folded(shown)
	if !namesCode.In(folded) || discount.MatchString(shown) && !forLogin.In(folded) {
		return ""
	}
	if code := nearestCode(shown, digitCode); code != "" {
		return strings.NewReplacer(" ", "", "-", "").Replace(code)
	}
	return nearestCode(shown, letterCode)
}

func Spaced(code string) string {
	if len(code) != twiceThree || strings.ContainsFunc(code, unicode.IsLetter) {
		return code
	}
	return code[:3] + " " + code[3:]
}

func nearestCode(shown string, form *regexp.Regexp) string {
	best, nearest := "", codeReach+1
	for _, found := range form.FindAllStringIndex(shown, -1) {
		before, written, after := shown[:found[0]], shown[found[0]:found[1]], shown[found[1]:]
		if prefix := codePrefix.FindStringSubmatchIndex(before); prefix != nil {
			before = before[:prefix[2]]
		}
		if cutsWord(before, after) || namesOther(before, after) {
			continue
		}
		afterName := awayFrom(before, true)
		away := min(afterName, awayFrom(after, false))
		if away < nearest && isCode(written, afterName <= besideLabel, strings.HasSuffix(strings.TrimSpace(before), ":")) {
			best, nearest = written, away
		}
	}
	return best
}

func isCode(written string, isLabelled, isAfterColon bool) bool {
	letters := strings.IndexFunc(written, unicode.IsLetter) >= 0
	digits := strings.IndexFunc(written, unicode.IsDigit) >= 0
	switch {
	case letters && digits:
		return true
	case letters:
		return isLabelled && isAfterColon
	case year.MatchString(written):
		return isLabelled
	default:
		return !date.MatchString(written)
	}
}

func cutsWord(before, after string) bool {
	last, _ := utf8.DecodeLastRuneInString(before)
	next, _ := utf8.DecodeRuneInString(after)
	return partOfMore.MatchString(before) && !writesWithoutSpaces(last) || goesOn.MatchString(after) && !writesWithoutSpaces(next)
}

func writesWithoutSpaces(character rune) bool {
	return unicode.In(character, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

func namesOther(before, after string) bool {
	last := Folded(before)
	isBeside := slices.ContainsFunc(notBefore, func(word string) bool { return strings.HasSuffix(last, word) })
	next := Folded(after)
	return isBeside || slices.ContainsFunc(notAfter, func(word string) bool { return strings.HasPrefix(next, word) })
}

func awayFrom(side string, isBefore bool) int {
	ends := sentenceEnd.FindAllStringIndex(side, -1)
	near := side
	if len(ends) > 0 && isBefore {
		near = side[ends[len(ends)-1][1]:]
	} else if len(ends) > 0 {
		near = side[:ends[0][0]]
	}
	return min(nearestWord(near, isBefore), nextSentence+nearestWord(side, isBefore))
}

func nearestWord(side string, isBefore bool) int {
	folded := Folded(side)
	away := codeReach + 1
	for _, word := range namesCode {
		if isBefore {
			if at := strings.LastIndex(folded, word); at >= 0 {
				_, rest, _ := strings.Cut(folded[at+1:], " ")
				away = min(away, utf8.RuneCountInString(strings.TrimSpace(rest)))
			}
		} else if at := strings.Index(folded, word); at >= 0 {
			away = min(away, utf8.RuneCountInString(folded[:at]))
		}
	}
	return away
}

func withLatinDigits(text string) string {
	return strings.Map(func(character rune) rune {
		for _, zero := range []rune{'٠', '۰', '०'} {
			if character >= zero && character <= zero+9 {
				return '0' + character - zero
			}
		}
		return character
	}, text)
}

package notifications

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/notifications/summary"
)

const (
	chatCategory      = "COMMUNICATION"
	mostKindsWithWord = 10
	messagesOfOneKind = 1000
	wordsOfOneKind    = 3
	mostCandidates    = 50
	shortestName      = 4
	shortestCaseless  = 2
)

type countedMessage struct {
	store.ListMessagesOfKindRow
	texts []string
}

type repeatedWord struct {
	written  string
	messages []countedMessage
}

type candidate struct {
	written, folded string
	came            int
	inTitle         bool
}

func (s *Service) wordsOfKinds(ctx context.Context, kinds []store.ListUnopenedKindsRow, rules blockRules, since time.Time) ([]UnopenedKind, error) {
	kept, err := s.queries.ListKeptTexts(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which texts are kept: %w", err)
	}
	var found []UnopenedKind
	for _, kind := range kinds[:min(len(kinds), mostKindsWithWord)] {
		rows, err := s.queries.ListMessagesOfKind(ctx, store.ListMessagesOfKindParams{SourceIds: kind.SourceIds, Since: since, RowLimit: messagesOfOneKind})
		if err != nil {
			return nil, fmt.Errorf("read the messages of a kind: %w", err)
		}
		wanted, unopened := s.sorted(kind, rows, rules, keptOf(kept, kind))
		words := repeatedWords(wanted, unopened)
		if len(words) == 0 || slices.ContainsFunc(rows, func(row store.ListMessagesOfKindRow) bool {
			return isTooImportant(kind, store.ListTextsOfKindRow{Title: row.Title, Conversation: row.Conversation, Body: row.Body})
		}) {
			continue
		}
		for _, word := range words {
			found = append(found, toUnopenedWord(kind, word))
		}
	}
	return found, nil
}

func mayHoldWords(kind store.ListUnopenedKindsRow) bool {
	app := appOf(kind)
	return app.LeftOutFor() == summary.Allowed && (app.Category == nil || *app.Category != chatCategory)
}

func keptOf(kept []store.ListKeptTextsRow, kind store.ListUnopenedKindsRow) []string {
	var texts []string
	for _, one := range kept {
		if one.Platform == kind.Platform && strings.EqualFold(one.AppID, kind.AppID) && one.ChannelID == kind.ChannelID {
			texts = append(texts, one.WithText)
		}
	}
	return texts
}

func (s *Service) sorted(kind store.ListUnopenedKindsRow, rows []store.ListMessagesOfKindRow, rules blockRules, kept []string) (wanted, unopened []countedMessage) {
	for _, row := range rows {
		content := NotificationContent{
			Platform: kind.Platform, AppID: kind.AppID, ChannelID: kind.ChannelID,
			Title: row.Title, Conversation: row.Conversation, Body: row.Body,
		}
		message := countedMessage{row, foldedTexts(content)}
		switch {
		case row.WasOpened || slices.ContainsFunc(kept, message.holds):
			wanted = append(wanted, message)
		case !slices.ContainsFunc(rules, func(rule store.ListRulesForDeviceRow) bool { return s.covers(rule, content, message.texts) }):
			unopened = append(unopened, message)
		}
	}
	return wanted, unopened
}

func (m countedMessage) holds(wanted string) bool {
	return holds(m.texts, wanted)
}

func (m countedMessage) isGone() bool {
	return m.WasSwiped || m.WasTaken
}

func repeatedWords(wanted, unopened []countedMessage) []repeatedWord {
	candidates := candidatesOf(wanted, unopened)
	var found []repeatedWord
	for len(found) < wordsOfOneKind {
		var best candidate
		for _, one := range candidates {
			one.came = count(unopened, func(message countedMessage) bool { return message.isGone() && message.holds(one.folded) })
			if one.came >= oftenEnough && compareCandidates(one, best) < 0 {
				best = one
			}
		}
		if best.folded == "" {
			break
		}
		word := repeatedWord{written: best.written}
		var others []countedMessage
		for _, message := range unopened {
			if message.holds(best.folded) {
				word.messages = append(word.messages, message)
			} else {
				others = append(others, message)
			}
		}
		found, unopened = append(found, word), others
	}
	return found
}

func candidatesOf(wanted, unopened []countedMessage) []candidate {
	names := map[string]*candidate{}
	isOrdinary := map[string]bool{}
	for _, message := range unopened {
		if !message.isGone() {
			continue
		}
		seen := map[string]bool{}
		for position, text := range []string{message.Title, message.Conversation, message.Body} {
			for word := range strings.FieldsFuncSeq(text, endsWord) {
				word = strings.Trim(word, "-'’")
				key := folded(word)
				if !isName(word) {
					isOrdinary[key] = true
					continue
				}
				if names[key] == nil {
					names[key] = &candidate{written: word, folded: key}
				}
				names[key].inTitle = names[key].inTitle || position == 0
				if !seen[key] {
					seen[key] = true
					names[key].came++
				}
			}
		}
	}
	var candidates []candidate
	for key, name := range names {
		if name.came >= oftenEnough && !isOrdinary[key] && !slices.ContainsFunc(wanted, func(message countedMessage) bool { return message.holds(key) }) {
			candidates = append(candidates, *name)
		}
	}
	slices.SortFunc(candidates, compareCandidates)
	return candidates[:min(len(candidates), mostCandidates)]
}

func compareCandidates(a, b candidate) int {
	inTitle := func(one candidate) int {
		if one.inTitle {
			return 1
		}
		return 0
	}
	return cmp.Or(
		cmp.Compare(b.came, a.came),
		cmp.Compare(inTitle(b), inTitle(a)),
		cmp.Compare(len(b.folded), len(a.folded)),
		cmp.Compare(a.folded, b.folded),
	)
}

func endsWord(letter rune) bool {
	return !unicode.IsLetter(letter) && !unicode.IsMark(letter) && !strings.ContainsRune("-'’", letter)
}

func isName(word string) bool {
	first, _ := utf8.DecodeRuneInString(word)
	if unicode.IsUpper(first) || unicode.IsTitle(first) {
		return utf8.RuneCountInString(word) >= shortestName
	}
	return !unicode.IsLower(first) && utf8.RuneCountInString(word) >= shortestCaseless
}

func count(messages []countedMessage, matches func(countedMessage) bool) int {
	number := 0
	for _, message := range messages {
		if matches(message) {
			number++
		}
	}
	return number
}

func toUnopenedWord(kind store.ListUnopenedKindsRow, word repeatedWord) UnopenedKind {
	number := func(matches func(countedMessage) bool) int64 { return int64(count(word.messages, matches)) }
	kind.Came = int64(len(word.messages))
	kind.Rang = number(func(message countedMessage) bool { return message.Rang })
	kind.Swiped = number(func(message countedMessage) bool { return message.WasSwiped })
	kind.Taken = number(func(message countedMessage) bool { return message.WasTaken && !message.WasSwiped })
	newest := word.messages[0]
	made := toUnopened(kind, []store.ListTextsOfKindRow{{Title: newest.Title, Conversation: newest.Conversation, Body: newest.Body}})
	made.WithText = word.written
	return made
}

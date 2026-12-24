package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	summaryLimit = 16 << 10
	blankBraille = '\u2800'
)

var leadingFields = []string{"command", "file_path", "notebook_path", "path", "url", "query", "pattern"}

type field struct {
	name  string
	value string
}

func fieldsOf(input json.RawMessage) []field {
	decoder := json.NewDecoder(bytes.NewReader(input))
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return []field{{name: "input", value: string(input)}}
	}
	var fields []field
	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			break
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			break
		}
		fields = append(fields, field{name: fmt.Sprint(name), value: plain(value)})
	}
	slices.SortStableFunc(fields, func(a, b field) int { return rank(a.name) - rank(b.name) })
	return fields
}

func rank(name string) int {
	if index := slices.Index(leadingFields, name); index >= 0 {
		return index
	}
	return len(leadingFields)
}

func plain(value json.RawMessage) string {
	var text *string
	if json.Unmarshal(value, &text) == nil && text != nil {
		return *text
	}
	var compact bytes.Buffer
	if json.Compact(&compact, value) != nil {
		return string(value)
	}
	return compact.String()
}

func render(fields []field) string {
	rendered := make([]string, 0, len(fields))
	for _, field := range fields {
		name := strings.ReplaceAll(visible(field.name), "\n", " ")
		switch {
		case field.value == "":
			rendered = append(rendered, name+" is empty")
		case strings.TrimSpace(field.value) == "":
			rendered = append(rendered, name+" is blank: "+strconv.Quote(field.value))
		default:
			rendered = append(rendered, name+": "+strings.ReplaceAll(visible(field.value), "\n", "\n  "))
		}
	}
	return strings.Join(rendered, "\n")
}

func filled(fields ...field) []field {
	return slices.DeleteFunc(fields, func(field field) bool { return field.value == "" })
}

func summarize(fields []field) string {
	return shortened(render(fields), summaryLimit)
}

func shortened(text string, limit int) string {
	shown := cut(text, limit)
	if missing := utf8.RuneCountInString(text[len(shown):]); missing > 0 {
		return fmt.Sprintf("%d characters at the end of this request are not shown.\n%s", missing, shown)
	}
	return shown
}

func clipped(text string, limit int) string {
	shown := cut(text, limit)
	if missing := utf8.RuneCountInString(text[len(shown):]); missing > 0 {
		return fmt.Sprintf("%s\n… %d more characters", shown, missing)
	}
	return shown
}

func cut(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}

func visible(text string) string {
	var shown strings.Builder
	for _, character := range text {
		if isHidden(character) {
			fmt.Fprintf(&shown, `\u{%04X}`, character)
			continue
		}
		shown.WriteRune(character)
	}
	return shown.String()
}

func isHidden(character rune) bool {
	switch character {
	case '\n', '\t':
		return false
	case blankBraille:
		return true
	}
	return !unicode.IsPrint(character) || unicode.In(character, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

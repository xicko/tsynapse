package wording

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Text struct {
	in [len(tags)]string
}

func Say(english string, values ...any) Text {
	said := AsIs(fmt.Sprintf(english, values...))
	for spoken, catalog := range catalogs {
		if pattern, isTranslated := catalog[english]; isTranslated {
			said.in[spoken] = fill(pattern, Language(spoken), values)
		}
	}
	return said
}

func fill(pattern string, spoken Language, values []any) string {
	return fmt.Sprintf(pattern, valuesIn(spoken, values)...)
}

func AsIs(text string) Text {
	return Text{in: [len(tags)]string{English: text}}
}

func Join(texts []Text, separator string) Text {
	var joined Text
	for spoken := range tags {
		parts := make([]string, 0, len(texts))
		for _, text := range texts {
			parts = append(parts, text.In(Language(spoken)))
		}
		joined.in[spoken] = strings.Join(parts, separator)
	}
	return joined
}

func Listed(texts []Text) Text {
	last := len(texts) - 1
	if last < 1 {
		return Join(texts, "")
	}
	return Say("%s and %s", Join(texts[:last], ", "), texts[last])
}

func Counted[N int | int32 | int64](count N, one, many Text) Text {
	if count == 1 {
		return one
	}
	return many
}

func (t Text) In(spoken Language) string {
	if text := t.in[spoken]; text != "" {
		return text
	}
	return t.in[English]
}

func (t Text) String() string {
	return t.In(English)
}

func (t Text) IsEmpty() bool {
	return t.in[English] == ""
}

func (t Text) Changed(change func(spoken Language, text string) string) Text {
	var changed Text
	for spoken := range tags {
		changed.in[spoken] = change(Language(spoken), t.In(Language(spoken)))
	}
	return changed
}

func (t Text) MarshalJSON() ([]byte, error) {
	texts := map[string]string{}
	for spoken, text := range t.in {
		if text != "" {
			texts[tags[spoken].String()] = text
		}
	}
	return json.Marshal(texts)
}

func (t *Text) UnmarshalJSON(data []byte) error {
	var texts map[string]string
	if err := json.Unmarshal(data, &texts); err != nil {
		return err
	}
	*t = Text{}
	for spoken, tag := range tags {
		t.in[spoken] = texts[tag.String()]
	}
	return nil
}

func valuesIn(spoken Language, values []any) []any {
	filled := make([]any, 0, len(values))
	for _, value := range values {
		if text, isText := value.(Text); isText {
			value = text.In(spoken)
		}
		filled = append(filled, value)
	}
	return filled
}

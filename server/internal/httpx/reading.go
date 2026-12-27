package httpx

import (
	"reflect"
	"sync"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const writtenByUs = "translate"

type knowsItsWords interface {
	ToldIn(reader wording.Language) any
}

var kindsWithOurWords sync.Map

func ourWordsInTheLanguageOfTheReader(ctx huma.Context, _ string, value any) (any, error) {
	reader := wording.OfReader(ctx.Context())
	if value == nil || reader == wording.English || !hasOurWords(reflect.TypeOf(value)) {
		return value, nil
	}
	told := reflect.New(reflect.TypeOf(value)).Elem()
	told.Set(reflect.ValueOf(value))
	tell(told, reader)
	return told.Interface(), nil
}

func tell(told reflect.Value, reader wording.Language) {
	kind := told.Type()
	switch {
	case !hasOurWords(kind):
	case kind.Kind() == reflect.Pointer:
		if !told.IsNil() {
			copied := reflect.New(kind.Elem())
			copied.Elem().Set(told.Elem())
			tell(copied.Elem(), reader)
			told.Set(copied)
		}
	case kind.Kind() == reflect.Slice:
		if !told.IsNil() {
			copied := reflect.AppendSlice(reflect.MakeSlice(kind, 0, told.Len()), told)
			for index := range copied.Len() {
				tell(copied.Index(index), reader)
			}
			told.Set(copied)
		}
	case !toldByItself(told, reader):
		for index := range kind.NumField() {
			if isOurs(kind.Field(index)) {
				translate(told.Field(index), reader)
			} else if isRead(kind.Field(index)) {
				tell(told.Field(index), reader)
			}
		}
	}
}

func toldByItself(told reflect.Value, reader wording.Language) bool {
	if !told.CanSet() {
		return false
	}
	chooses, isChoosing := reflect.TypeAssert[knowsItsWords](told)
	if !isChoosing {
		return false
	}
	chosen := reflect.ValueOf(chooses.ToldIn(reader))
	if chosen.Type() != told.Type() {
		return false
	}
	told.Set(chosen)
	return true
}

func translate(words reflect.Value, reader wording.Language) {
	switch {
	case words.Kind() != reflect.Pointer:
		words.SetString(wording.Known(words.String()).In(reader))
	case !words.IsNil():
		copied := reflect.New(words.Type().Elem())
		copied.Elem().SetString(wording.Known(words.Elem().String()).In(reader))
		words.Set(copied)
	}
}

func isOurs(field reflect.StructField) bool {
	return field.Tag.Get(writtenByUs) == "yes"
}

func isRead(field reflect.StructField) bool {
	return field.IsExported() || field.Anonymous && field.Type.Kind() == reflect.Struct
}

func hasOurWords(kind reflect.Type) bool {
	if known, isKnown := kindsWithOurWords.Load(kind); isKnown {
		return known == true
	}
	has := looksForOurWords(kind, map[reflect.Type]bool{})
	kindsWithOurWords.Store(kind, has)
	return has
}

func looksForOurWords(kind reflect.Type, seen map[reflect.Type]bool) bool {
	if seen[kind] {
		return false
	}
	seen[kind] = true
	if kind.Kind() == reflect.Pointer || kind.Kind() == reflect.Slice {
		return looksForOurWords(kind.Elem(), seen)
	}
	if kind.Kind() != reflect.Struct {
		return false
	}
	if kind.Implements(reflect.TypeFor[knowsItsWords]()) {
		return true
	}
	for field := range kind.Fields() {
		if isOurs(field) || isRead(field) && looksForOurWords(field.Type, seen) {
			return true
		}
	}
	return false
}

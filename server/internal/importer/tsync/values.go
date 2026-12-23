package tsync

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	longestID    = 200
	earliestMS   = 1e11
	earliestYear = 1
	latestYear   = 9999
)

var zonelessLayouts = []string{
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04",
	"2006-01-02 15:04",
	"2006/1/2 15:04:05",
}

var dayLayouts = []string{"2006-1-2", "2006/1/2", "20060102"}

type Document struct {
	raw bson.Raw
}

func (d Document) value(path ...string) (bson.RawValue, bool) {
	value, err := d.raw.LookupErr(path...)
	if err != nil || value.Type == bson.TypeNull || value.Type == bson.TypeUndefined {
		return bson.RawValue{}, false
	}
	return value, value.Validate() == nil
}

func (d Document) id() string {
	value, found := d.value("_id")
	if !found {
		digest := sha256.Sum256(d.raw)
		return hex.EncodeToString(digest[:])
	}
	return identifier(value)
}

func (d Document) reference(path ...string) string {
	value, found := d.value(path...)
	if !found {
		return ""
	}
	return identifier(value)
}

func (d Document) sender() string {
	if strings.TrimSpace(d.text("tailscaleId")) == "" && d.isText("tailscaleId") {
		return ""
	}
	return d.reference("tailscaleId")
}

func (d Document) isText(path ...string) bool {
	value, found := d.value(path...)
	return found && value.Type == bson.TypeString
}

func (d Document) text(path ...string) string {
	value, found := d.value(path...)
	if !found {
		return ""
	}
	text, _ := value.StringValueOK()
	return text
}

func (d Document) truth(path ...string) *bool {
	value, found := d.value(path...)
	if !found {
		return nil
	}
	if truth, valid := value.BooleanOK(); valid {
		return &truth
	}
	return nil
}

func (d Document) number(path ...string) *int64 {
	value, found := d.value(path...)
	if !found {
		return nil
	}
	if number, valid := wholeNumber(value); valid {
		return &number
	}
	return nil
}

func (d Document) moment(zone *time.Location, path ...string) *time.Time {
	value, found := d.value(path...)
	if !found {
		return nil
	}
	moment, valid := momentIn(value, zone)
	moment = moment.UTC()
	if !valid || !hasUsualYear(moment) {
		return nil
	}
	return &moment
}

func hasUsualYear(moment time.Time) bool {
	return moment.Year() >= earliestYear && moment.Year() <= latestYear
}

func (d Document) day(zone *time.Location, path ...string) string {
	moment := d.moment(zone, path...)
	if moment == nil {
		return ""
	}
	if day, err := parseIn(strings.TrimSpace(d.text(path...)), time.UTC, dayLayouts); err == nil {
		return day.Format(time.DateOnly)
	}
	local := moment.In(zone)
	if !hasUsualYear(local) {
		return ""
	}
	return local.Format(time.DateOnly)
}

func (d Document) createdAt(zone *time.Location) *time.Time {
	if created := d.moment(zone, "createdAt"); created != nil {
		return created
	}
	value, found := d.value("_id")
	if !found {
		return nil
	}
	id, valid := value.ObjectIDOK()
	if !valid {
		return nil
	}
	created := id.Timestamp().UTC()
	return &created
}

func identifier(value bson.RawValue) string {
	text, plain := value.StringValueOK()
	if id, valid := value.ObjectIDOK(); valid {
		text, plain = id.Hex(), true
	}
	if number, valid := wholeNumber(value); valid && !plain {
		text, plain = strconv.FormatInt(number, 10), true
	}
	if plain && text != "" && len(text) <= longestID && isPrintable(text) {
		return text
	}
	digest := sha256.Sum256(append([]byte{byte(value.Type)}, value.Value...))
	return hex.EncodeToString(digest[:])
}

func isPrintable(text string) bool {
	return !strings.ContainsFunc(text, func(letter rune) bool {
		return letter == '\uFFFD' || !strconv.IsPrint(letter)
	})
}

func wholeNumber(value bson.RawValue) (int64, bool) {
	if number, valid := value.AsInt64OK(); valid && value.Type != bson.TypeDouble {
		return number, true
	}
	number, valid := value.DoubleOK()
	if text, isText := value.StringValueOK(); isText {
		if whole, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64); err == nil {
			return whole, true
		}
	}
	if !valid || number != math.Trunc(number) || math.Abs(number) >= 1<<53 {
		return 0, false
	}
	return int64(number), true
}

func momentIn(value bson.RawValue, zone *time.Location) (time.Time, bool) {
	if moment, valid := value.TimeOK(); valid {
		return moment, true
	}
	if text, valid := value.StringValueOK(); valid {
		text = strings.TrimSpace(text)
		if moment, err := time.Parse(time.RFC3339Nano, text); err == nil {
			return moment, true
		}
		if moment, err := parseIn(text, zone, slices.Concat(zonelessLayouts, dayLayouts)); err == nil {
			return moment, true
		}
	}
	number, valid := wholeNumber(value)
	return time.UnixMilli(number), valid && number >= earliestMS
}

func parseIn(text string, zone *time.Location, layouts []string) (moment time.Time, err error) {
	for _, layout := range layouts {
		if moment, err = time.ParseInLocation(layout, text, zone); err == nil {
			return moment, nil
		}
	}
	return time.Time{}, err
}

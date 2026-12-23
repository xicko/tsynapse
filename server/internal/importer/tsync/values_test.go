package tsync

import (
	"math"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func document(t *testing.T, content any) Document {
	t.Helper()
	raw, err := bson.Marshal(content)
	if err != nil {
		t.Fatal(err)
	}
	return Document{raw: raw}
}

func TestNumbers(t *testing.T) {
	for name, given := range map[string]struct {
		value any
		want  int64
		valid bool
	}{
		"a small number":        {int32(5555), 5555, true},
		"a large number":        {int64(1) << 40, 1 << 40, true},
		"a number as a double":  {5555.0, 5555, true},
		"a number as text":      {" 5555 ", 5555, true},
		"a fraction":            {5555.5, 0, false},
		"not a number at all":   {math.NaN(), 0, false},
		"endless":               {math.Inf(1), 0, false},
		"a double out of range": {1e300, 0, false},
		"words":                 {"adb", 0, false},
		"a truth":               {true, 0, false},
		"nothing":               {nil, 0, false},
		"a document":            {bson.M{"port": 1}, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			number := document(t, bson.M{"a": bson.M{"b": given.value}}).number("a", "b")
			if (number != nil) != given.valid || number != nil && *number != given.want {
				t.Fatalf("number() = %v, want %d, %t", number, given.want, given.valid)
			}
		})
	}
	if document(t, bson.M{"a": "text"}).number("a", "b") != nil {
		t.Fatal("a field inside a text was found")
	}
}

func TestMoments(t *testing.T) {
	zone := time.FixedZone("east", 8*60*60)
	want := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	for name, given := range map[string]struct {
		value any
		want  time.Time
	}{
		"a date":              {bson.NewDateTimeFromTime(want), want},
		"milliseconds":        {want.UnixMilli(), want},
		"long ago":            {"1931/05/02", time.Date(1931, 5, 1, 16, 0, 0, 0, time.UTC)},
		"a double":            {float64(want.UnixMilli()), want},
		"text with a zone":    {"2026-03-04T06:06:07+01:00", want},
		"text without a zone": {"2026-03-04T13:06:07", want},
		"with a space":        {"2026-03-04 13:06:07", want},
		"only a day":          {"2026/03/05", time.Date(2026, 3, 4, 16, 0, 0, 0, time.UTC)},
	} {
		t.Run(name, func(t *testing.T) {
			got := document(t, bson.M{"at": given.value}).moment(zone, "at")
			if got == nil || !got.Equal(given.want) || got.Location() != time.UTC {
				t.Fatalf("moment() = %v, want %v", got, given.want)
			}
		})
	}
	for name, value := range map[string]any{
		"seconds":               want.Unix(),
		"the far future":        bson.DateTime(math.MaxInt64),
		"the far past":          bson.DateTime(math.MinInt64),
		"words":                 "yesterday",
		"an empty text":         "",
		"a list":                bson.A{want},
		"nothing":               nil,
		"a negative time":       int64(-1),
		"the year 10000 in UTC": "9999-12-31T23:59:59-05:00",
		"the year 0 in UTC":     "0001-01-01T00:00:00+05:00",
	} {
		t.Run(name, func(t *testing.T) {
			if got := document(t, bson.M{"at": value}).moment(zone, "at"); got != nil {
				t.Fatalf("moment() = %v, want nothing", got)
			}
		})
	}
}

func TestTheZoneOfThisComputerDoesNotMatter(t *testing.T) {
	own := time.Local
	defer func() { time.Local = own }()
	const last, first = 253402300799999, -62135596800000
	for _, hours := range []int{-11, 0, 13} {
		time.Local = time.FixedZone("here", hours*60*60)
		for value, valid := range map[any]bool{
			int64(last): true, int64(last + 1): false, int64(last + 1000): false,
			bson.DateTime(last): true, bson.DateTime(last + 1000): false, bson.DateTime(first): true, bson.DateTime(first - 1000): false,
		} {
			if got := document(t, bson.M{"at": value}).moment(time.UTC, "at"); (got != nil) != valid {
				t.Errorf("%d hours from UTC, moment(%v) = %v, want a time: %t", hours, value, got, valid)
			}
		}
	}
}

func TestDays(t *testing.T) {
	east, west := time.FixedZone("east", 8*60*60), time.FixedZone("west", -8*60*60)
	evening := time.Date(9999, 12, 31, 20, 0, 0, 0, time.UTC)
	for name, given := range map[string]struct {
		value any
		zone  *time.Location
		want  string
	}{
		"a day":                      {"2026/3/4", east, "2026-03-04"},
		"a time that is a day later": {bson.NewDateTimeFromTime(time.Date(2026, 3, 4, 20, 0, 0, 0, time.UTC)), east, "2026-03-05"},
		"the last day":               {bson.NewDateTimeFromTime(evening), west, "9999-12-31"},
		"a day after the last one":   {bson.NewDateTimeFromTime(evening), east, ""},
		"words":                      {"soon", east, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := document(t, bson.M{"at": given.value}).day(given.zone, "at"); got != given.want {
				t.Fatalf("day() = %q, want %q", got, given.want)
			}
		})
	}
}

func TestIdentifiers(t *testing.T) {
	id := bson.NewObjectID()
	for name, given := range map[string]struct {
		value any
		want  string
	}{
		"an object id": {id, id.Hex()},
		"a text":       {"123456", "123456"},
		"a number":     {int64(123456), "123456"},
		"a double":     {123456.0, "123456"},
	} {
		if got := document(t, bson.M{"_id": given.value}).id(); got != given.want {
			t.Errorf("%s: id() = %q, want %q", name, got, given.want)
		}
	}
	seen := map[string]bool{}
	for name, value := range map[string]any{
		"a control character": "a\x1b[31mb",
		"a very long text":    strings.Repeat("a", longestID+1),
		"another long text":   strings.Repeat("a", longestID+2),
		"an empty text":       "",
		"a document":          bson.M{"a": 1},
	} {
		got := document(t, bson.M{"_id": value}).id()
		if len(got) != 64 || seen[got] || !isPrintable(got) {
			t.Errorf("%s: id() = %q", name, got)
		}
		seen[got] = true
	}
	if document(t, bson.M{"name": "x"}).id() == document(t, bson.M{"name": "y"}).id() {
		t.Error("two documents without an id share one")
	}
	for _, nobody := range []any{nil, "", " "} {
		if sender := document(t, bson.M{"tailscaleId": nobody}).DeviceID(); sender != "" {
			t.Errorf("%#v was taken for the device %s", nobody, sender)
		}
	}
	if document(t, bson.M{"tailscaleId": nil}).BlockRule(time.UTC).DeviceID != "" {
		t.Error("a rule for every device was tied to one")
	}
	if document(t, bson.M{"tailscaleId": ""}).BlockRule(time.UTC).DeviceID == "" {
		t.Error("a rule that matched no device in tsync now matches all of them")
	}
}

func TestRecordsOfWrongTypesDoNotStopAnything(t *testing.T) {
	odd := []any{nil, "text", int32(7), 1.5, true, bson.A{1, "a", nil}, bson.M{"x": 1}, bson.NewObjectID(), bson.Binary{Data: []byte{1}}}
	fields := []string{
		"alert", "wol", "batterySync", "androidConfig", "windowsConfig", "type", "tailscaleId", "text", "packageIdentifier",
		"name", "cronExpression", "data", "isActive", "storedIn", "path", "supabaseBucket", "sizeBytes", "mimetype", "sha256",
		"expiresAt", "createdAt", "android", "timestamp",
	}
	for _, value := range odd {
		content := bson.M{"_id": value}
		for _, field := range fields {
			content[field] = value
		}
		record := document(t, content)
		record.OldSettings()
		record.DeviceConfig()
		record.BlockRule(time.UTC)
		record.Job(time.UTC)
		record.File(time.UTC)
		record.Notification(time.UTC)
	}
	cut := document(t, bson.M{"_id": "x", "name": "name", "createdAt": time.Now()})
	cut.raw = cut.raw[:len(cut.raw)-6]
	cut.Job(time.UTC)
	cut.File(time.UTC)
	Document{}.Notification(time.UTC)
}

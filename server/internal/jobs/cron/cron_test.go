package cron

import (
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestParseRejects(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		expression string
		reason     string
	}{
		"nothing":               {"", "expected 5 fields, found 0"},
		"four fields":           {"0 9 * *", "expected 5 fields, found 4"},
		"a seconds field":       {"*/10 * * * * *", "expected 5 fields, found 6"},
		"a macro":               {"@annually", "expected 5 fields"},
		"a time zone prefix":    {"TZ=UTC 0 9 * * *", "expected 5 fields"},
		"a zone as a field":     {"TZ=UTC 9 * * *", "minute"},
		"a large minute":        {"60 * * * *", `minute: "60" is not a value from 0 to 59`},
		"a large hour":          {"0 24 * * *", `hour: "24" is not a value from 0 to 23`},
		"day zero":              {"0 0 0 * *", `day of month: "0" is not a value from 1 to 31`},
		"month thirteen":        {"0 0 1 13 *", `month: "13" is not a value from 1 to 12`},
		"weekday eight":         {"0 0 * * 8", `day of week: "8" is not a value from 0 to 7`},
		"an unknown name":       {"0 0 * foo *", `month: "foo"`},
		"a name in a number":    {"mon 0 * * *", `minute: "mon"`},
		"a negative value":      {"-5 * * * *", `minute: ""`},
		"a signed value":        {"+5 * * * *", `minute: "+5"`},
		"an empty list item":    {"0,,5 * * * *", `minute: ""`},
		"a backwards range":     {"0 22-6 * * *", "hour: the range 22-6 is backwards"},
		"an open range":         {"0 9- * * *", `hour: ""`},
		"a double range":        {"0 1-2-3 * * *", `hour: "2-3"`},
		"a zero step":           {"*/0 * * * *", `minute: "0" is not a step from 1 to 60`},
		"a step past the field": {"*/90 * * * *", `minute: "90" is not a step from 1 to 60`},
		"a step without a span": {"5/10 * * * *", "minute: a step needs * or a range"},
		"a double step":         {"*/5/5 * * * *", `minute: "5/5" is not a step`},
		"a huge number":         {"99999999999999999999 * * * *", "minute"},
		"a question mark":       {"0 0 ? * *", `day of month: "?"`},
		"30 February":           {"0 0 30 2 *", "no date ever matches"},
		"31 in short months":    {"0 0 31 4,6,9,11 *", "no date ever matches"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(testCase.expression)
			if err == nil || !strings.Contains(err.Error(), testCase.reason) {
				t.Fatalf("Parse(%q) error = %v, want %q", testCase.expression, err, testCase.reason)
			}
		})
	}
}

func TestNext(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		expression string
		zone       string
		after      string
		want       []string
	}{
		"every minute": {
			"* * * * *", "UTC", "2026-01-01T00:00:59Z",
			[]string{"2026-01-01T00:01:00Z", "2026-01-01T00:02:00Z"},
		},
		"strictly after": {
			"0 9 * * *", "UTC", "2026-01-01T09:00:00Z", []string{"2026-01-02T09:00:00Z"},
		},
		"a moment before": {
			"0 9 * * *", "UTC", "2026-01-01T08:59:59.999Z", []string{"2026-01-01T09:00:00Z"},
		},
		"a list, a range and a step": {
			"0,30 9-17/4 * * *", "UTC", "2026-01-01T09:15:00Z",
			[]string{
				"2026-01-01T09:30:00Z", "2026-01-01T13:00:00Z", "2026-01-01T13:30:00Z",
				"2026-01-01T17:00:00Z", "2026-01-01T17:30:00Z", "2026-01-02T09:00:00Z",
			},
		},
		"weekdays by name": {
			"0 9 * * MON-fri", "UTC", "2026-01-02T10:00:00Z", []string{"2026-01-05T09:00:00Z"},
		},
		"months by name": {
			"0 0 1 Mar *", "UTC", "2026-01-02T10:00:00Z", []string{"2026-03-01T00:00:00Z"},
		},
		"sunday as zero": {
			"0 0 * * 0", "UTC", "2026-01-01T00:00:00Z", []string{"2026-01-04T00:00:00Z", "2026-01-11T00:00:00Z"},
		},
		"sunday as seven": {
			"0 0 * * 5-7", "UTC", "2026-01-01T00:00:00Z",
			[]string{"2026-01-02T00:00:00Z", "2026-01-03T00:00:00Z", "2026-01-04T00:00:00Z", "2026-01-09T00:00:00Z"},
		},
		"a date or a weekday": {
			"0 0 13 * 5", "UTC", "2026-01-08T00:00:00Z",
			[]string{"2026-01-09T00:00:00Z", "2026-01-13T00:00:00Z", "2026-01-16T00:00:00Z"},
		},
		"a stepped date and a weekday": {
			"0 0 */2 * 1", "UTC", "2026-01-01T00:00:00Z", []string{"2026-01-05T00:00:00Z", "2026-01-19T00:00:00Z"},
		},
		"the 31st skips short months": {
			"0 0 31 * *", "UTC", "2026-01-31T00:00:00Z", []string{"2026-03-31T00:00:00Z", "2026-05-31T00:00:00Z"},
		},
		"29 February": {
			"0 0 29 2 *", "UTC", "2026-01-01T00:00:00Z", []string{"2028-02-29T00:00:00Z", "2032-02-29T00:00:00Z"},
		},
		"29 February across 2100": {
			"0 0 29 2 *", "UTC", "2096-03-01T00:00:00Z", []string{"2104-02-29T00:00:00Z"},
		},
		"a year ends": {
			"59 23 31 12 *", "UTC", "2026-12-31T23:59:00Z", []string{"2027-12-31T23:59:00Z"},
		},
		"a zone east of UTC": {
			"0 9 * * *", "Asia/Tokyo", "2026-01-01T00:00:00Z", []string{"2026-01-02T00:00:00Z"},
		},
		"the date is the zone's date": {
			"0 1 1 * *", "Asia/Tokyo", "2026-01-15T00:00:00Z", []string{"2026-01-31T16:00:00Z"},
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			wantRuns(t, testCase.expression, testCase.zone, testCase.after, testCase.want)
		})
	}
}

func TestNextAcrossDaylightSaving(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		expression string
		zone       string
		after      string
		want       []string
	}{
		"the wall clock time stays when the offset changes": {
			"0 9 * * *", "America/New_York", "2026-03-07T00:00:00Z",
			[]string{"2026-03-07T14:00:00Z", "2026-03-08T13:00:00Z", "2026-03-09T13:00:00Z"},
		},
		"a skipped time runs when the clock jumps": {
			"30 2 * * *", "America/New_York", "2026-03-07T00:00:00Z",
			[]string{"2026-03-07T07:30:00Z", "2026-03-08T07:00:00Z", "2026-03-09T06:30:00Z"},
		},
		"several skipped times run once": {
			"*/10 2 * * *", "America/New_York", "2026-03-08T00:00:00Z",
			[]string{"2026-03-08T07:00:00Z", "2026-03-09T06:00:00Z"},
		},
		"a skipped time joins the run after the jump": {
			"0 2,3 * * *", "America/New_York", "2026-03-08T00:00:00Z",
			[]string{"2026-03-08T07:00:00Z", "2026-03-09T06:00:00Z"},
		},
		"a repeated time runs once, the first time": {
			"30 1 * * *", "America/New_York", "2026-10-31T12:00:00Z",
			[]string{"2026-11-01T05:30:00Z", "2026-11-02T06:30:00Z"},
		},
		"asked inside the repeated hour": {
			"30 1 * * *", "America/New_York", "2026-11-01T06:10:00Z", []string{"2026-11-02T06:30:00Z"},
		},
		"every hour follows real time when the clock jumps": {
			"30 * * * *", "America/New_York", "2026-03-08T06:00:00Z",
			[]string{"2026-03-08T06:30:00Z", "2026-03-08T07:30:00Z", "2026-03-08T08:30:00Z"},
		},
		"every hour runs in both repeated hours": {
			"30 * * * *", "America/New_York", "2026-11-01T05:00:00Z",
			[]string{"2026-11-01T05:30:00Z", "2026-11-01T06:30:00Z", "2026-11-01T07:30:00Z"},
		},
		"every minute never pauses": {
			"* * * * *", "America/New_York", "2026-11-01T05:58:00Z",
			[]string{"2026-11-01T05:59:00Z", "2026-11-01T06:00:00Z", "2026-11-01T06:01:00Z"},
		},
		"a skipped midnight": {
			"0 0 * * *", "Africa/Cairo", "2026-04-23T12:00:00Z",
			[]string{"2026-04-23T22:00:00Z", "2026-04-24T21:00:00Z"},
		},
		"a repeated midnight": {
			"0 0 * * *", "America/Havana", "2024-11-02T12:00:00Z",
			[]string{"2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z"},
		},
		"a half hour shift forward": {
			"15 2 * * *", "Australia/Lord_Howe", "2026-10-03T00:00:00Z",
			[]string{"2026-10-03T15:30:00Z", "2026-10-04T15:15:00Z"},
		},
		"a half hour shift back": {
			"45 1 * * *", "Australia/Lord_Howe", "2026-04-04T00:00:00Z",
			[]string{"2026-04-04T14:45:00Z", "2026-04-05T15:15:00Z"},
		},
		"a skipped day": {
			"0 9 30 12 *", "Pacific/Apia", "2011-01-01T00:00:00Z",
			[]string{"2011-12-30T10:00:00Z", "2012-12-29T19:00:00Z"},
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			wantRuns(t, testCase.expression, testCase.zone, testCase.after, testCase.want)
		})
	}
}

func TestNextMatchesAMinuteByMinuteWalk(t *testing.T) {
	t.Parallel()
	zones := []string{"UTC", "America/New_York", "Europe/London", "Australia/Lord_Howe", "America/Havana", "Africa/Cairo", "America/St_Johns"}
	expressions := []string{
		"*/7 * * * *", "0 */3 * * *", "30 1 * * *", "*/20 1-3 * * *", "0 0 * * *", "15 2 1-14 3,4,10,11 0", "59 23 * * 6", "0 2,3 * * *",
	}
	for _, zone := range zones {
		for _, expression := range expressions {
			t.Run(zone+" "+expression, func(t *testing.T) {
				t.Parallel()
				schedule, location := load(t, expression, zone)
				for _, start := range []time.Time{
					time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2024, time.October, 1, 0, 0, 0, 0, time.UTC),
				} {
					end := start.AddDate(0, 2, 0)
					want := walk(schedule, location, start, end)
					moment := start
					for index, expected := range want {
						if moment = schedule.Next(moment, location); !moment.Equal(expected) {
							t.Fatalf("run %d = %s, want %s", index, moment.UTC(), expected)
						}
					}
				}
			})
		}
	}
}

func walk(schedule Schedule, location *time.Location, start, end time.Time) []time.Time {
	matches := func(wall time.Time) bool {
		return schedule.minutes.has(wall.Minute()) && schedule.hours.has(wall.Hour()) &&
			schedule.months.has(int(wall.Month())) && schedule.matchesDay(wall)
	}
	wallClock := func(moment time.Time) time.Time {
		local := moment.In(location)
		return time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), 0, 0, time.UTC)
	}
	var runs []time.Time
	latest := wallClock(start)
	for moment := start.Add(time.Minute); moment.Before(end); moment = moment.Add(time.Minute) {
		wall := wallClock(moment)
		due := matches(wall)
		if !schedule.everyHour {
			due = due && wall.After(latest)
			for skipped := latest.Add(time.Minute); skipped.Before(wall); skipped = skipped.Add(time.Minute) {
				due = due || matches(skipped)
			}
		}
		if due {
			runs = append(runs, moment)
		}
		if wall.After(latest) {
			latest = wall
		}
	}
	return runs
}

func load(t *testing.T, expression, zone string) (Schedule, *time.Location) {
	t.Helper()
	schedule, err := Parse(expression)
	if err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	return schedule, location
}

func wantRuns(t *testing.T, expression, zone, after string, want []string) {
	t.Helper()
	schedule, location := load(t, expression, zone)
	moment, err := time.Parse(time.RFC3339, after)
	if err != nil {
		t.Fatal(err)
	}
	for index, expected := range want {
		moment = schedule.Next(moment, location)
		if got := moment.UTC().Format(time.RFC3339); got != expected {
			t.Fatalf("run %d = %s, want %s", index, got, expected)
		}
	}
}

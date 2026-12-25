package importer

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/jobs/cron"
)

func TestSchedules(t *testing.T) {
	t.Parallel()
	for given, want := range map[string]schedule{
		"0 9 * * *":                    {"0 9 * * *", false},
		"  0   9 * *  1-5 ":            {"0 9 * * 1-5", false},
		"0 0 9 * * *":                  {"0 9 * * *", false},
		"30 0 9 * * *":                 {"0 9 * * *", true},
		"*/10 * * * * *":               {"* * * * *", true},
		"0 */5 * * * *":                {"*/5 * * * *", false},
		"5/10 * * * *":                 {"5-59/10 * * * *", false},
		"50/20 * * * *":                {"50 * * * *", false},
		"*/90 * * * *":                 {"0 * * * *", false},
		"@daily":                       {"0 0 * * *", false},
		"@Weekdays":                    {"0 0 * * 1-5", false},
		"@weekends":                    {"0 0 * * 0,6", false},
		"@secondly":                    {"* * * * *", true},
		"0 9 * Jan-Mar MON":            {"0 9 * 1-3 1", false},
		"0 9 1-31 * 1":                 {"0 9 * * 1", false},
		"0 9 13 * 0-6":                 {"0 9 13 * *", false},
		"0 9 */2 * 1":                  {"0 9 1-31/2 * 1", false},
		"0 9 */2 * *":                  {"0 9 */2 * *", false},
		"0 9 * * 5-7":                  {"0 9 * * 5-7", false},
		"0,15,30,45 0-23 * *":          {},
		"60 * * * *":                   {},
		"0 9 * * mun":                  {},
		"0 9 * * monday":               {},
		"5-1 * * * *":                  {},
		"*/0 * * * *":                  {},
		"* * * * * * *":                {},
		"1* * * * *":                   {},
		"* * 0 * *":                    {},
		"-1 * * * *":                   {},
		"99999999999999999999 * * * *": {},
		"":                             {},
		"@now":                         {},
	} {
		got, err := convertSchedule(given)
		if got != want || (err == nil) != (want.text != "") {
			t.Errorf("convertSchedule(%q) = %v, %v, want %v", given, got, err, want)
		}
		if err != nil {
			continue
		}
		if _, err := cron.Parse(got.text); err != nil {
			t.Errorf("tsynapse refuses %q: %v", got.text, err)
		}
	}
	long := "0"
	for minute := 2; minute < 60; minute += 3 {
		long += "," + strconv.Itoa(minute) + "," + strconv.Itoa(minute+1)
	}
	if _, err := convertSchedule(long + " 0,2,3,5,7,11,13 1,4,6,9 1,2,5 2"); err == nil {
		t.Error("a schedule that the API of tsynapse refuses was accepted")
	}
}

func TestSchedulesKeepTheirTimes(t *testing.T) {
	t.Parallel()
	const seed = 23
	random := rand.New(rand.NewPCG(seed, seed))
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	checked := 0
	for range 3000 {
		expression := randomSchedule(random)
		runsOn, runsAt, valid := oldMatcher(t, expression)
		converted, err := convertSchedule(expression)
		if (err == nil) != valid {
			t.Fatalf("convertSchedule(%q) = %v, tsync says %t", expression, err, valid)
		}
		if err != nil {
			continue
		}
		parsed, err := cron.Parse(converted.text)
		if err != nil {
			if !strings.Contains(err.Error(), "no date ever matches") {
				t.Fatalf("%q became %q: %v", expression, converted.text, err)
			}
			continue
		}
		checked++
		after := start.Add(time.Duration(random.IntN(365*24*60)) * time.Minute)
		got := parsed.Next(after, time.UTC)
		want := after.Add(time.Minute)
		for want.Before(got) {
			if !runsOn(want) {
				want = time.Date(want.Year(), want.Month(), want.Day()+1, 0, 0, 0, 0, time.UTC)
				continue
			}
			if runsAt(want) {
				break
			}
			want = want.Add(time.Minute)
		}
		if !got.Equal(want) || !runsOn(got) || !runsAt(got) {
			t.Fatalf("%q became %q and runs at %v, tsync ran at %v", expression, converted.text, got, want)
		}
	}
	if checked < 500 {
		t.Fatalf("only %d schedules were compared", checked)
	}
}

func randomSchedule(random *rand.Rand) string {
	fields := []string{"0"}
	for _, limits := range scheduleSpans[1:] {
		if random.IntN(3) == 0 {
			fields = append(fields, "*")
			continue
		}
		items := []string{}
		for range 1 + random.IntN(2) {
			first := limits.low + random.IntN(limits.high-limits.low+1)
			item := strconv.Itoa(first)
			switch random.IntN(5) {
			case 0:
				item = "*/" + strconv.Itoa(1+random.IntN(limits.high+5))
			case 1:
				item += "/" + strconv.Itoa(1+random.IntN(limits.high+5))
			case 2:
				item += "-" + strconv.Itoa(first+random.IntN(limits.high-first+1))
			case 3:
				item = strconv.Itoa(limits.low) + "-" + strconv.Itoa(limits.high) + "/" + strconv.Itoa(random.IntN(4))
			}
			items = append(items, item)
		}
		fields = append(fields, strings.Join(items, ","))
	}
	return strings.Join(fields, " ")
}

func oldMatcher(t *testing.T, expression string) (runsOn, runsAt func(time.Time) bool, valid bool) {
	t.Helper()
	fields := strings.Fields(expression)
	sets := make([][]bool, len(fields))
	for index, field := range fields {
		low, high := scheduleSpans[index].low, scheduleSpans[index].high
		sets[index] = make([]bool, high+1)
		for _, item := range strings.Split(strings.ReplaceAll(field, "*", strconv.Itoa(low)+"-"+strconv.Itoa(high)), ",") {
			bounds, step, stepped := strings.Cut(item, "/")
			from, to, ranged := strings.Cut(bounds, "-")
			first, last, every := number(t, from), number(t, from), 1
			if ranged {
				last = number(t, to)
			}
			if stepped {
				every = number(t, step)
				if !ranged {
					last = high
				}
			}
			if every == 0 {
				return nil, nil, false
			}
			for value := low; value <= high; value++ {
				if value >= first && value <= last && (value-first)%every == 0 {
					sets[index][value] = true
				}
			}
		}
	}
	week := sets[weekdayField]
	week[0] = week[0] || week[7]
	everyDay := !slices.Contains(sets[dayField][1:], false)
	everyWeekday := !slices.Contains(week[:7], false)
	runsOn = func(at time.Time) bool {
		day, weekday := sets[dayField][at.Day()], week[at.Weekday()]
		runs := day && weekday
		if !everyDay && !everyWeekday {
			runs = day || weekday
		}
		return runs && sets[4][int(at.Month())]
	}
	runsAt = func(at time.Time) bool { return sets[1][at.Minute()] && sets[2][at.Hour()] }
	return runsOn, runsAt, true
}

func number(t *testing.T, text string) int {
	t.Helper()
	value, err := strconv.Atoi(text)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

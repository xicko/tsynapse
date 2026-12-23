package importer

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	longestSchedule = 100
	fieldsOfTsync   = 6
	dayField        = 3
	weekdayField    = 5
	sunday          = 7
)

type span struct {
	low, high int
}

var (
	errSchedule = errors.New("its schedule cannot be read")

	schedulePresets = map[string]string{
		"@yearly": "0 0 0 1 1 *", "@monthly": "0 0 0 1 * *", "@weekly": "0 0 0 * * 0", "@daily": "0 0 0 * * *",
		"@hourly": "0 0 * * * *", "@minutely": "0 * * * * *", "@secondly": "* * * * * *",
		"@weekdays": "0 0 0 * * 1-5", "@weekends": "0 0 0 * * 0,6",
	}
	scheduleNames = map[string]int{
		"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6, "jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
		"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
	}
	scheduleSpans = [fieldsOfTsync]span{{0, 59}, {0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}

	nameInSchedule  = regexp.MustCompile(`[a-z]{1,3}`)
	rangeOfSchedule = regexp.MustCompile(`^(\d+)(?:-(\d+))?(?:/(\d+))?$`)
)

type schedule struct {
	text       string
	hasSeconds bool
}

func convertSchedule(expression string) (schedule, error) {
	source := strings.ToLower(strings.TrimSpace(expression))
	if preset, known := schedulePresets[source]; known {
		source = preset
	}
	unknown := false
	source = nameInSchedule.ReplaceAllStringFunc(source, func(name string) string {
		number, known := scheduleNames[name]
		unknown = unknown || !known
		return strconv.Itoa(number)
	})
	fields := strings.Fields(source)
	if len(fields) == fieldsOfTsync-1 {
		fields = append([]string{"0"}, fields...)
	}
	if unknown || len(fields) != fieldsOfTsync {
		return schedule{}, errSchedule
	}
	values := [fieldsOfTsync][]int{}
	for index, field := range fields {
		found, err := valuesOf(field, scheduleSpans[index])
		if err != nil {
			return schedule{}, err
		}
		values[index] = found
	}
	bothDays := !isEvery(values[dayField], scheduleSpans[dayField]) && !isEvery(values[weekdayField], scheduleSpans[weekdayField])
	converted := make([]string, 0, fieldsOfTsync-1)
	for index := 1; index < fieldsOfTsync; index++ {
		isDay := index == dayField || index == weekdayField
		converted = append(converted, writeField(fields[index], values[index], scheduleSpans[index], bothDays && isDay))
	}
	text := strings.Join(converted, " ")
	if len(text) > longestSchedule {
		return schedule{}, errors.New("its schedule is longer than tsynapse allows")
	}
	return schedule{text: text, hasSeconds: !slices.Equal(values[0], []int{0})}, nil
}

func valuesOf(field string, limits span) ([]int, error) {
	found := map[int]bool{}
	for item := range strings.SplitSeq(field, ",") {
		if strings.LastIndex(item, "*") > 0 {
			return nil, errSchedule
		}
		item = strings.Replace(item, "*", strconv.Itoa(limits.low)+"-"+strconv.Itoa(limits.high), 1)
		parts := rangeOfSchedule.FindStringSubmatch(item)
		if parts == nil {
			return nil, errSchedule
		}
		first, step := numberIn(parts[1], 0), numberIn(parts[3], 1)
		last := first
		if parts[3] != "" {
			last = limits.high
		}
		last = numberIn(parts[2], last)
		if first < limits.low || last > limits.high || first > last || step < 1 {
			return nil, errSchedule
		}
		for value := first; value <= last; value += step {
			found[value] = true
		}
	}
	if limits.high == sunday && found[sunday] {
		delete(found, sunday)
		found[0] = true
	}
	return slices.Sorted(maps.Keys(found)), nil
}

func numberIn(text string, otherwise int) int {
	if text == "" {
		return otherwise
	}
	number, err := strconv.Atoi(text)
	if err != nil {
		return 1 << 20
	}
	return number
}

func isEvery(values []int, limits span) bool {
	count := limits.high - limits.low + 1
	if limits.high == sunday {
		count--
	}
	return len(values) == count
}

func writeField(field string, values []int, limits span, restrictsDays bool) string {
	if isEvery(values, limits) {
		return "*"
	}
	items := strings.Split(field, ",")
	for index, item := range items {
		items[index] = writeItem(item, limits, restrictsDays)
	}
	return strings.Join(items, ",")
}

func writeItem(item string, limits span, restrictsDays bool) string {
	bounds, step, stepped := strings.Cut(item, "/")
	if !stepped {
		return item
	}
	first, last, ranged := strings.Cut(bounds, "-")
	if bounds == "*" {
		first, last = strconv.Itoa(limits.low), strconv.Itoa(limits.high)
	} else if !ranged {
		last = strconv.Itoa(limits.high)
	}
	if numberIn(step, 1) > numberIn(last, 0)-numberIn(first, 0) {
		return first
	}
	if bounds == "*" && !restrictsDays {
		return item
	}
	return first + "-" + last + "/" + step
}

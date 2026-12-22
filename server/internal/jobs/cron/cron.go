package cron

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	fieldCount    = 5
	sunday        = 0
	sundayAsSeven = 7
	horizonYears  = 50
	minutesPerDay = 24 * 60
)

type Schedule struct {
	minutes      valueSet
	hours        valueSet
	days         valueSet
	months       valueSet
	weekdays     valueSet
	everyHour    bool
	everyDay     bool
	everyWeekday bool
}

func Parse(expression string) (Schedule, error) {
	parts := strings.Fields(expression)
	if len(parts) != fieldCount {
		return Schedule{}, fmt.Errorf("expected %d fields, found %d", fieldCount, len(parts))
	}
	schedule := Schedule{
		everyHour:    strings.HasPrefix(parts[1], "*"),
		everyDay:     strings.HasPrefix(parts[2], "*"),
		everyWeekday: strings.HasPrefix(parts[4], "*"),
	}
	targets := [fieldCount]struct {
		field  field
		values *valueSet
	}{
		{minuteField, &schedule.minutes},
		{hourField, &schedule.hours},
		{dayField, &schedule.days},
		{monthField, &schedule.months},
		{weekdayField, &schedule.weekdays},
	}
	for index, target := range targets {
		values, err := target.field.parse(parts[index])
		if err != nil {
			return Schedule{}, err
		}
		*target.values = values
	}
	if schedule.weekdays.has(sundayAsSeven) {
		schedule.weekdays |= 1 << sunday
	}
	if schedule.nextWall(time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)).IsZero() {
		return Schedule{}, errors.New("no date ever matches")
	}
	return schedule, nil
}

func (s Schedule) nextWall(from time.Time) time.Time {
	day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	first := int((from.Sub(day) + time.Minute - 1) / time.Minute)
	limit := day.AddDate(horizonYears, 0, 0)
	for day.Before(limit) {
		if !s.months.has(int(day.Month())) {
			day = time.Date(day.Year(), day.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			first = 0
			continue
		}
		if s.matchesDay(day) {
			for minute := first; minute < minutesPerDay; minute++ {
				if s.hours.has(minute/60) && s.minutes.has(minute%60) {
					return day.Add(time.Duration(minute) * time.Minute)
				}
			}
		}
		day = day.AddDate(0, 0, 1)
		first = 0
	}
	return time.Time{}
}

func (s Schedule) matchesDay(day time.Time) bool {
	matchesDate := s.days.has(day.Day())
	matchesWeekday := s.weekdays.has(int(day.Weekday()))
	if s.everyDay || s.everyWeekday {
		return matchesDate && matchesWeekday
	}
	return matchesDate || matchesWeekday
}

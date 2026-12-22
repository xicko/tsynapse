package cron

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type field struct {
	name    string
	low     int
	high    int
	maxStep int
	names   []string
}

var (
	minuteField  = field{name: "minute", low: 0, high: 59, maxStep: 60}
	hourField    = field{name: "hour", low: 0, high: 23, maxStep: 24}
	dayField     = field{name: "day of month", low: 1, high: 31, maxStep: 31}
	monthField   = field{name: "month", low: 1, high: 12, maxStep: 12, names: strings.Fields("jan feb mar apr may jun jul aug sep oct nov dec")}
	weekdayField = field{name: "day of week", low: 0, high: 7, maxStep: 7, names: strings.Fields("sun mon tue wed thu fri sat")}
)

type valueSet uint64

func (s valueSet) has(value int) bool {
	return s&(1<<value) != 0
}

func (f field) parse(text string) (valueSet, error) {
	var values valueSet
	for item := range strings.SplitSeq(text, ",") {
		parsed, err := f.parseItem(item)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", f.name, err)
		}
		values |= parsed
	}
	return values, nil
}

func (f field) parseItem(text string) (valueSet, error) {
	span, stepText, stepped := strings.Cut(text, "/")
	low, high, err := f.parseSpan(span)
	if err != nil {
		return 0, err
	}
	step := 1
	if stepped {
		if span != "*" && !strings.Contains(span, "-") {
			return 0, errors.New("a step needs * or a range before it")
		}
		if step, err = f.parseStep(stepText); err != nil {
			return 0, err
		}
	}
	var values valueSet
	for value := low; value <= high; value += step {
		values |= 1 << value
	}
	return values, nil
}

func (f field) parseSpan(text string) (low, high int, err error) {
	if text == "*" {
		return f.low, f.high, nil
	}
	lowText, highText, isRange := strings.Cut(text, "-")
	if low, err = f.parseValue(lowText); err != nil {
		return 0, 0, err
	}
	if !isRange {
		return low, low, nil
	}
	if high, err = f.parseValue(highText); err != nil {
		return 0, 0, err
	}
	if low > high {
		return 0, 0, fmt.Errorf("the range %s is backwards", text)
	}
	return low, high, nil
}

func (f field) parseValue(text string) (int, error) {
	if index := slices.Index(f.names, strings.ToLower(text)); index >= 0 {
		return f.low + index, nil
	}
	value, err := strconv.ParseUint(text, 10, 8)
	if err != nil || int(value) < f.low || int(value) > f.high {
		return 0, fmt.Errorf("%q is not a value from %d to %d", text, f.low, f.high)
	}
	return int(value), nil
}

func (f field) parseStep(text string) (int, error) {
	step, err := strconv.ParseUint(text, 10, 8)
	if err != nil || step < 1 || int(step) > f.maxStep {
		return 0, fmt.Errorf("%q is not a step from 1 to %d", text, f.maxStep)
	}
	return int(step), nil
}

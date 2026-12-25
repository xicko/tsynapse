package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestLimitsAreNumbersFromZeroToHundred(t *testing.T) {
	t.Parallel()
	if limits, err := parseLimits("75, 0,100"); err != nil || !slices.Equal(limits, []int{75, 0, 100}) {
		t.Errorf("got %v, %v", limits, err)
	}
	for _, wrong := range []string{"", "101", "-1", "half", "50,"} {
		var printed bytes.Buffer
		if _, err := parseLimits(wrong); err == nil {
			t.Errorf("%q is a list of limits", wrong)
		}
		if err := run(t.Context(), []string{"try-limit", "--limits", "50," + wrong}, strings.NewReader(""), &printed); err == nil {
			t.Errorf("%q was tried", wrong)
		}
	}
}

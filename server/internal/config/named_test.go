package config

import (
	"strings"
	"testing"
)

func TestAWrongSettingNamesItsVariable(t *testing.T) {
	t.Parallel()
	for name, wrong := range map[string]string{
		"TSYN_LOG_LEVEL":         "loud",
		"TSYN_NODE_STAY_AWAKE":   "sometimes",
		"TSYN_RECEIVE_PORT":      "70000",
		"TSYN_NODE_HEAVY_PLACES": "many",
	} {
		_, err := LoadNodeFrom(map[string]string{"TSYN_HUB_URL": "http://hub.example.ts.net:7420", name: wrong})
		if err == nil || !strings.Contains(err.Error(), name+": ") || strings.Contains(err.Error(), "on field") {
			t.Errorf("%s=%s is refused with %v", name, wrong, err)
		}
	}
	_, err := LoadNodeFrom(map[string]string{"TSYN_LOG_LEVEL": "loud"})
	if err == nil || !strings.Contains(err.Error(), "TSYN_HUB_URL") || !strings.Contains(err.Error(), "TSYN_LOG_LEVEL") {
		t.Errorf("two problems are told as %v", err)
	}
}

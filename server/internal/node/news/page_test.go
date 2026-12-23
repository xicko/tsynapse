package news

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func listOf(count int) string {
	return `{"items":[` + strings.TrimSuffix(strings.Repeat("{},", count), ",") + `]}`
}

func TestAPageWithMoreThanAnyHubSendsIsRefused(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		content string
		items   int
		refused bool
	}{
		"nothing":        {`{"items":[]}`, 0, false},
		"no list":        {`{"items":null}`, 0, false},
		"a full page":    {listOf(mostItems), mostItems, false},
		"one too many":   {listOf(mostItems + 1), 0, true},
		"a list twice":   {`{"items":[{},{}],"items":[{}]}`, 1, false},
		"another kind":   {`{"items":{"id":"1"}}`, 0, true},
		"a wrong member": {`{"items":[{"id":1}]}`, 0, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var listed page[note]
			err := json.Unmarshal([]byte(test.content), &listed)
			if (err != nil) != test.refused || (err == nil && len(listed.Items) != test.items) {
				t.Fatalf("read %d items, %v", len(listed.Items), err)
			}
		})
	}
}

func TestAFloodOfItemsTakesNoMemory(t *testing.T) {
	flood := []byte(listOf(1 << 20))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var listed page[job]
	if err := json.Unmarshal(flood, &listed); err == nil {
		t.Error("the flood was read")
	}
	runtime.ReadMemStats(&after)
	if taken := after.TotalAlloc - before.TotalAlloc; taken > 8<<20 {
		t.Errorf("reading %d bytes took %d", len(flood), taken)
	}
}

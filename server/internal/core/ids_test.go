package core

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAnIDSortsByItsTime(t *testing.T) {
	t.Parallel()
	moment := time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)
	earlier, later := IDAt(moment), IDAt(moment.Add(time.Millisecond))
	if earlier.String() >= later.String() {
		t.Fatalf("%s does not come before %s", earlier, later)
	}
	if seconds, nanoseconds := earlier.Time().UnixTime(); !time.Unix(seconds, nanoseconds).Equal(moment) {
		t.Fatalf("the id says %d", seconds)
	}
	if earlier.Version() != 7 || earlier.Variant() != uuid.RFC4122 {
		t.Fatalf("version %d, variant %s", earlier.Version(), earlier.Variant())
	}
}

func TestAnIDOfAnImpossibleTimeIsStillValid(t *testing.T) {
	t.Parallel()
	for _, moment := range []time.Time{{}, time.Date(-5000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(200_000, 1, 1, 0, 0, 0, 0, time.UTC)} {
		if id := IDAt(moment); id.Version() != 7 || id.Variant() != uuid.RFC4122 {
			t.Errorf("%s gives %s", moment, id)
		}
	}
}

func TestIDsOfOneMillisecondKeepTheirOrder(t *testing.T) {
	t.Parallel()
	moment := time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)
	previous := OrderedIDAt(moment, 0)
	for order := 1; order <= mostOrdered; order++ {
		id := OrderedIDAt(moment, order)
		if id.String() <= previous.String() || id.Version() != 7 || id.Variant() != uuid.RFC4122 {
			t.Fatalf("%s follows %s", id, previous)
		}
		previous = id
	}
	if beyond := OrderedIDAt(moment, mostOrdered+1); beyond.Version() != 7 || beyond.String() >= IDAt(moment.Add(time.Millisecond)).String() {
		t.Fatalf("an order beyond the last gives %s", beyond)
	}
}

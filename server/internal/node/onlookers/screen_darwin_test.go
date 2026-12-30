package onlookers

import "testing"

func TestAnOrdinaryAccountReadsTheConnectionsOfThisMac(t *testing.T) {
	t.Parallel()
	if _, _, err := sharingSince(); err != nil {
		t.Error(err)
	}
	if _, err := listOnMac(t.Context()); err != nil {
		t.Error(err)
	}
}

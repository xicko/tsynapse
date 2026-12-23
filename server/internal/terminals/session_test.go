package terminals

import "testing"

func TestAnOldTimerCannotCloseAVisitedTerminal(t *testing.T) {
	visited := newSession(Terminal{}, me, nil)
	first, second := &viewer{}, &viewer{}
	if _, refusal := visited.attach(first); refusal != nil {
		t.Fatal("the first socket was refused")
	}
	if visited.abandon(visited.visits) {
		t.Fatal("a terminal with a socket was abandoned")
	}
	before := visited.visits
	if replaced, _ := visited.attach(second); replaced != first {
		t.Fatal("the second socket did not replace the first")
	}
	visited.viewer = nil
	if visited.abandon(before) {
		t.Fatal("the timer of an earlier visit closed the terminal")
	}
	if !visited.abandon(visited.visits) {
		t.Fatal("the latest timer did not close the terminal")
	}
	if _, refusal := visited.attach(first); refusal == nil {
		t.Fatal("a closed terminal accepted a socket")
	}
}

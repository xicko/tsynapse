package throttle

import (
	"slices"
	"time"
)

const (
	saving    = 200 * time.Millisecond
	headroom  = 1.5
	smallNeed = 0.05
)

type account struct {
	balance time.Duration
	isShort bool
}

type ledger struct {
	accounts map[string]*account
}

func (l *ledger) settle(capacity float64, elapsed time.Duration, used map[string]time.Duration) {
	if l.accounts == nil {
		l.accounts = map[string]*account{}
	}
	for project := range l.accounts {
		if _, isHere := used[project]; !isHere {
			delete(l.accounts, project)
		}
	}
	names := make([]string, 0, len(used))
	for project := range used {
		if l.accounts[project] == nil {
			l.accounts[project] = &account{}
		}
		names = append(names, project)
	}
	slices.Sort(names)
	needs := make([]float64, len(names))
	for index, project := range names {
		needs[index] = headroom*used[project].Seconds()/elapsed.Seconds() + smallNeed
		if l.accounts[project].isShort {
			needs[index] = capacity
		}
	}
	unused := time.Duration(0)
	var short []*account
	for index, share := range divide(capacity, needs) {
		current, spent := l.accounts[names[index]], used[names[index]]
		earned, most := inSeconds(share*elapsed.Seconds()), inSeconds(share*saving.Seconds())
		current.balance += earned - spent
		current.isShort = current.balance < 0 || spent >= earned
		if current.isShort {
			short = append(short, current)
		}
		unused += max(0, current.balance-most)
		current.balance = min(current.balance, most)
	}
	for _, current := range short {
		current.balance += unused / time.Duration(len(short))
	}
}

func (l *ledger) mustWait(project string) bool {
	current := l.accounts[project]
	return current != nil && current.balance < 0
}

func divide(capacity float64, needs []float64) []float64 {
	shares := make([]float64, len(needs))
	order := make([]int, len(needs))
	for index := range needs {
		order[index] = index
	}
	slices.SortFunc(order, func(a, b int) int {
		switch {
		case needs[a] < needs[b]:
			return -1
		case needs[a] > needs[b]:
			return 1
		}
		return a - b
	})
	left := capacity
	for position, index := range order {
		even := left / float64(len(order)-position)
		shares[index] = min(needs[index], even)
		left -= shares[index]
	}
	for index := range shares {
		shares[index] += left / float64(len(shares))
	}
	return shares
}

func inSeconds(count float64) time.Duration {
	return time.Duration(count * float64(time.Second))
}

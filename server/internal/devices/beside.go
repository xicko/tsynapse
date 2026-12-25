package devices

import (
	"cmp"
	"net/netip"
	"slices"

	"github.com/google/uuid"
)

type spot struct {
	whereabouts
	deviceID string
	online   bool
	stored   bool
	placeID  uuid.UUID
	address  netip.Addr

	recognised []uuid.UUID
}

func (s spot) claims() bool {
	return s.stored && slices.ContainsFunc(s.homes, func(own home) bool { return own.address == s.address })
}

type corner struct {
	public  netip.Addr
	network netip.Prefix
}

func membersOf(spots []spot, networkOf func(own home) netip.Prefix) map[corner][]int {
	members := map[corner][]int{}
	for index, found := range spots {
		for _, public := range found.public {
			for _, own := range found.homes {
				key := corner{public: public, network: networkOf(own)}
				if !slices.Contains(members[key], index) {
					members[key] = append(members[key], index)
				}
			}
		}
	}
	return members
}

func withoutRepeatedAddresses(spots []spot) {
	alone := func(own home) netip.Prefix { return netip.PrefixFrom(own.address, own.address.BitLen()) }
	holders := membersOf(slices.DeleteFunc(slices.Clone(spots), func(found spot) bool { return !found.online }), alone)
	for index, found := range spots {
		spots[index].homes = slices.DeleteFunc(slices.Clone(found.homes), func(own home) bool {
			return found.online && !own.onCard && slices.ContainsFunc(found.public, func(public netip.Addr) bool {
				return len(holders[corner{public: public, network: alone(own)}]) > 1
			})
		})
	}
}

func aroundHome(own home) netip.Prefix {
	return networkAround(own.address)
}

func sharedByTwoHomes(spots []spot) map[corner]bool {
	doubtful := map[corner]bool{}
	for key, members := range membersOf(spots, aroundHome) {
		var routers []string
		for _, index := range members {
			for _, own := range spots[index].homes {
				if own.router != "" && aroundHome(own) == key.network && !slices.Contains(routers, own.router) {
					routers = append(routers, own.router)
				}
			}
		}
		links := groupsOf(len(members), func(first, second int) bool {
			return shareLink(spots[members[first]].links, spots[members[second]].links)
		})
		links = slices.DeleteFunc(links, func(group []int) bool { return len(group) == 1 })
		doubtful[key] = len(routers) > 1 || len(links) > 1
	}
	return doubtful
}

func besideEachOther(spots []spot) [][]int {
	doubtful := sharedByTwoHomes(spots)
	return groupsOf(len(spots), func(first, second int) bool {
		return areBeside(spots[first], spots[second], doubtful)
	})
}

func areBeside(first, second spot, doubtful map[corner]bool) bool {
	for _, own := range first.homes {
		for _, theirs := range second.homes {
			if !own.shares(theirs) {
				continue
			}
			if own.router != "" && theirs.router != "" {
				if own.router == theirs.router {
					return true
				}
				continue
			}
			isShared := func(public netip.Addr) bool {
				return slices.Contains(second.public, public) &&
					!doubtful[corner{public: public, network: aroundHome(own)}] &&
					!doubtful[corner{public: public, network: aroundHome(theirs)}]
			}
			if shareLink(first.links, second.links) || slices.ContainsFunc(first.public, isShared) {
				return true
			}
		}
	}
	return false
}

func groupsOf(count int, belong func(first, second int) bool) [][]int {
	groups := make([][]int, 0, count)
	for index := range count {
		joined := []int{index}
		groups = slices.DeleteFunc(groups, func(group []int) bool {
			belongs := slices.ContainsFunc(group, func(member int) bool { return belong(member, index) })
			if belongs {
				joined = append(joined, group...)
			}
			return belongs
		})
		groups = append(groups, joined)
	}
	for _, group := range groups {
		slices.Sort(group)
	}
	slices.SortStableFunc(groups, func(first, second []int) int {
		return cmp.Or(cmp.Compare(len(second), len(first)), cmp.Compare(first[0], second[0]))
	})
	return groups
}

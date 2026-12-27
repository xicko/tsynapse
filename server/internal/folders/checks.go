package folders

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/folders/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	apartKind    = "folders-apart"
	lookSeldom   = 30 * time.Minute
	apartFor     = 24 * time.Hour
	apartWhileOn = time.Hour
)

type contact struct {
	nodeID  string
	apart   []string
	reached bool
	since   time.Time
}

type seldom struct {
	at       time.Time
	contacts []contact
	apartAt  map[string]time.Time
}

func (s *Service) Checks() []core.Check {
	return []core.Check{{Kind: apartKind, Label: wording.Say("Computers with a synced folder do not reach each other"), Look: s.lookAtContacts}}
}

func (s *Service) lookAtContacts(ctx context.Context) ([]core.Finding, error) {
	now := s.dependencies.Now()
	if since := now.Sub(s.seldom.at); s.seldom.at.IsZero() || since < 0 || since >= lookSeldom {
		known, err := s.judgedNow(ctx)
		if err != nil {
			return nil, err
		}
		s.seldom = s.seldom.next(contactsOf(known.computers, known.states), now)
	}
	findings := make([]core.Finding, 0, len(s.seldom.contacts))
	for _, one := range s.seldom.contacts {
		findings = append(findings, s.aboutContact(ctx, one, now))
	}
	return findings, nil
}

func (s seldom) next(contacts []contact, now time.Time) seldom {
	apartAt := map[string]time.Time{}
	for _, one := range contacts {
		if len(one.apart) == 0 {
			continue
		}
		apartAt[one.nodeID] = now
		if before, wasApart := s.apartAt[one.nodeID]; wasApart {
			apartAt[one.nodeID] = before
		}
	}
	return seldom{at: now, contacts: contacts, apartAt: apartAt}
}

func (s *Service) aboutContact(ctx context.Context, one contact, now time.Time) core.Finding {
	name := core.NameOf(ctx, s.dependencies.Devices, one.nodeID)
	finding := core.Finding{DeviceID: one.nodeID, Over: wording.Say("%s reaches the other computers of its synced folders again.", name)}
	if one.reached {
		return finding
	}
	finding.Keeps = 1
	if len(one.apart) == 0 || now.Sub(one.since) < apartFor || now.Sub(s.seldom.apartAt[one.nodeID]) < apartWhileOn {
		return finding
	}
	others := make([]wording.Text, 0, len(one.apart))
	for _, other := range one.apart {
		others = append(others, wording.AsIs(core.NameOf(ctx, s.dependencies.Devices, other)))
	}
	finding.Level = 1
	finding.Title = wording.Say("%s is not in sync with %s", name, wording.Listed(others))
	finding.Detail = wording.Say("They have not reached each other for a day, although they are on. What changed in a synced folder since then is only on one side.")
	finding.Action = wording.Say("Often a firewall blocks port 22000 of Syncthing. Files > Synced folders says what is in the way.")
	return finding
}

func contactsOf(computers []store.ListFolderComputersRow, states []FolderState) []contact {
	var contacts []contact
	note := func(found contact) {
		at := slices.IndexFunc(contacts, func(one contact) bool { return one.nodeID == found.nodeID })
		switch {
		case at < 0:
			contacts = append(contacts, found)
		case len(found.apart) > 0 && (len(contacts[at].apart) == 0 || found.since.After(contacts[at].since)):
			contacts[at] = found
		case found.reached && len(contacts[at].apart) == 0:
			contacts[at].reached = true
		}
	}
	added := map[holding]time.Time{}
	for _, computer := range computers {
		added[holding{computer.FolderID, computer.NodeID}] = computer.AddedAt
		note(contact{nodeID: computer.NodeID})
	}
	for start := 0; start < len(states); {
		end := start
		for end < len(states) && states[end].FolderID == states[start].FolderID {
			end++
		}
		for _, found := range contactsIn(states[start:end], added) {
			note(found)
		}
		start = end
	}
	return contacts
}

func contactsIn(states []FolderState, added map[holding]time.Time) []contact {
	var groups [][]FolderState
	for _, state := range states {
		at := slices.IndexFunc(groups, func(group []FolderState) bool { return !slices.Contains(unreachedBy(state), group[0].NodeID) })
		if at < 0 {
			groups = append(groups, nil)
			at = len(groups) - 1
		}
		groups[at] = append(groups[at], state)
	}
	if len(groups) == 0 {
		return nil
	}
	largest := slices.MaxFunc(groups, func(a, b []FolderState) int { return len(a) - len(b) })
	var contacts []contact
	for _, group := range groups {
		first := group[0]
		if first.NodeID != largest[0].NodeID {
			contacts = append(contacts, contact{nodeID: first.NodeID, apart: nodesIn(largest), since: lastContact(slices.Concat(group, largest), added)})
			continue
		}
		for _, state := range group {
			contacts = append(contacts, contact{nodeID: state.NodeID, reached: len(group) > 1})
		}
	}
	return contacts
}

func unreachedBy(state FolderState) []string {
	if state.State != Apart {
		return nil
	}
	return state.Others
}

func nodesIn(states []FolderState) []string {
	nodeIDs := make([]string, 0, len(states))
	for _, state := range states {
		nodeIDs = append(nodeIDs, state.NodeID)
	}
	return nodeIDs
}

func lastContact(states []FolderState, added map[holding]time.Time) time.Time {
	var last time.Time
	for _, state := range states {
		known := added[holding{uuid.MustParse(state.FolderID), state.NodeID}]
		if state.Since != nil {
			known = *state.Since
		}
		if known.After(last) {
			last = known
		}
	}
	return last
}

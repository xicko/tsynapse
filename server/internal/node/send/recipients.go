package send

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

const filesCapability = "files"

var ErrNoRecipient = errors.New("nothing was sent")

type Recipient struct {
	ID        string
	Name      string
	Connected bool

	names  []string
	takes  bool
	isHere bool
}

func (s *Sender) Takers(ctx context.Context) ([]Recipient, error) {
	known, err := s.recipients(ctx)
	if err != nil {
		return nil, err
	}
	able := slices.DeleteFunc(known, func(one Recipient) bool { return !one.takes })
	slices.SortFunc(able, func(one, other Recipient) int {
		return strings.Compare(strings.ToLower(one.Name), strings.ToLower(other.Name))
	})
	return able, nil
}

func (s *Sender) FindRecipient(ctx context.Context, name string) (Recipient, error) {
	known, err := s.recipients(ctx)
	if err != nil {
		return Recipient{}, err
	}
	var able []string
	for _, one := range known {
		if one.takes {
			able = append(able, one.Name)
		}
	}
	slices.Sort(able)
	hint := "No device takes files yet. Turn on receiving files on one, or leave --to out, then every device can fetch it"
	if len(able) > 0 {
		hint = "Devices that take files: " + strings.Join(able, ", ")
	}
	found := Named(known, name)
	if len(found) > 1 {
		found = slices.DeleteFunc(found, func(one Recipient) bool { return one.isHere })
	}
	switch {
	case len(found) == 0:
		return Recipient{}, fmt.Errorf("%w: there is no device %q. %s", ErrNoRecipient, name, hint)
	case len(found) > 1:
		return Recipient{}, fmt.Errorf("%w: %q can be %s. Write more of the name", ErrNoRecipient, name, strings.Join(namesOf(found), " or "))
	case found[0].isHere:
		return Recipient{}, fmt.Errorf("%w: %s is this computer. %s", ErrNoRecipient, found[0].Name, hint)
	case !found[0].takes:
		return Recipient{}, fmt.Errorf("%w: %s does not take files. %s", ErrNoRecipient, found[0].Name, hint)
	}
	return found[0], nil
}

func Named(known []Recipient, name string) []Recipient {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return nil
	}
	for _, fits := range []func(candidate string) bool{
		func(candidate string) bool { return candidate == name },
		func(candidate string) bool { return strings.HasPrefix(candidate, name) },
	} {
		var found []Recipient
		for _, one := range known {
			if slices.ContainsFunc(append(one.names, strings.ToLower(one.Name)), fits) {
				found = append(found, one)
			}
		}
		if len(found) > 0 {
			return found
		}
	}
	return nil
}

func namesOf(recipients []Recipient) []string {
	names := make([]string, 0, len(recipients))
	for _, one := range recipients {
		names = append(names, one.Name)
	}
	return names
}

func (s *Sender) recipients(ctx context.Context) ([]Recipient, error) {
	var devices struct {
		Items []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
			Hostname    string `json:"hostname"`
			Current     bool   `json:"current"`
			Online      bool   `json:"online"`
			Facts       *struct {
				ReceivesFiles bool `json:"receivesFiles"`
			} `json:"facts"`
		} `json:"items"`
	}
	var nodes struct {
		Items []struct {
			ID           string   `json:"id"`
			Capabilities []string `json:"capabilities"`
			Connected    bool     `json:"connected"`
		} `json:"items"`
	}
	for path, result := range map[string]any{"/devices": &devices, "/nodes": &nodes} {
		if err := s.untilAnswered(ctx, func() error {
			return s.hub.ask(ctx, http.MethodGet, path, nil, nil, result)
		}); err != nil {
			return nil, err
		}
	}
	computers := map[string]bool{}
	for _, one := range nodes.Items {
		if slices.Contains(one.Capabilities, filesCapability) {
			computers[one.ID] = one.Connected
		}
	}
	var known []Recipient
	for _, one := range devices.Items {
		connected, isComputer := computers[one.ID]
		isPhone := one.Facts != nil && one.Facts.ReceivesFiles
		label, _, _ := strings.Cut(one.Name, ".")
		known = append(known, Recipient{
			ID:        one.ID,
			Name:      one.DisplayName,
			Connected: connected || isPhone && one.Online,
			takes:     !one.Current && (isComputer || isPhone),
			isHere:    one.Current,
			names:     lowered(one.DisplayName, label, one.Name, one.Hostname, one.ID),
		})
	}
	return known, nil
}

func lowered(names ...string) []string {
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if name != "" {
			kept = append(kept, strings.ToLower(name))
		}
	}
	return kept
}

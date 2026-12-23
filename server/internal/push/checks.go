package push

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	deliveryKind     = "push"
	manyFailures     = 5
	failingFor       = 30 * time.Minute
	signInKnownFor   = 6 * time.Hour
	signInAgainAfter = 15 * time.Minute
	newKeyAction     = "Make a new key in the Firebase console, put it into the credentials folder of the hub instead of the old one, and start the hub again."
)

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: deliveryKind, Label: "Push messages do not get through", Look: s.lookAtDelivery},
	}
}

func (s *Service) lookAtDelivery(ctx context.Context) ([]core.Finding, error) {
	settings := s.dependencies.Config
	var findings []core.Finding
	if s.keysProblem != nil {
		findings = append(findings, core.Finding{
			Subject: providerFCM,
			Level:   1,
			Sure:    true,
			Title:   "The hub does not know which Firebase key to use",
			Detail:  "Its credentials folder cannot be read or holds several keys, so phones get no push messages over Firebase.",
			Action:  "Leave only one key file there, or name it in TSYN_FCM_CREDENTIALS_FILE, and start the hub again.",
		})
	}
	if settings.FCMCredentialsFile != "" {
		s.trySignIn(ctx)
		finding := aboutWay(providerFCM, "Firebase", s.outcomes.of(providerFCM), s.dependencies.Now())
		finding.Action = "Look whether the hub reaches the internet."
		if s.outcomes.of(providerFCM).refused {
			finding.Action = newKeyAction
		}
		findings = append(findings, finding)
	}
	if settings.NtfyURL != "" && settings.NtfyTopic != "" {
		finding := aboutWay(providerNtfy, "ntfy", s.outcomes.of(providerNtfy), s.dependencies.Now())
		finding.Action = "Look whether the hub reaches the ntfy server, and whether TSYN_NTFY_URL is right."
		if s.outcomes.of(providerNtfy).refused {
			finding.Action = "Look at TSYN_NTFY_TOKEN and whether it may write to the topic."
		}
		findings = append(findings, finding)
	}
	return findings, nil
}

func (s *Service) trySignIn(ctx context.Context) {
	sender := s.fcm.Load()
	known, now := s.outcomes.of(providerFCM), s.dependencies.Now()
	knownFor := signInKnownFor
	if known.failures > 0 {
		if !known.atSignIn {
			return
		}
		knownFor = signInAgainAfter
	}
	if sender == nil || (!known.at.IsZero() && now.Sub(known.at) < knownFor) {
		return
	}
	_, err := sender.bearer(ctx)
	s.outcomes.note(providerFCM, err, now)
}

func aboutWay(provider, name string, known outcome, now time.Time) core.Finding {
	finding := core.Finding{Subject: provider, Over: fmt.Sprintf("Push messages get through %s again.", name)}
	if known.at.IsZero() {
		finding.Keeps = 1
		return finding
	}
	if known.failures == 0 {
		return finding
	}
	finding.Keeps = 1
	finding.Title = fmt.Sprintf("Push messages do not get through %s", name)
	if known.refused {
		finding.Level = 1
		finding.Detail = fmt.Sprintf("%s refuses the key of the hub.", name)
		return finding
	}
	failing := now.Sub(known.failingSince)
	if known.failures >= manyFailures && failing >= failingFor {
		finding.Level = 1
		finding.Detail = fmt.Sprintf("The hub has tried for more than %d minutes. Messages wait there for a day.", int(failingFor.Minutes()))
	}
	return finding
}

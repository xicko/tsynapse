package push

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	deliveryKind     = "push"
	manyFailures     = 5
	failingFor       = 30 * time.Minute
	signInKnownFor   = 6 * time.Hour
	signInAgainAfter = 15 * time.Minute
)

var newKeyAction = wording.Say("Make a new key in the Firebase console, put it into the credentials folder of the hub instead of the old one, and start the hub again.")

func (s *Service) Checks() []core.Check {
	return []core.Check{
		{Kind: deliveryKind, Label: wording.Say("Push messages do not arrive"), Look: s.lookAtDelivery},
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
			Title:   wording.Say("The hub does not know which Firebase key to use"),
			Detail:  wording.Say("Its credentials folder cannot be read or holds several keys, so phones get no push messages over Firebase."),
			Action:  wording.Say("Leave only one key file there, or name it in TSYN_FCM_CREDENTIALS_FILE, and start the hub again."),
		})
	}
	if settings.FCMCredentialsFile != "" {
		s.trySignIn(ctx)
		finding := aboutWay(providerFCM, "Firebase", s.outcomes.of(providerFCM), s.dependencies.Now())
		finding.Action = wording.Say("Check whether the hub reaches the internet.")
		if s.outcomes.of(providerFCM).refused {
			finding.Action = newKeyAction
		}
		findings = append(findings, finding)
	}
	if settings.NtfyURL != "" && settings.NtfyTopic != "" {
		finding := aboutWay(providerNtfy, "ntfy", s.outcomes.of(providerNtfy), s.dependencies.Now())
		finding.Action = wording.Say("Check whether the hub reaches the ntfy server, and whether TSYN_NTFY_URL is right.")
		if s.outcomes.of(providerNtfy).refused {
			finding.Action = wording.Say("Check TSYN_NTFY_TOKEN, and whether it may write to the topic.")
		}
		findings = append(findings, finding)
	}
	connected, err := s.barks(ctx, "")
	if err != nil {
		return nil, err
	}
	return append(findings, s.lookAtBark(ctx, connected)...), nil
}

func (s *Service) lookAtBark(ctx context.Context, connected []store.ListPushTokensRow) []core.Finding {
	if len(connected) == 0 {
		return nil
	}
	way := aboutWay(providerBark, "Bark", s.outcomes.of(providerBark), s.dependencies.Now())
	way.Action = wording.Say("Check whether the Bark server runs, and whether the hub reaches it.")
	if s.outcomes.of(providerBark).refused {
		way.Detail = wording.Say("The Bark server refuses the hub.")
		way.Action = wording.Say("Check whether the Bark server asks for a password. The hub cannot give one.")
	}
	findings := []core.Finding{way}
	for _, row := range connected {
		name := wording.AsIs(core.CallerName(ctx, s.dependencies.Devices, identity.Caller{DeviceID: row.DeviceID}))
		if name.IsEmpty() {
			name = wording.Say("The iPhone")
		}
		known := s.outcomes.of(barkOn(row.DeviceID))
		finding := core.Finding{Subject: barkOn(row.DeviceID), DeviceID: row.DeviceID, Sure: true, Over: wording.Say("%s gets push messages again.", name)}
		if known.at.IsZero() {
			finding.Keeps = 1
		}
		if known.unknown {
			finding.Level, finding.Keeps = 1, 1
			finding.Title = wording.Say("%s gets no push messages", name)
			finding.Detail = wording.Say("The Bark server does not know it any more, for example because Bark was installed again.")
			finding.Action = wording.Say("Copy the address in Bark again, and paste it in the settings of tsynapse on that device.")
		}
		findings = append(findings, finding)
	}
	return findings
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
	finding := core.Finding{Subject: provider, Over: wording.Say("Push messages arrive through %s again.", name)}
	if known.at.IsZero() {
		finding.Keeps = 1
		return finding
	}
	if known.failures == 0 {
		return finding
	}
	finding.Keeps = 1
	finding.Title = wording.Say("Push messages do not arrive through %s", name)
	if known.refused {
		finding.Level = 1
		finding.Detail = wording.Say("%s refuses the key of the hub.", name)
		return finding
	}
	failing := now.Sub(known.failingSince)
	if known.failures >= manyFailures && failing >= failingFor {
		finding.Level = 1
		finding.Detail = wording.Say("The hub has tried for more than %d minutes. Messages wait there for a day.", int(failingFor.Minutes()))
	}
	return finding
}

//go:build unix

package update

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (l *laptop) releaseBy(t *testing.T, key releasetest.Key, lists ...release.Signed) {
	t.Helper()
	content := programThat(newRelease, works)
	l.hub.offer(t, offer{Signed: key.Sign(t, describe(newRelease, oldTime+1, content)), Keys: lists}, content)
}

func (l *laptop) mustRefuse(t *testing.T, reason string) {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	left := make(chan bool, 1)
	go func() { left <- l.Care(ctx, doing(nothingRuns)) }()
	l.waitFor(t, nodelink.UpdateImpossible, reason)
	stop()
	if until.Received(t, left) {
		t.Fatal("the node left")
	}
}

func TestAComputerFollowsTheKeysOfTheOwner(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	second := releasetest.NewKey(t)
	laptop.releaseBy(t, second, laptop.key.SignKeys(t, 1, laptop.key, second), second.SignKeys(t, 2, second))
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
}

func TestADroppedKeyStaysDropped(t *testing.T) {
	t.Parallel()
	const other = "not signed with a key that this computer knows"
	laptop := newLaptop(t)
	second := releasetest.NewKey(t)
	dropsFirst := laptop.key.SignKeys(t, 1, second)
	laptop.releaseBy(t, laptop.key, dropsFirst)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustRefuse(t, other)

	laptop.startAgain(nil)
	laptop.releaseBy(t, laptop.key)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustRefuse(t, other)

	laptop.startAgain(nil)
	laptop.releaseBy(t, second)
	laptop.Linked(nodelink.HubRelease{Version: newRelease})
	laptop.mustLeave(t, laptop.care(t, nothingRuns))
}

func TestAnotherInstallationForgetsTheLearnedKeys(t *testing.T) {
	t.Parallel()
	laptop := newLaptop(t)
	second, third := releasetest.NewKey(t), releasetest.NewKey(t)
	known, err := laptop.knownKeys()
	if err != nil || known.String() != laptop.key.Public {
		t.Fatalf("knows %s, %v", known, err)
	}
	if known, err = laptop.follow(known, []release.Signed{laptop.key.SignKeys(t, 1, second)}); err != nil || known.String() != second.Public {
		t.Fatalf("follows to %s, %v", known, err)
	}
	laptop.startAgain(nil)
	if known, err := laptop.knownKeys(); err != nil || known.Number != 1 || known.String() != second.Public {
		t.Fatalf("knows %s after a restart, %v", known, err)
	}
	laptop.startAgain(func(options *Options) { options.Key = third.Public + "," + second.Public })
	if known, err := laptop.knownKeys(); err != nil || known.Number != 0 || known.String() != third.Public+","+second.Public {
		t.Fatalf("knows %s after another installation, %v", known, err)
	}
}

func TestALostListOfKeysLeavesTheInstalledOnes(t *testing.T) {
	t.Parallel()
	for _, content := range []string{"{", `{"installed":"KEY","number":3,"keys":[]}`, `{"installed":"KEY","number":3,"keys":["YWJj"]}`} {
		laptop := newLaptop(t)
		content = strings.Replace(content, "KEY", laptop.key.Public, 1)
		if err := os.WriteFile(laptop.options.LearnedKeys, []byte(content), recordMode); err != nil {
			t.Fatal(err)
		}
		if known, err := laptop.knownKeys(); err != nil || known.Number != 0 || known.String() != laptop.key.Public {
			t.Errorf("with %s it knows %s, %v", content, known, err)
		}
	}
}

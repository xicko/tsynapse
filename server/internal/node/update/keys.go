package update

import (
	"fmt"

	"github.com/xicko/tsynapse/server/internal/release"
)

type learnedKeys struct {
	Installed string `json:"installed"`
	release.KeyList
}

func (u *Updater) knownKeys() (release.KeyList, error) {
	known, err := release.ReadKeys(u.options.Key)
	if err != nil {
		return release.KeyList{}, err
	}
	if learned := u.learnedKeys(); learned.Installed == u.options.Key && learned.Validate() == nil {
		return learned.KeyList, nil
	}
	return known, nil
}

func (u *Updater) learnedKeys() learnedKeys {
	learned, err := read[learnedKeys](u.options.LearnedKeys)
	if err != nil {
		u.options.Logger.Warn("the keys that this computer learned are lost", "error", err)
	}
	return learned
}

func (u *Updater) follow(known release.KeyList, lists []release.Signed) (release.KeyList, error) {
	next := known.Follow(lists)
	if next.Number == known.Number {
		return known, nil
	}
	if err := write(u.options.LearnedKeys, learnedKeys{Installed: u.options.Key, KeyList: next}); err != nil {
		return known, fmt.Errorf("write down the new keys of the releases: %w", err)
	}
	u.options.Logger.Info("the list of keys that may sign a release has changed", "list", next.Number, "keys", len(next.Keys))
	return next, nil
}

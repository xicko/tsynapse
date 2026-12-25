package programs

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
)

const macSystem = "darwin"

var errOtherMaker = errors.New("the kept apps for Macs are signed with another key than the release")

type offer struct {
	manifest

	keptApps manifest
}

func (s *Service) offer() (offer, error) {
	described, err := s.manifest()
	if err != nil {
		return offer{}, err
	}
	kept, err := s.keptMacApps(described)
	if err != nil {
		s.dependencies.Logger.Warn("no Mac gets the app that was kept for it", "error", err)
	}
	return offer{manifest: described, keptApps: kept}, nil
}

func (s *Service) keptMacApps(described manifest) (manifest, error) {
	if slices.ContainsFunc(described.Apps, ReleasedApp.isForMac) {
		return manifest{}, nil
	}
	kept, err := manifestIn(s.dependencies.Config.MacAppsDir)
	switch {
	case errors.Is(err, errNone), errors.Is(err, fs.ErrNotExist):
		return manifest{}, nil
	case err != nil:
		return manifest{}, fmt.Errorf("read the kept apps for Macs: %w", err)
	case kept.PublicKey == "" || kept.PublicKey != described.PublicKey:
		return manifest{}, errOtherMaker
	}
	kept.Programs = nil
	kept.Apps = slices.DeleteFunc(kept.Apps, func(app ReleasedApp) bool { return !app.isForMac() })
	return kept, nil
}

func (a ReleasedApp) isForMac() bool {
	return a.OS == macSystem
}

func (o offer) apps() []ReleasedApp {
	return slices.Concat(o.Apps, o.keptApps.Apps)
}

func (o offer) sourceOf(wanted func(ReleasedApp) bool) (manifest, ReleasedApp, bool) {
	for _, described := range []manifest{o.manifest, o.keptApps} {
		if index := slices.IndexFunc(described.Apps, wanted); index >= 0 {
			return described, described.Apps[index], true
		}
	}
	return manifest{}, ReleasedApp{}, false
}

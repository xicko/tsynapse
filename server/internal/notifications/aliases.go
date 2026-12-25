package notifications

import "strings"

type appAliases map[string]string

func newAppAliases(configured map[string]string) appAliases {
	aliases := appAliases{}
	for alias, app := range configured {
		aliases[strings.ToLower(alias)] = app
		aliases[strings.ToLower(app)] = app
	}
	return aliases
}

func (a appAliases) appOf(platform, appID string) string {
	if app, found := a[strings.ToLower(appID)]; found && platform == platformAndroid {
		return app
	}
	return appID
}

func (a appAliases) keyOf(platform, appID string) string {
	return platform + "/" + strings.ToLower(a.appOf(platform, appID))
}

func (a appAliases) packagesOf(appID string) []string {
	app, found := a[strings.ToLower(appID)]
	if !found {
		return []string{strings.ToLower(appID)}
	}
	packages := []string{}
	for name, target := range a {
		if target == app {
			packages = append(packages, name)
		}
	}
	return packages
}

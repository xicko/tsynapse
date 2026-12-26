package packages

func sources() []source {
	return []source{
		homebrew(homebrewFolders),
		appStore{folder: appFolder, ask: ask}.source(),
		otherApps{folder: appFolder, homebrew: homebrewFolders}.source(),
	}
}

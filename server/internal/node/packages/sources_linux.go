package packages

func sources() []source {
	return []source{homebrew(homebrewFolders), apt()}
}

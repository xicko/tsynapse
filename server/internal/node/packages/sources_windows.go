package packages

func sources() []source {
	return []source{winget{program: findWinget, ask: ask}.source()}
}

package agent

type watch struct{}

func watchTree(*tree, func(map[int]int64)) (*watch, error) {
	return &watch{}, nil
}

func (*watch) close() {}

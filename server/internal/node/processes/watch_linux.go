package processes

const hasWatch = false

type watch struct{}

func watchTree(*Tree, func(map[int]int64)) (*watch, error) {
	return &watch{}, nil
}

func (*watch) close() {}

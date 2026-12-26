package node

type LiveView struct {
	Path        string
	Arguments   []string
	Environment []string
	Program     string
	Ended       func()
}

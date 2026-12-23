package node

type LiveView struct {
	Path      string
	Arguments []string
	Program   string
	Ended     func()
}

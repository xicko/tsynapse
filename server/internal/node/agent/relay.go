package agent

type relay struct {
	ready chan struct{}
	talk  conversation
}

func (r *relay) connect(talk conversation) {
	r.talk = talk
	close(r.ready)
}

func (r *relay) receive(line []byte) {
	<-r.ready
	r.talk.receive(line)
}

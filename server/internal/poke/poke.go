package poke

func Send(channel chan<- struct{}) {
	select {
	case channel <- struct{}{}:
	default:
	}
}

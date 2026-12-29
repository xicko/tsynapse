package agent

import "sync"

func (e *Executor) shutDown(running []*session, reason string) {
	var group sync.WaitGroup
	for _, session := range running {
		group.Go(func() {
			session.shutDown(reason)
			<-session.done
		})
	}
	group.Wait()
}

func (e *Executor) Close() {
	e.mutex.Lock()
	e.closed = true
	e.mutex.Unlock()
	e.limit.stop()
	e.sites.Shut()
	e.requests.StopAll()
	e.mcpLogins.replace(nil)
	e.leftBehind.scales.Close()
	e.leftBehind.caches.Close()
	e.shutDown(e.running(), shutdownReason)
	e.simulated.Close()
	if e.tracker != nil {
		e.tracker.close()
	}
	e.mutex.Lock()
	defer e.mutex.Unlock()
	for _, box := range e.boxes {
		box.close()
	}
	if e.state != nil {
		_ = e.state.Close()
	}
}

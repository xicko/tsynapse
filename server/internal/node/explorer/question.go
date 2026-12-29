package explorer

import (
	"io/fs"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const jobAsks = "asks"

func (w *worker) choose(one load, there fs.FileInfo) string {
	if fixed := w.job.WhenThere; fixed != thereAsk {
		return fixed
	}
	look := w.glance(w.ctx)
	question := &nodelink.ExplorerQuestion{
		Name:  nodelink.ShownExplorerName(one.name),
		Here:  look.entry(filepath.Dir(one.real), one.details),
		There: look.entry(one.into.Path, there),
	}
	reply := make(chan nodelink.ExplorerAnswer, 1)
	w.ask(question, reply)
	select {
	case <-w.ctx.Done():
		return ""
	case answer := <-reply:
		return answer.WhenThere
	}
}

func (w *worker) ask(question *nodelink.ExplorerQuestion, reply chan nodelink.ExplorerAnswer) {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	if w.job.isOver {
		return
	}
	w.job.State, w.job.question, w.job.reply = jobAsks, question, reply
	w.jobs.note(w.job)
	poke.Send(w.jobs.hurry)
}

func (j *jobs) answer(given nodelink.ExplorerAnswer) (nodelink.ExplorerJob, error) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	known := j.all[given.ID]
	if known == nil {
		return nodelink.ExplorerJob{}, errNoJob
	}
	if known.question == nil {
		return nodelink.ExplorerJob{}, errNotAsked
	}
	switch given.WhenThere {
	case thereSkip, thereReplace, thereBoth:
	default:
		return nodelink.ExplorerJob{}, errInvalid
	}
	if given.ForAll {
		known.WhenThere = given.WhenThere
	}
	known.reply <- given
	known.State, known.question, known.reply = jobRunning, nil, nil
	j.save(known)
	j.note(known)
	return known.told(), nil
}

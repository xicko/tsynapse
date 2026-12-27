package unfinished

import (
	"context"
	"os"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type repository struct {
	path      string
	checkouts []git.Checkout
	tips      git.Tips
	isWhole   bool
	isRead    bool
}

type place struct {
	from        string
	commit      string
	committedAt time.Time
	isUnpushed  bool
	isOnlyHere  bool
	isReached   bool
	work        Work
}

func (r *repository) readTips(ctx context.Context, program git.Program) {
	if len(r.checkouts) == 0 {
		return
	}
	tips, err := program.Tips(ctx, r.checkouts[0].Path)
	r.tips, r.isRead = tips, err == nil
}

func (r *repository) places() (places []*place, more int64) {
	unpushed := slices.Clone(r.tips.Unpushed)
	for index, checkout := range r.checkouts {
		one := &place{
			from: checkout.Path, commit: checkout.Commit, isUnpushed: checkout.Commit != "" && checkout.Branch == "",
			isOnlyHere: !r.tips.HasRemote && index == 0 && checkout.Commit != "",
			work: Work{AgentUnfinishedWork: nodelink.AgentUnfinishedWork{
				Repository: r.path, Folder: checkout.Path, Branch: checkout.Branch, HasRemote: r.tips.HasRemote,
			}},
		}
		if at := slices.IndexFunc(unpushed, func(tip git.Tip) bool { return tip.Name == checkout.Branch }); at >= 0 {
			one.isUnpushed, one.committedAt, one.work.WasPushed = true, unpushed[at].CommittedAt, unpushed[at].WasPushed
			unpushed = slices.Delete(unpushed, at, at+1)
		}
		places = append(places, one)
	}
	if !r.tips.HasRemote || !r.isWhole {
		return places, 0
	}
	for _, tip := range unpushed[:min(len(unpushed), mostBranches)] {
		places = append(places, &place{
			from: r.checkouts[0].Path, commit: tip.Commit, committedAt: tip.CommittedAt, isUnpushed: true,
			work: Work{Mark: tip.Commit, AgentUnfinishedWork: nodelink.AgentUnfinishedWork{
				Repository: r.path, Branch: tip.Name, HasRemote: true, WasPushed: tip.WasPushed,
			}},
		})
	}
	return places, int64(max(len(unpushed)-mostBranches, 0))
}

func (p *place) count(ctx context.Context, program git.Program) {
	defer p.date()
	if ctx.Err() != nil {
		return
	}
	commits := int64(0)
	if p.isUnpushed && p.work.HasRemote {
		counted, err := program.CountUnpushed(ctx, p.from, p.commit)
		if err != nil {
			return
		}
		commits = counted
	}
	p.isUnpushed = p.isUnpushed && (commits > 0 || !p.work.HasRemote)
	if p.work.HasRemote {
		p.work.Commits = &commits
	}
	if p.isUnpushed && p.committedAt.IsZero() {
		p.committedAt, _ = program.CommittedAt(ctx, p.from, p.commit)
	}
	if p.work.Folder != "" {
		p.countFiles(ctx, program)
	}
	p.isReached = ctx.Err() == nil
}

func (p *place) countFiles(ctx context.Context, program git.Program) {
	ctx, cancel := context.WithTimeout(ctx, folderPatience)
	defer cancel()
	scratch, err := os.MkdirTemp("", scratchFolder)
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	found, err := program.LookForUncommitted(ctx, scratch, p.work.Folder)
	if err != nil {
		return
	}
	p.work.Files, p.work.ChangedAt, p.work.Mark = &found.Files, found.ChangedAt, found.Mark
}

func (p *place) date() {
	if p.isUnpushed && p.committedAt.After(p.work.ChangedAt) {
		p.work.ChangedAt = p.committedAt
	}
	if p.work.ChangedAt.IsZero() {
		p.work.ChangedAt, _ = repositories.LastChange(p.from)
	}
	p.work.ChangedAt = p.work.ChangedAt.UTC()
}

func (p *place) isUnfinished() bool {
	isMissed := p.work.Folder != "" && p.work.Files == nil && p.isReached
	return isMissed || p.isUnpushed && p.work.HasRemote || p.isOnlyHere || p.work.Files != nil && *p.work.Files > 0
}

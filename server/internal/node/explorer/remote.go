package explorer

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/node/private"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	windowsNames    = "windows"
	mostLinks       = 40
	mostLinksShown  = 500
	questionsAtOnce = 16
	linksPatience   = 2 * time.Second
)

var (
	windowsDrive = regexp.MustCompile(`^/?[A-Za-z]:`)
	shortName    = regexp.MustCompile(`~\d`)
)

type remote struct {
	servers.Session

	ctx context.Context
}

func onServer[Answer any](ctx context.Context, known *book, spot nodelink.ExplorerSpot, ask func(far remote) (Answer, error)) (Answer, error) {
	var none Answer
	server, err := known.find(spot.PlaceID)
	if err != nil {
		return none, err
	}
	var hasBegun atomic.Bool
	answer, err := through(ctx, spot, diskPatience, func() (Answer, error) {
		hasBegun.Store(true)
		hangs := time.AfterFunc(diskPatience, func() { known.pool.Drop(server.ID) })
		defer hangs.Stop()
		session, done, err := known.pool.Use(ctx, server)
		if err != nil {
			return none, err
		}
		defer done()
		return ask(remote{Session: session, ctx: ctx})
	})
	if err != nil && ctx.Err() != nil || errors.Is(err, errSlow) && !hasBegun.Load() {
		return none, err
	}
	if errors.Is(err, errSlow) {
		known.pool.Drop(server.ID)
		err = servers.ErrUnreachable
	}
	known.note(server, err)
	return answer, saidThere(err)
}

func (r remote) locate(spot nodelink.ExplorerSpot) (string, error) {
	inside, isPath := nodelink.ExplorerPathOnDisk(spot.Path)
	if !isPath || !r.isPossible(inside) {
		return "", errBadName
	}
	return path.Join(r.Root(), inside), nil
}

func (r remote) isPossible(inside string) bool {
	switch r.System() {
	case servers.Windows:
		return isPossibleOnWindows(inside)
	case servers.AnySystem:
		return !strings.Contains(inside, `\`)
	default:
		return true
	}
}

func above(full string) []string {
	all := []string{full}
	for full != "/" && full != "." {
		full = path.Dir(full)
		all = append(all, full)
	}
	slices.Reverse(all)
	return all
}

func (r remote) follow(full string) (string, error) {
	for range mostLinks {
		if r.System() != servers.Unix {
			if err := r.hasItsLongName(full); err != nil {
				return "", err
			}
		}
		link, err := r.firstLink(full)
		if err != nil || link == "" {
			return full, err
		}
		target, err := r.target(link)
		if err != nil {
			return "", err
		}
		full = path.Join(target, strings.TrimPrefix(full, link))
	}
	return "", errMissing
}

func (r remote) target(link string) (string, error) {
	target, err := r.Target(link)
	if err != nil {
		return "", err
	}
	if r.System() == servers.Windows {
		target = strings.TrimPrefix(strings.ReplaceAll(target, `\`, "/"), "//?/")
		drive := windowsDrive.FindString(target)
		inside := strings.Trim(strings.TrimPrefix(target, drive), "/")
		if strings.HasPrefix(target, "//") || !isPossibleOn(windowsNames, withoutDots(inside)) {
			return "", errMissing
		}
		if drive != "" && drive[0] != '/' {
			target = "/" + target
		}
	}
	if !path.IsAbs(target) {
		target = path.Join(path.Dir(link), target)
	}
	return target, nil
}

func withoutDots(inside string) string {
	return strings.Join(slices.DeleteFunc(strings.Split(inside, "/"), func(part string) bool { return part == "" || part == "." || part == ".." }), "/")
}

func (r remote) hasItsLongName(full string) error {
	for _, at := range above(full) {
		name := path.Base(at)
		if !shortName.MatchString(name) {
			continue
		}
		found, err := r.List(r.ctx, path.Dir(at))
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(found, func(one fs.FileInfo) bool { return strings.EqualFold(one.Name(), name) }) {
			return errMissing
		}
	}
	return nil
}

func (r remote) isOnlyTheWay(folder string) bool {
	return r.System() == servers.AnySystem && folder != r.Root() && strings.HasPrefix(r.Root(), strings.TrimSuffix(folder, "/")+"/")
}

func (r remote) firstLink(full string) (string, error) {
	folders := above(full)
	links := make([]bool, len(folders))
	closed := make([]bool, len(folders))
	problems := make([]error, len(folders))
	var asked errgroup.Group
	asked.SetLimit(questionsAtOnce)
	for index, folder := range folders {
		if isOurs(path.Base(folder)) {
			closed[index] = true
			continue
		}
		asked.Go(func() error {
			details, err := r.Look(folder)
			problems[index] = err
			links[index] = err == nil && details.Mode()&fs.ModeSymlink != 0
			return nil
		})
		asked.Go(func() error {
			closed[index] = holdsSettings(func(name string) (fs.FileInfo, error) { return r.Look(path.Join(folder, name)) })
			return nil
		})
	}
	_ = asked.Wait()
	for index, folder := range folders {
		switch {
		case links[index]:
			return folder, nil
		case closed[index]:
			return "", errOwnFolder
		case problems[index] != nil && (index == len(folders)-1 || !errors.Is(problems[index], fs.ErrPermission) && !r.isOnlyTheWay(folder)):
			return "", problems[index]
		}
	}
	return "", nil
}

func (r remote) reach(full string) (string, error) {
	if full == r.Root() {
		return r.follow(full)
	}
	folder, err := r.follow(path.Dir(full))
	if err != nil {
		return "", err
	}
	if isOurs(path.Base(full)) {
		return "", errOwnFolder
	}
	if r.System() != servers.Unix {
		if err := r.hasItsLongName(path.Join(folder, path.Base(full))); err != nil {
			return "", err
		}
	}
	return path.Join(folder, path.Base(full)), nil
}

func (r remote) list(ctx context.Context, asked nodelink.ExplorerList) (*list, error) {
	full, err := r.locate(asked.ExplorerSpot)
	if err != nil {
		return nil, err
	}
	real, err := r.follow(full)
	if err != nil {
		return nil, err
	}
	if details, err := r.Follow(real); err != nil {
		return nil, err
	} else if !details.IsDir() {
		return nil, errNoFolder
	}
	found, err := r.List(ctx, real)
	if err != nil {
		return nil, err
	}
	if len(found) > mostInFolder {
		return nil, errTooMany
	}
	found = slices.DeleteFunc(found, func(one fs.FileInfo) bool { return isOurs(one.Name()) })
	return listOf(asked, r.entries(real, found), !r.isListOfDrives(real)), nil
}

func (r remote) isListOfDrives(folder string) bool {
	return folder == "/" && r.System() == servers.Windows
}

func (r remote) entries(folder string, found []fs.FileInfo) []nodelink.ExplorerEntry {
	entries := make([]nodelink.ExplorerEntry, len(found))
	var links []int
	for index, one := range found {
		entries[index] = remoteEntry(one)
		if entries[index].Kind == kindLink && len(links) < mostLinksShown {
			links = append(links, index)
		}
	}
	for index, leadsTo := range r.lead(folder, found, links) {
		entries[index].LeadsTo = leadsTo
	}
	for index, entry := range entries {
		entries[index].IsArchive = isArchive(entry)
	}
	return entries
}

func (r remote) lead(folder string, found []fs.FileInfo, links []int) map[int]string {
	var mutex sync.Mutex
	known, isLate := map[int]string{}, false
	done := make(chan struct{})
	go func() {
		defer close(done)
		var asked errgroup.Group
		asked.SetLimit(questionsAtOnce)
		for _, index := range links {
			asked.Go(func() error {
				details, err := r.Follow(path.Join(folder, found[index].Name()))
				mutex.Lock()
				defer mutex.Unlock()
				if !isLate {
					known[index] = leadsTo(details, err)
				}
				return nil
			})
		}
		_ = asked.Wait()
	}()
	select {
	case <-done:
	case <-time.After(linksPatience):
	}
	mutex.Lock()
	defer mutex.Unlock()
	isLate = true
	return known
}

func leadsTo(details fs.FileInfo, err error) string {
	switch {
	case nodelink.HasCode(err, nodelink.CodeExplorerUnreachable):
		return ""
	case err != nil:
		return toNothing
	case details.IsDir():
		return kindFolder
	case details.Mode().IsRegular():
		return kindFile
	default:
		return toNothing
	}
}

func remoteEntry(details fs.FileInfo) nodelink.ExplorerEntry {
	entry := nodelink.ExplorerEntry{
		Name:       nodelink.ShownExplorerName(details.Name()),
		Kind:       kindOf(details.Mode()),
		IsHidden:   strings.HasPrefix(details.Name(), "."),
		IsReadOnly: details.Mode().Type()&fs.ModeSymlink == 0 && details.Mode().Perm()&anyWrite == 0,
	}
	if changed := details.ModTime().UTC(); changed.Unix() > 0 {
		entry.ChangedAt = &changed
	}
	if entry.Kind == kindFile {
		size := details.Size()
		entry.SizeBytes = &size
	}
	return entry
}

func (r remote) look(spot nodelink.ExplorerSpot) (nodelink.ExplorerDetails, error) {
	full, err := r.locate(spot)
	if err != nil {
		return nodelink.ExplorerDetails{}, err
	}
	real, err := r.reach(full)
	if err != nil {
		return nodelink.ExplorerDetails{}, err
	}
	details, err := r.Look(real)
	if err != nil {
		return nodelink.ExplorerDetails{}, err
	}
	told := nodelink.ExplorerDetails{ExplorerEntry: remoteEntry(details), Folder: nodelink.ShownExplorerName(path.Dir(full)), IsPrivate: private.IsPrivate(real)}
	if told.Kind == kindLink {
		if end, err := r.follow(full); err == nil {
			told.IsPrivate = private.IsPrivate(end)
		}
		if target, err := r.Target(real); err == nil {
			told.Target = nodelink.ShownExplorerName(target)
		}
		told.LeadsTo = leadsTo(r.Follow(real))
	}
	told.IsArchive = isArchive(told.ExplorerEntry)
	return told, nil
}

type farFile struct {
	servers.File

	real string
}

func (r remote) openFile(spot nodelink.ExplorerSpot) (farFile, fs.FileInfo, error) {
	full, err := r.locate(spot)
	if err != nil {
		return farFile{}, nil, err
	}
	real, err := r.follow(full)
	if err != nil {
		return farFile{}, nil, err
	}
	if details, err := r.Look(real); err != nil {
		return farFile{}, nil, err
	} else if !details.Mode().IsRegular() {
		return farFile{}, nil, errNoFile
	}
	opened, err := r.Open(real)
	if err != nil {
		return farFile{}, nil, err
	}
	details, err := opened.Stat()
	if err != nil {
		return farFile{}, nil, errors.Join(err, opened.Close())
	}
	return farFile{File: opened, real: real}, details, nil
}

func remoteVersion(details fs.FileInfo) string {
	return shortSum("%d %d", details.Size(), details.ModTime().UnixNano())
}

func (r remote) describeFile(spot nodelink.ExplorerSpot) (nodelink.ExplorerOpened, error) {
	opened, details, err := r.openFile(spot)
	if err != nil {
		return nodelink.ExplorerOpened{}, err
	}
	defer func() { _ = opened.Close() }()
	start := make([]byte, startBytes)
	first, err := opened.Part(0, min(startBytes, details.Size()))
	if err != nil {
		return nodelink.ExplorerOpened{}, err
	}
	defer func() { _ = first.Close() }()
	read, err := io.ReadFull(first, start)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nodelink.ExplorerOpened{}, err
	}
	return nodelink.ExplorerOpened{Name: nodelink.ShownExplorerName(path.Base(spot.Path)), SizeBytes: details.Size(), Version: remoteVersion(details), Start: start[:read], IsPrivate: private.IsPrivate(opened.real)}, nil
}

type lent struct {
	servers.File

	part    io.ReadCloser
	details fs.FileInfo
	real    string
	done    func()
}

func (l lent) Close() error {
	defer l.done()
	if l.part == nil {
		return l.File.Close()
	}
	return errors.Join(l.part.Close(), l.File.Close())
}

type handover[Content io.Closer] struct {
	mutex  sync.Mutex
	isLeft bool
	ready  *Content
}

func (h *handover[Content]) offer(content Content) (Content, error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.isLeft {
		var none Content
		return none, errors.Join(errSlow, content.Close())
	}
	h.ready = &content
	return content, nil
}

func (h *handover[Content]) leave() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.isLeft = true
	if h.ready != nil {
		_ = (*h.ready).Close()
	}
}

func handedOver[Content io.Closer](open func(hand *handover[Content]) (Content, error)) (Content, error) {
	var hand handover[Content]
	content, err := open(&hand)
	if err != nil {
		hand.leave()
	}
	return content, err
}

func (b *book) borrow(ctx context.Context, spot nodelink.ExplorerSpot, begin func(opened farFile, details fs.FileInfo) (io.ReadCloser, error)) (lent, error) {
	server, err := b.find(spot.PlaceID)
	if err != nil {
		return lent{}, err
	}
	return handedOver(func(hand *handover[lent]) (lent, error) {
		return onServer(ctx, b, spot, func(remote) (lent, error) {
			session, done, err := b.pool.Use(ctx, server)
			if err != nil {
				return lent{}, err
			}
			opened, details, err := remote{Session: session, ctx: ctx}.openFile(spot)
			if err != nil {
				done()
				return lent{}, err
			}
			part, err := begin(opened, details)
			if err != nil {
				done()
				return lent{}, errors.Join(err, opened.Close())
			}
			return hand.offer(lent{File: opened, part: part, details: details, real: opened.real, done: done})
		})
	})
}

func (e *Executor) readServer(ctx context.Context, asked nodelink.ExplorerRead) error {
	content, err := e.book.borrow(ctx, asked.ExplorerSpot, func(opened farFile, details fs.FileInfo) (io.ReadCloser, error) {
		if remoteVersion(details) != asked.Version || details.Size()-asked.Offset < asked.Length {
			return nil, errChanged
		}
		return opened.Part(asked.Offset, asked.Length)
	})
	if err != nil {
		return err
	}
	return e.sender.send(content, content.part, asked)
}

package explorer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const piecePatience = 3 * time.Minute

type delivered func(ctx context.Context) (io.ReadCloser, error)

func (e *Executor) admit(ctx context.Context, asked nodelink.ExplorerAdmit) (any, error) {
	if asked.SenderID == "" || asked.Key == "" {
		return nil, errInvalid
	}
	if isServer(asked.To.PlaceID) {
		return nil, errOnlyDisks
	}
	real, err := through(ctx, asked.To, diskPatience, func() (string, error) {
		real, err := e.computer.target(ctx, asked.To)
		if err == nil && !mayWrite(real) {
			err = errDenied
		}
		return real, err
	})
	if err != nil {
		return nil, err
	}
	id, err := e.guests.admit(asked)
	return nodelink.ExplorerGuest{ID: id, Folder: nodelink.ShownExplorerName(filepath.ToSlash(real))}, explained(err)
}

func (e *Executor) visitFromHub(ctx context.Context, asked nodelink.ExplorerVisit) (any, error) {
	return e.visit(ctx, asked, func(ctx context.Context) (io.ReadCloser, error) {
		if asked.Ticket == "" || strings.Contains(asked.Ticket, "/") {
			return nil, errInvalid
		}
		answer, err := e.sender.post(ctx, node.Call{Method: http.MethodGet, Path: ticketsPath + asked.Ticket})
		if err != nil {
			return nil, errors.Join(errBrokeOff, err)
		}
		if answer.StatusCode != http.StatusOK {
			return nil, errors.Join(errBrokeOff, answer.Body.Close())
		}
		return answer.Body, nil
	})
}

func (e *Executor) visit(ctx context.Context, asked nodelink.ExplorerVisit, content delivered) (nodelink.ExplorerSeen, error) {
	known, err := e.guests.find(asked.Guest, asked.SenderID)
	if err != nil {
		return nodelink.ExplorerSeen{}, err
	}
	patience := diskPatience
	if asked.Do == nodelink.VisitPut {
		patience = piecePatience
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	seen, err := through(ctx, known.To, patience, func() (nodelink.ExplorerSeen, error) {
		release, err := known.takeTurn(ctx)
		if err != nil {
			return nodelink.ExplorerSeen{}, err
		}
		defer release()
		return e.serveGuest(ctx, known, asked, content)
	})
	return seen, saidAcross(err)
}

func (e *Executor) serveGuest(ctx context.Context, known *guest, asked nodelink.ExplorerVisit, content delivered) (nodelink.ExplorerSeen, error) {
	var none nodelink.ExplorerSeen
	switch asked.Do {
	case nodelink.VisitDrop:
		return none, e.dropHalf(ctx, known)
	case nodelink.VisitLeave:
		if err := e.dropHalf(ctx, known); err != nil {
			return none, err
		}
		e.guests.forget(known)
		return none, nil
	}
	folder, err := e.folderOf(ctx, known, asked.Folder)
	if err != nil {
		return none, err
	}
	defer func() { _ = folder.Close() }()
	if asked.Do == nodelink.VisitPut {
		if err := e.guests.announceHalf(known, asked.Folder); err != nil {
			return none, err
		}
		return none, folder.put(ctx, known.half(), asked, content)
	}
	name, err := nameFrom(asked)
	if err != nil {
		return none, err
	}
	switch asked.Do {
	case nodelink.VisitLook:
		details, err := folder.Lstat(name)
		if err != nil {
			return none, err
		}
		return nodelink.ExplorerSeen{Mode: uint32(details.Mode()), SizeBytes: details.Size(), ChangedAt: details.ModTime()}, nil
	case nodelink.VisitMake:
		if err := folder.Mkdir(name); err != nil {
			return none, asNewName(err)
		}
		return none, folder.lasts(asked)
	case nodelink.VisitDress:
		details, err := folder.Lstat(name)
		if err == nil && !details.IsDir() {
			err = errNoFolder
		}
		if err == nil {
			folder.Dress(name, fs.FileMode(asked.Mode).Perm()&^noForeignWrite|alwaysMineInside, asked.ChangedAt)
		}
		return none, err
	case nodelink.VisitSettle:
		if err := folder.Settle(known.half(), name, asked.Replaces); err != nil {
			return none, asNewName(err)
		}
		return none, folder.lasts(asked)
	default:
		return none, errNoSuchWork
	}
}

func nameFrom(asked nodelink.ExplorerVisit) (string, error) {
	if asked.Name == "" && asked.Do == nodelink.VisitLook {
		return ".", nil
	}
	name, isPath := nodelink.ExplorerPathOnDisk(asked.Name)
	if !isPath || !nodelink.IsExplorerName(asked.Name) || !isPossibleHere(name) {
		return "", errBadName
	}
	if isNameOfOurs(name) {
		return "", errOurName
	}
	return name, nil
}

func (e *Executor) folderOf(ctx context.Context, known *guest, inside string) (onDisk, error) {
	path, isPath := nodelink.ExplorerPathOnDisk(inside)
	if !isPath || !isPossibleHere(path) {
		return onDisk{}, errBadName
	}
	real, err := e.computer.target(ctx, known.To)
	if err != nil {
		return onDisk{}, err
	}
	at, err := e.computer.openDisk(real)
	if err != nil || path == "" {
		return at, err
	}
	for name := range strings.SplitSeq(path, "/") {
		if isOurs(name) {
			return onDisk{}, errors.Join(errOwnFolder, at.Close())
		}
		details, err := at.Lstat(name)
		if err == nil && !details.IsDir() {
			err = errMoved
		}
		var next onDisk
		if err == nil {
			next, err = at.enter(name, details)
		}
		_ = at.Close()
		if err != nil {
			return onDisk{}, err
		}
		at = next
	}
	return at, nil
}

func (o onDisk) lasts(asked nodelink.ExplorerVisit) error {
	if !asked.IsLasting {
		return nil
	}
	return syncFolder(o.Root)
}

func (o onDisk) put(ctx context.Context, half string, asked nodelink.ExplorerVisit, content delivered) error {
	if asked.Offset < 0 || asked.Length < 0 || asked.Length > nodelink.LargestExplorerPiece {
		return errInvalid
	}
	file, err := o.openHalf(half, asked.Offset)
	if err != nil {
		return err
	}
	err = o.pourPiece(ctx, file, asked, content)
	if err == nil && (asked.IsLasting || !asked.IsEnd) {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err == nil && asked.IsEnd {
		o.Dress(half, fs.FileMode(asked.Mode).Perm()&^noForeignWrite|alwaysMine, asked.ChangedAt)
	}
	return err
}

func (o onDisk) openHalf(half string, offset int64) (*os.File, error) {
	if offset == 0 {
		if err := removed(o, half); err != nil {
			return nil, err
		}
		return o.Root.OpenFile(half, os.O_CREATE|os.O_EXCL|os.O_WRONLY, partMode)
	}
	details, err := o.Root.Lstat(half)
	if errors.Is(err, fs.ErrNotExist) || err == nil && (!details.Mode().IsRegular() || details.Size() < offset) {
		return nil, errHalfGone
	}
	if err != nil {
		return nil, err
	}
	file, err := o.Root.OpenFile(half, os.O_WRONLY, partMode)
	if err != nil {
		return nil, err
	}
	err = file.Truncate(offset)
	if err == nil {
		_, err = file.Seek(offset, io.SeekStart)
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func (o onDisk) pourPiece(ctx context.Context, file *os.File, asked nodelink.ExplorerVisit, content delivered) error {
	if asked.Length == 0 {
		return nil
	}
	arriving, err := content(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = arriving.Close() }()
	sum := sha256.New()
	said := &heard{from: io.LimitReader(arriving, asked.Length)}
	count, err := io.CopyBuffer(struct{ io.Writer }{io.MultiWriter(file, sum)}, said, make([]byte, copyBuffer))
	switch {
	case said.err != nil:
		return errors.Join(errBrokeOff, said.err)
	case err != nil:
		return err
	case count != asked.Length || hex.EncodeToString(sum.Sum(nil)) != asked.SHA256:
		return errBrokeOff
	default:
		return nil
	}
}

type heard struct {
	from io.Reader
	err  error
}

func (h *heard) Read(into []byte) (int, error) {
	count, err := h.from.Read(into)
	if err != nil && !errors.Is(err, io.EOF) {
		h.err = err
	}
	return count, err
}

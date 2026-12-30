package explorer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding"
	"errors"
	"hash"
	"io"
	"io/fs"
	"os"
	"time"
)

const (
	usualPiece = 64 << 20
	endOfPart  = 1 << 20
	endOfRead  = 64 << 10
	samples    = 32
	sampleSize = 64 << 10
)

var errOtherPart = errors.New("the half file is not the start of this one")

type half struct {
	Part      string    `json:"part"`
	Key       string    `json:"key"`
	Size      int64     `json:"size"`
	ChangedAt time.Time `json:"changedAt"`
	At        int64     `json:"at,omitempty"`
	Sum       []byte    `json:"sum,omitempty"`
}

type start struct {
	at     int64
	end    []byte
	sum    []byte
	length int64
}

func (s start) follows(content io.Reader) error {
	there := make([]byte, len(s.end))
	if _, err := io.ReadFull(content, there); errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return errOtherPart
	} else if err != nil {
		return err
	}
	if !bytes.Equal(there, s.end) {
		return errOtherPart
	}
	return nil
}

func (w *worker) keepHalf(known *half) error {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	w.job.Half = known
	return w.jobs.store.save(w.job.record)
}

func (w *worker) isHalf(one load) bool {
	known := w.job.Half
	return known != nil && known.Part == one.into.At(w.partName()) && known.Key == one.contentKey() && known.Size == one.details.Size() && known.ChangedAt.Equal(one.details.ModTime())
}

func (w *worker) dropHalf(into shelf) error {
	if w.job.Half == nil {
		return nil
	}
	if err := into.RemoveAt(w.job.Half.Part); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return w.keepHalf(nil)
}

func (w *worker) leaveNoHalf(into shelf) {
	if w.mustStop() {
		return
	}
	if err := w.dropHalf(into); err != nil {
		w.fail("", err)
	}
}

func (l load) contentKey() string {
	if from, isIn := l.folder.(packedShelf); isIn {
		return l.key() + "\n" + from.version
	}
	return l.key()
}

func (w *worker) keepsHalf(err error) bool {
	return w.job.Half != nil && (isCut(err) || w.ctx.Err() != nil) && !w.isStopped()
}

func (w *worker) isStopped() bool {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	return w.job.isOver
}

func (w *worker) isLarge(one load) bool { return one.details.Size() > w.jobs.piece }

func (w *worker) startOf(one load, part string, hasTried bool) (start, error) {
	known := w.job.Half
	if known == nil {
		if hasTried {
			return start{}, removed(one.into, part)
		}
		return start{}, nil
	}
	there, err := one.into.Lstat(part)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return start{}, err
	}
	if err != nil || !w.isHalf(one) || known.At <= 0 || there.Size() < known.At || there.Size() > known.Size {
		return start{}, w.dropHalf(one.into)
	}
	length := min(known.At, endOfPart, w.jobs.piece)
	end, err := readRange(one.into, part, there, known.At-length, length)
	return start{at: known.At, end: end, sum: known.Sum}, err
}

func readRange(folder shelf, name string, seen fs.FileInfo, at, length int64) ([]byte, error) {
	content, err := folder.Read(name, seen, start{at: at, length: length})
	if err != nil {
		return nil, err
	}
	found := make([]byte, length)
	_, err = io.ReadFull(content, found)
	return found, errors.Join(err, content.Close())
}

func sumFrom(state []byte) (hash.Hash, error) {
	sum := sha256.New()
	if state == nil {
		return sum, nil
	}
	known, isKept := sum.(encoding.BinaryUnmarshaler)
	if !isKept {
		return nil, errors.ErrUnsupported
	}
	return sum, known.UnmarshalBinary(state)
}

func stateOfSum(sum hash.Hash) ([]byte, error) {
	kept, isKept := sum.(encoding.BinaryMarshaler)
	if !isKept {
		return nil, errors.ErrUnsupported
	}
	return kept.MarshalBinary()
}

func (w *worker) keepUpTo(one load, at int64, sum hash.Hash) {
	state, err := stateOfSum(sum)
	if err == nil {
		err = w.keepHalf(&half{Part: one.into.At(w.partName()), Key: one.contentKey(), Size: one.details.Size(), ChangedAt: one.details.ModTime(), At: at, Sum: state})
	}
	if err != nil {
		w.jobs.logger.Warn("how far a file is was not stored, so it may begin again", "reason", err)
	}
}

type untilEnd struct {
	ctx  context.Context
	from io.Reader
}

func (u untilEnd) Read(into []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.from.Read(into)
}

func (w *worker) isPutTogether(one load, part string, began int64, sum hash.Hash) error {
	there, err := one.into.Lstat(part)
	if err != nil {
		return err
	}
	if there.Size() != one.details.Size() {
		return errOtherPart
	}
	if _, isHere := one.into.(onDisk); isHere || w.moves() || isPacked(one.folder) {
		return w.hasSum(one.into, part, there, sum.Sum(nil))
	}
	return w.hasSamples(one, part, there, began)
}

func (w *worker) hasSum(folder shelf, name string, seen fs.FileInfo, wanted []byte) error {
	content, err := folder.Read(name, seen, start{})
	if err != nil {
		return err
	}
	found := sha256.New()
	_, err = io.CopyBuffer(struct{ io.Writer }{found}, untilEnd{ctx: w.ctx, from: content}, make([]byte, copyBuffer))
	if err = errors.Join(err, content.Close()); err == nil && !bytes.Equal(found.Sum(nil), wanted) {
		err = errOtherPart
	}
	return err
}

func (w *worker) hasSamples(one load, part string, there fs.FileInfo, began int64) error {
	size := one.details.Size()
	length := min(size, sampleSize, w.jobs.piece/samples)
	places := []int64{max(0, began-length), min(began, size-length)}
	for index := range int64(samples) {
		places = append(places, (size-length)/(samples-1)*index)
	}
	places = append(places, size-length)
	for _, at := range places {
		if err := w.ctx.Err(); err != nil {
			return err
		}
		wanted, err := readRange(one.folder, one.name, one.details, at, length)
		if err != nil {
			return err
		}
		found, err := readRange(one.into, part, there, at, length)
		if err != nil {
			return err
		}
		if !bytes.Equal(wanted, found) {
			return errOtherPart
		}
	}
	return nil
}

func (w *worker) reopen(one load, from *os.File, into *os.Root, part string) (to *os.File, same int64, err error) {
	if !w.isHalf(one) {
		return nil, 0, nil
	}
	to, err = into.OpenFile(part, os.O_RDWR, partMode)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, 0, nil
	case errors.Is(err, fs.ErrPermission):
		return nil, 0, into.Remove(part)
	case err != nil:
		return nil, 0, err
	}
	if same, err = w.sameStart(from, to); err == nil {
		err = to.Truncate(same)
	}
	for _, file := range []*os.File{from, to} {
		if err == nil {
			_, err = file.Seek(same, io.SeekStart)
		}
	}
	return to, same, err
}

func (w *worker) sameStart(one, other io.Reader) (same int64, err error) {
	wanted, found := make([]byte, copyBuffer), make([]byte, copyBuffer)
	for {
		if err := w.ctx.Err(); err != nil {
			return same, err
		}
		count, err := io.ReadFull(other, found)
		isEnd := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
		if err != nil && !isEnd {
			return same, err
		}
		if _, err := io.ReadFull(one, wanted[:count]); errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return same, nil
		} else if err != nil {
			return same, err
		}
		if !bytes.Equal(wanted[:count], found[:count]) {
			return same, nil
		}
		same += int64(count)
		w.moved(int64(count))
		if isEnd {
			return same, nil
		}
	}
}

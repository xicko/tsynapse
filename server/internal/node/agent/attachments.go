package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	attachmentFolder  = "attachments"
	arrivingName      = ".arriving"
	attachmentsAtMost = 20
	attachmentLimit   = 50 << 20
	foldersAtMost     = 1000
	hubSilence        = 30 * time.Second
)

var (
	errHubSilent   = errors.New("the hub sent nothing for too long")
	errOtherBytes  = errors.New("the content is not what the hub announced")
	errNotFetched  = nodelink.Errorf(nodelink.CodeUnavailable, "the computer could not get the pictures and files from the hub, try again in a moment")
	errNotOnTheHub = nodelink.Errorf(nodelink.CodeInternal, "a picture or a file is no longer on the hub, add it again")
	errNoFolder    = nodelink.Errorf(nodelink.CodeInternal, "the computer could not store the pictures and files")
)

type attached struct {
	id        string
	path      string
	mediaType string
	size      int64
}

type prompt struct {
	id        string
	begins    bool
	text      string
	attached  []attached
	messageID string
	afterTurn bool
	preface   string
	again     bool
	taken     func() error
}

func (p prompt) take() error {
	if p.taken == nil {
		return nil
	}
	return p.taken()
}

func (p prompt) ids() []string {
	ids := make([]string, 0, len(p.attached))
	for _, file := range p.attached {
		ids = append(ids, file.id)
	}
	return ids
}

type fetcher func(ctx context.Context, attachmentID string) (*http.Response, error)

type attachments struct {
	state  *os.Root
	base   string
	fetch  fetcher
	silent time.Duration
	logger *slog.Logger

	mutex sync.Mutex
	used  map[string]time.Time
}

func openAttachments(state *os.Root, directory string, fetch fetcher, logger *slog.Logger) (*attachments, error) {
	if err := state.MkdirAll(attachmentFolder, 0o700); err != nil {
		return nil, fmt.Errorf("create the folder for attachments: %w", err)
	}
	base, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, fmt.Errorf("find the folder for attachments: %w", err)
	}
	return &attachments{state: state, base: base, fetch: fetch, silent: hubSilence, logger: logger, used: map[string]time.Time{}}, nil
}

func (a *attachments) folderOf(sessionID string) string {
	return filepath.Join(a.base, attachmentFolder, sessionID)
}

func (a *attachments) collect(ctx context.Context, sessionID string, wanted []nodelink.AgentAttachment) ([]attached, error) {
	if len(wanted) == 0 {
		return nil, nil
	}
	if len(wanted) > attachmentsAtMost || slices.ContainsFunc(wanted, isInvalid) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the attachments are not valid")
	}
	a.use(sessionID)
	defer a.use(sessionID)
	found := make([]attached, 0, len(wanted))
	for _, attachment := range wanted {
		name, err := a.keep(ctx, path.Join(attachmentFolder, sessionID, attachment.ID), attachment)
		if err != nil {
			a.logger.Warn("an attachment did not arrive", "session", sessionID, "attachment", attachment.ID, "error", withoutPath(err))
			return nil, refusalFor(err)
		}
		found = append(found, attached{
			id:        attachment.ID,
			path:      filepath.Join(a.folderOf(sessionID), attachment.ID, name),
			mediaType: attachment.MediaType,
			size:      attachment.SizeBytes,
		})
	}
	return found, nil
}

func isInvalid(attachment nodelink.AgentAttachment) bool {
	sum, err := hex.DecodeString(attachment.SHA256)
	return !isPlainID(attachment.ID) || err != nil || len(sum) != sha256.Size || attachment.SizeBytes < 1 || attachment.SizeBytes > attachmentLimit
}

func isPlainID(text string) bool {
	id, err := uuid.Parse(text)
	return err == nil && id.String() == text
}

func (a *attachments) use(sessionID string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.used[sessionID] = time.Now()
}

func (a *attachments) keep(ctx context.Context, folder string, wanted nodelink.AgentAttachment) (string, error) {
	if err := a.state.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	names := filename.Candidates(wanted.Name)
	for _, name := range names {
		if a.matches(path.Join(folder, name), wanted) {
			return name, nil
		}
	}
	arriving := path.Join(folder, arrivingName)
	if err := a.download(ctx, arriving, wanted); err != nil {
		return "", errors.Join(err, a.drop(arriving))
	}
	var failures []error
	for _, name := range names {
		err := a.state.Rename(arriving, path.Join(folder, name))
		if err == nil {
			return name, nil
		}
		failures = append(failures, err)
	}
	return "", errors.Join(append(failures, a.drop(arriving))...)
}

func (a *attachments) drop(name string) error {
	if err := a.state.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (a *attachments) matches(name string, wanted nodelink.AgentAttachment) bool {
	file, err := a.state.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	digest := sha256.New()
	size, err := io.Copy(digest, io.LimitReader(file, wanted.SizeBytes+1))
	return err == nil && size == wanted.SizeBytes && hex.EncodeToString(digest.Sum(nil)) == wanted.SHA256
}

func (a *attachments) download(ctx context.Context, name string, wanted nodelink.AgentAttachment) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	silence := time.AfterFunc(a.silent, func() { cancel(errHubSilent) })
	defer silence.Stop()
	response, err := a.fetch(ctx, wanted.ID)
	if err != nil {
		return errors.Join(errNotFetched, err, context.Cause(ctx))
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusNotFound:
		return errNotOnTheHub
	case response.StatusCode != http.StatusOK:
		return fmt.Errorf("%w: the hub answered with %d", errNotFetched, response.StatusCode)
	}
	file, err := a.state.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	digest := sha256.New()
	content := &watchedReader{source: response.Body, heard: func() { silence.Reset(a.silent) }}
	size, err := io.Copy(io.MultiWriter(file, digest), io.LimitReader(content, wanted.SizeBytes+1))
	closing := file.Close()
	switch {
	case content.failure != nil:
		return errors.Join(errNotFetched, content.failure, context.Cause(ctx))
	case err != nil:
		return err
	case closing != nil:
		return closing
	case size != wanted.SizeBytes || hex.EncodeToString(digest.Sum(nil)) != wanted.SHA256:
		return errors.Join(errNotFetched, errOtherBytes)
	}
	return nil
}

type watchedReader struct {
	source  io.Reader
	heard   func()
	failure error
}

func (r *watchedReader) Read(target []byte) (int, error) {
	count, err := r.source.Read(target)
	if count > 0 {
		r.heard()
	}
	if err != nil && !errors.Is(err, io.EOF) {
		r.failure = err
	}
	return count, err
}

func refusalFor(err error) error {
	for _, refusal := range []error{errNotFetched, errNotOnTheHub} {
		if errors.Is(err, refusal) {
			return refusal
		}
	}
	return errNoFolder
}

func withoutPath(err error) error {
	var pathError *fs.PathError
	var linkError *os.LinkError
	switch {
	case errors.As(err, &pathError):
		return pathError.Err
	case errors.As(err, &linkError):
		return linkError.Err
	default:
		return err
	}
}

func (a *attachments) kept() []string {
	entries, err := fs.ReadDir(a.state.FS(), attachmentFolder)
	if err != nil {
		a.logger.Warn("list the sessions with attachments", "error", withoutPath(err))
	}
	var sessions []string
	for _, entry := range entries {
		if entry.IsDir() && isPlainID(entry.Name()) && len(sessions) < foldersAtMost {
			sessions = append(sessions, entry.Name())
		}
	}
	return sessions
}

func (a *attachments) forget(sessionID string, unusedSince time.Time) error {
	if !isPlainID(sessionID) {
		return nodelink.Errorf(nodelink.CodeInvalid, "the session id is not valid")
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.used[sessionID].After(unusedSince) {
		return nil
	}
	if err := a.state.RemoveAll(path.Join(attachmentFolder, sessionID)); err != nil {
		return fmt.Errorf("remove the attachments of a session: %w", withoutPath(err))
	}
	delete(a.used, sessionID)
	return nil
}

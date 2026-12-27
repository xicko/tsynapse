package agent

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/papers"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	nameTitleLimit = 200

	mostNames    = 20
	namesWithin  = 2 * time.Second
	namesKeyFile = "names.key"
	namesKeySize = 32
)

var (
	namedInAnswer = regexp.MustCompile("(?i)" +
		`\]\(<([^>\n]+?\.(?:html?|md|markdown)(?:#[^>\n]*)?)>\)` +
		`|\]\(([^)\s]+?\.(?:html?|md|markdown)(?:#[^)\s]*)?)(?::\d+)?\)` +
		"|`([^`\n]+?\\.(?:html?|md|markdown))`" +
		"|(?:^|[\\s(\"'*])((?:file://|~?/|[a-z]:[\\\\/])[^\\s<>\"'`|()*]+?\\.(?:html?|md|markdown))(?:[\\s)\"'*,;:!?]|\\.(?:\\s|$)|$)")
	otherScheme = regexp.MustCompile(`(?i)^[a-z][a-z\d+.-]+:`)
)

type nameSeals struct {
	once sync.Once
	key  []byte
}

func (n *nameSeals) of(state *os.Root, sessionID, path string) string {
	n.once.Do(func() { n.key = namesKey(state) })
	sum := hmac.New(sha256.New, n.key)
	sum.Write([]byte(sessionID + "\x00" + path))
	return hex.EncodeToString(sum.Sum(nil))
}

func namesKey(state *os.Root) []byte {
	if state != nil {
		if key, err := state.ReadFile(namesKeyFile); err == nil && len(key) == namesKeySize {
			return key
		}
	}
	key := make([]byte, namesKeySize)
	_, _ = rand.Read(key)
	if state != nil {
		_ = state.WriteFile(namesKeyFile, key, 0o600)
	}
	return key
}

func addressesIn(answer string) []string {
	var addresses []string
	for _, found := range namedInAnswer.FindAllStringSubmatch(answer, -1) {
		address := strings.Join(found[1:], "")
		isElsewhere := otherScheme.MatchString(address) && !strings.HasPrefix(strings.ToLower(address), fileAddress) && !filepath.IsAbs(filepath.FromSlash(address))
		if !isElsewhere && len(address) <= addressLimit && !slices.Contains(addresses, address) {
			addresses = append(addresses, address)
		}
	}
	return addresses[:min(len(addresses), mostNames)]
}

func (e *Executor) filesNamed(ctx context.Context, asked *session, answer string) []nodelink.AgentNamedFile {
	ctx, cancel := within(ctx, namesWithin)
	defer cancel()
	var named []nodelink.AgentNamedFile
	for _, address := range addressesIn(answer) {
		if file, isWritten := e.fileNamed(ctx, asked, address); isWritten {
			named = append(named, file)
		}
	}
	return named
}

func (e *Executor) fileNamed(ctx context.Context, asked *session, address string) (file nodelink.AgentNamedFile, isWritten bool) {
	folders := []string{asked.directory}
	for _, named := range pageFiles.pathsNamed(address) {
		if isOnNetwork(folders, named) {
			continue
		}
		path, err := filepath.EvalSymlinks(inFolder(folders, named))
		if err != nil {
			continue
		}
		details, err := os.Stat(path)
		if err != nil || !details.Mode().IsRegular() || details.ModTime().Before(asked.begunAt) || e.isOfRepository(ctx, path) {
			continue
		}
		content, err := readNamed(path)
		if err != nil {
			continue
		}
		sum := sha256.Sum256(content)
		return nodelink.AgentNamedFile{
			Address: address,
			Path:    path,
			Title:   shorten.Counted(papers.Title(bytes.NewReader(content), papers.IsMarkdown(path)), nameTitleLimit),
			Sha256:  hex.EncodeToString(sum[:]),
			Seal:    e.seals.of(e.state, asked.id, path),
		}, true
	}
	return nodelink.AgentNamedFile{}, false
}

func (e *Executor) isOfRepository(ctx context.Context, path string) bool {
	program, err := e.git(ctx)
	if err != nil {
		return false
	}
	isOwn, err := program.IsFileOfRepository(ctx, path)
	return isOwn || err != nil
}

func readNamed(path string) ([]byte, error) {
	return pageFiles.readFrom([]string{filepath.Dir(path)}, path)
}

func (e *Executor) readSealed(wanted nodelink.AgentPageWanted) ([]byte, error) {
	if wanted.Seal == "" || !hmac.Equal([]byte(wanted.Seal), []byte(e.seals.of(e.state, wanted.SessionID, wanted.Path))) {
		return nil, errPageElsewhere
	}
	path, err := filepath.EvalSymlinks(wanted.Path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, errPageGone
	case err != nil || path != wanted.Path:
		return nil, errPageElsewhere
	}
	return readNamed(path)
}

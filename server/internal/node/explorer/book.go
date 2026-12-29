package explorer

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	kindServer    = "server"
	serverPrefix  = kindServer + ":"
	passwordsFile = "explorer-servers.json"
	mostServers   = 50
	highestPort   = 65535

	stateLogin       = "login"
	stateChangedKey  = "changed_key"
	stateUnknownKey  = "unknown_key"
	stateUnreachable = "unreachable"
)

var serverAbilities = []string{"links", "write"}

type book struct {
	folder *os.Root
	pool   *servers.Pool

	mutex    sync.Mutex
	all      []servers.Server
	problems map[string]error
}

func isServer(placeID string) bool {
	return strings.HasPrefix(placeID, serverPrefix)
}

func openBook(folder string, pool *servers.Pool) (*book, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open the folder for the servers of the explorer: %w", err)
	}
	made := &book{folder: root, pool: pool, problems: map[string]error{}}
	content, err := root.ReadFile(passwordsFile)
	if err == nil {
		err = json.Unmarshal(content, &made.all)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, errors.Join(fmt.Errorf("read the servers of the explorer: %w", err), root.Close())
	}
	return made, nil
}

func (b *book) close() {
	b.pool.Close()
	_ = b.folder.Close()
}

func (b *book) find(placeID string) (servers.Server, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for _, one := range b.all {
		if serverPrefix+one.ID == placeID {
			return one, nil
		}
	}
	return servers.Server{}, errGone
}

func (b *book) places() []nodelink.ExplorerPlace {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	shown := make([]nodelink.ExplorerPlace, 0, len(b.all))
	for _, one := range b.all {
		shown = append(shown, b.place(one))
	}
	return shown
}

func (b *book) place(server servers.Server) nodelink.ExplorerPlace {
	told := nodelink.ExplorerPlace{
		ID: serverPrefix + server.ID, Kind: kindServer, Name: server.Name, Server: server.Kind, State: stateReady, Can: serverAbilities,
		Address: &nodelink.ExplorerAddress{Host: server.Host, Port: server.Port, Login: server.Login, Folder: server.Folder, IsEncrypted: server.IsEncrypted},
	}
	if problem := b.problems[server.ID]; problem != nil {
		told.State, told.Reason = cmp.Or(stateOf(problem), stateReady), reasonOf(problem)
		if told.State == stateUnknownKey {
			told.State = stateChangedKey
		}
	}
	return told
}

func stateOf(err error) string {
	var key *servers.KeyError
	switch {
	case errors.As(err, &key) && !key.IsChanged:
		return stateUnknownKey
	case nodelink.HasCode(err, nodelink.CodeExplorerChangedKey):
		return stateChangedKey
	case nodelink.HasCode(err, nodelink.CodeExplorerLogin):
		return stateLogin
	case nodelink.HasCode(err, nodelink.CodeExplorerUnreachable):
		return stateUnreachable
	default:
		return ""
	}
}

func reasonOf(err error) string {
	if known, isKnown := errors.AsType[*nodelink.Error](explained(err)); isKnown {
		return known.Message
	}
	return ""
}

func (b *book) note(server servers.Server, err error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if stateOf(err) == "" {
		delete(b.problems, server.ID)
		return
	}
	b.problems[server.ID] = err
}

func changed[Value comparable](into *Value, asked *Value) bool {
	if asked == nil || *asked == *into {
		return false
	}
	*into = *asked
	return true
}

func (b *book) merged(asked nodelink.ExplorerServer) (made servers.Server, isOtherwise bool, err error) {
	made = servers.Server{ID: strings.ToLower(rand.Text()), IsEncrypted: true}
	if asked.PlaceID != "" {
		if made, err = b.find(asked.PlaceID); err != nil {
			return made, false, err
		}
	}
	hadPassword := made.Password != ""
	changed(&made.Name, asked.Name)
	isElsewhere := changed(&made.Kind, asked.Server)
	isElsewhere = changed(&made.Host, asked.Host) || isElsewhere
	isElsewhere = changed(&made.Port, asked.Port) || isElsewhere
	if isElsewhere {
		made.Fingerprint, made.KeyType = "", ""
	}
	isElsewhere = changed(&made.Login, asked.Login) || isElsewhere
	isElsewhere = changed(&made.IsEncrypted, asked.IsEncrypted) || isElsewhere
	if isElsewhere && hadPassword && asked.Password == nil {
		return made, false, errOldPassword
	}
	isOtherwise = changed(&made.Password, asked.Password) || isElsewhere
	isOtherwise = changed(&made.Folder, asked.Folder) || isOtherwise
	if trusted := asked.TrustFingerprint; trusted != "" && trusted != made.Fingerprint {
		if hadPassword && asked.Password == nil {
			return made, false, errOldPassword
		}
		made.Fingerprint, made.KeyType, isOtherwise = trusted, "", true
	}
	made.Host = strings.TrimSuffix(strings.TrimPrefix(made.Host, "["), "]")
	made.Name = cmp.Or(strings.TrimSpace(made.Name), made.Host)
	if !isAddress(made.Host) || made.Port < 0 || made.Port > highestPort {
		return made, false, errNoAddress
	}
	return made, isOtherwise || asked.PlaceID == "", nil
}

func isAddress(host string) bool {
	return host != "" && !strings.ContainsFunc(host, func(letter rune) bool {
		return unicode.IsSpace(letter) || unicode.IsControl(letter) || strings.ContainsRune(`/\@[]?#`, letter)
	})
}

func (b *book) try(ctx context.Context, server servers.Server) (keyType string, err error) {
	ctx, cancel := context.WithTimeout(ctx, diskPatience)
	defer cancel()
	keyType, err = slowdisk.Ask(ctx, string(nodelink.CapabilityExplorer)+" try "+server.Host, func() (string, error) {
		session, err := servers.Connect(ctx, server)
		if err != nil {
			return "", err
		}
		defer context.AfterFunc(ctx, func() { _ = session.Close() })()
		root, err := session.Follow(session.Root())
		if err == nil && !root.IsDir() {
			err = errNoFolder
		}
		return session.KeyType(), errors.Join(err, session.Close())
	})
	if nodelink.HasCode(err, nodelink.CodeUnavailable) {
		err = servers.ErrUnreachable
	}
	return keyType, err
}

func (b *book) check(ctx context.Context, asked nodelink.ExplorerServer) (nodelink.ExplorerServerCheck, error) {
	server, _, err := b.merged(asked)
	if err != nil {
		return nodelink.ExplorerServerCheck{}, err
	}
	_, err = b.try(ctx, server)
	if err == nil {
		return nodelink.ExplorerServerCheck{State: stateReady}, nil
	}
	told := nodelink.ExplorerServerCheck{State: stateOf(err), Reason: reasonOf(err)}
	if told.State == "" {
		return nodelink.ExplorerServerCheck{}, explained(err)
	}
	if key, isKey := errors.AsType[*servers.KeyError](err); isKey {
		told.Fingerprint = key.Fingerprint
	}
	return told, nil
}

func (b *book) keep(ctx context.Context, asked nodelink.ExplorerServer) (nodelink.ExplorerPlace, error) {
	server, isOtherwise, err := b.merged(asked)
	if err != nil {
		return nodelink.ExplorerPlace{}, err
	}
	if isOtherwise {
		if server.KeyType, err = b.try(ctx, server); err != nil {
			return nodelink.ExplorerPlace{}, explained(err)
		}
	}
	if err := b.put(&server, asked.PlaceID != ""); err != nil {
		return nodelink.ExplorerPlace{}, err
	}
	if isOtherwise {
		b.pool.Drop(server.ID)
		b.note(server, nil)
	}
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.place(server), nil
}

func (b *book) put(server *servers.Server, isKnown bool) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	all := slices.Clone(b.all)
	at := slices.IndexFunc(all, func(one servers.Server) bool { return one.ID == server.ID || !isKnown && isSameServer(one, *server) })
	switch {
	case at >= 0:
		server.ID = all[at].ID
		all[at] = *server
	case isKnown:
		return errGone
	case len(all) >= mostServers:
		return errManyServers
	default:
		all = append(all, *server)
	}
	return b.store(all)
}

func isSameServer(one, other servers.Server) bool {
	return one.Kind == other.Kind && strings.EqualFold(one.Host, other.Host) && one.Port == other.Port && one.Login == other.Login && one.Folder == other.Folder
}

func (b *book) store(all []servers.Server) error {
	if err := writeWhole(b.folder, passwordsFile, all); err != nil {
		return errNotStored
	}
	b.all = all
	return nil
}

func (b *book) forget(placeID string) error {
	id := strings.TrimPrefix(placeID, serverPrefix)
	b.mutex.Lock()
	defer b.mutex.Unlock()
	left := slices.DeleteFunc(slices.Clone(b.all), func(one servers.Server) bool { return one.ID == id })
	if len(left) == len(b.all) {
		return nil
	}
	if err := b.store(left); err != nil {
		return err
	}
	delete(b.problems, id)
	b.pool.Drop(id)
	return nil
}

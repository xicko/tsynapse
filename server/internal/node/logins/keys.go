package logins

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	keyLimit      = 5 * time.Second
	untilWritten  = time.Second
	beforeSession = time.Minute
	largestKey    = 16 << 10
)

var acceptedKey = regexp.MustCompile(`^Accepted publickey for .+ from (\S+) port \d+ ssh2: [A-Z0-9-]+ (SHA256:[A-Za-z0-9+/]{43})$`)

func (k *Keeper) withKey(ctx context.Context, seen session) nodelink.Login {
	login := seen.login
	if k.read == nil || login.Service != nodelink.LoginSSH || !login.Address.IsValid() || seen.process == 0 {
		return login
	}
	ctx, cancel := context.WithTimeout(ctx, keyLimit)
	defer cancel()
	if login.Key = k.acceptedFor(ctx, seen); login.Key == "" && k.seesJournal() {
		tstime.Sleep(ctx, untilWritten)
		login.Key = k.acceptedFor(ctx, seen)
	}
	return login
}

func (k *Keeper) seesJournal() bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return k.sees.FailedLogins
}

func (k *Keeper) acceptedFor(ctx context.Context, seen session) (key string) {
	since := "--since=@" + strconv.FormatInt(seen.login.At.Add(-beforeSession).Unix(), 10)
	process := "_PID=" + strconv.FormatUint(uint64(seen.process), 10)
	wanted := []string{since, process, "_UID=0", "_COMM=sshd", "+", process, "_UID=0", "_COMM=sshd-session"}
	err := k.read(ctx, slices.Concat(asLines, wanted), func(line []byte) {
		if accepted, isKey := keyIn(line, seen.login.Address); isKey {
			key = accepted
		}
	})
	if err != nil {
		return ""
	}
	return key
}

func keyIn(line []byte, from netip.Addr) (string, bool) {
	var read entry
	if err := json.Unmarshal(line, &read); err != nil {
		return "", false
	}
	message, _ := read.Message.(string)
	found := acceptedKey.FindStringSubmatch(message)
	if found == nil {
		return "", false
	}
	address, err := netip.ParseAddr(found[1])
	return found[2], err == nil && address.Unmap().WithZone("") == from
}

func keysOfThisUser() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return keysIn(os.DirFS(filepath.Join(home, ".ssh")))
}

func keysIn(folder fs.FS) []string {
	entries, err := fs.ReadDir(folder, ".")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	keys := []string{}
	for _, one := range entries {
		private, isPublic := strings.CutSuffix(one.Name(), ".pub")
		if !isPublic || !isFile(folder, private) || !isFile(folder, one.Name()) {
			continue
		}
		if key, isKey := fingerprintOf(folder, one.Name()); isKey && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys[:min(len(keys), nodelink.MostLoginKeys)]
}

func isFile(folder fs.FS, name string) bool {
	about, err := fs.Stat(folder, name)
	return err == nil && about.Mode().IsRegular()
}

func fingerprintOf(folder fs.FS, name string) (string, bool) {
	file, err := folder.Open(name)
	if err != nil {
		return "", false
	}
	defer func() { _ = file.Close() }()
	line, err := bufio.NewReader(io.LimitReader(file, largestKey)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", false
	}
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return "", false
	}
	key, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil || !bytes.Contains(key, []byte(parts[0])) {
		return "", false
	}
	sum := sha256.Sum256(key)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:]), true
}

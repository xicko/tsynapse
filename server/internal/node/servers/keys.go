package servers

import (
	"io/fs"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"

	"github.com/skeema/knownhosts"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

const (
	agentSocket = "SSH_AUTH_SOCK"
	keyFolder   = ".ssh"
)

var (
	knownFiles = []string{"known_hosts", "known_hosts2"}
	keyFiles   = []string{"id_ed25519", "id_ecdsa", "id_rsa"}
)

type hostKey struct {
	server     Server
	address    string
	known      *knownhosts.HostKeyDB
	keyType    string
	isAccepted bool
	problem    *KeyError
}

func newHostKey(server Server, address, home string) *hostKey {
	made := &hostKey{server: server, address: address}
	var files []string
	for _, name := range knownFiles {
		file := filepath.Join(home, keyFolder, name)
		if details, err := os.Stat(file); err == nil && details.Mode().IsRegular() {
			files = append(files, file)
		}
	}
	if known, err := knownhosts.NewDB(files...); err == nil {
		made.known = known
	}
	return made
}

func (k *hostKey) algorithms() []string {
	var first []string
	switch {
	case k.server.KeyType == ssh.KeyAlgoRSA:
		first = []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256}
	case k.server.KeyType != "":
		first = []string{k.server.KeyType}
	case k.server.Fingerprint == "" && k.known != nil:
		first = k.known.HostKeyAlgorithms(k.address)
	}
	supported := ssh.SupportedAlgorithms().HostKeys
	if !slices.Contains(first, ssh.KeyAlgoED25519) {
		first = append(first, ssh.KeyAlgoED25519)
	}
	first = slices.DeleteFunc(first, func(one string) bool { return !slices.Contains(supported, one) })
	return append(first, slices.DeleteFunc(supported, func(one string) bool { return slices.Contains(first, one) })...)
}

func (k *hostKey) check(host string, remote net.Addr, shown ssh.PublicKey) error {
	own := shown
	if certificate, isCertificate := shown.(*ssh.Certificate); isCertificate {
		own = certificate.Key
	}
	fingerprint := ssh.FingerprintSHA256(own)
	switch {
	case k.server.Fingerprint != "" && k.server.Fingerprint != fingerprint:
		k.problem = &KeyError{Fingerprint: fingerprint, IsChanged: true}
	case k.server.Fingerprint != "":
		k.isAccepted, k.keyType = true, own.Type()
	case k.known == nil:
		k.problem = &KeyError{Fingerprint: fingerprint}
	default:
		if err := k.known.HostKeyCallback()(host, remote, shown); err != nil {
			k.problem = &KeyError{Fingerprint: fingerprint, IsChanged: !knownhosts.IsHostUnknown(err)}
		} else {
			k.isAccepted = true
		}
	}
	if k.problem != nil {
		return k.problem
	}
	return nil
}

func loginOf(server Server) string {
	if server.Login != "" {
		return server.Login
	}
	account, err := user.Current()
	if err != nil {
		return ""
	}
	return account.Username[strings.LastIndex(account.Username, `\`)+1:]
}

func waysIn(server Server, home string) (ways []ssh.AuthMethod, done func()) {
	if server.Password != "" {
		return []ssh.AuthMethod{ssh.Password(server.Password), ssh.KeyboardInteractive(func(_, _ string, questions []string, echos []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for index := range questions {
				if !echos[index] {
					answers[index] = server.Password
				}
			}
			return answers, nil
		})}, func() {}
	}
	signers, done := keysOfTheAccount(home)
	return []ssh.AuthMethod{ssh.PublicKeys(signers...)}, done
}

func keysOfTheAccount(home string) (signers []ssh.Signer, done func()) {
	done = func() {}
	if socket := os.Getenv(agentSocket); socket != "" {
		if connection, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: socket, Net: "unix"}); err == nil {
			done = func() { _ = connection.Close() }
			signers, _ = agent.NewClient(connection).Signers()
		}
	}
	folder := os.DirFS(filepath.Join(home, keyFolder))
	for _, name := range keyFiles {
		content, err := fs.ReadFile(folder, name)
		if err != nil {
			continue
		}
		if signer, err := ssh.ParsePrivateKey(content); err == nil {
			signers = append(signers, signer)
		}
	}
	return signers, done
}

package programs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	manifestName    = "programs.json"
	largestManifest = 1 << 20
)

var errNone = errors.New("this hub has no programs to give out")

type manifest struct {
	Version   string    `json:"version"`
	Programs  []Program `json:"programs"`
	PublicKey string    `json:"publicKey"`
	release.Signed
}

func (s *Service) open() (*os.Root, manifest, error) {
	directory := s.dependencies.Config.ProgramsDir
	if directory == "" {
		return nil, manifest{}, errNone
	}
	folder, err := os.OpenRoot(directory)
	if err != nil {
		return nil, manifest{}, fmt.Errorf("open TSYN_PROGRAMS_DIR: %w", err)
	}
	described, err := readManifest(folder)
	if err != nil {
		return nil, manifest{}, errors.Join(err, folder.Close())
	}
	return folder, described, nil
}

func (s *Service) manifest() (manifest, error) {
	folder, described, err := s.open()
	if err != nil {
		return manifest{}, err
	}
	return described, folder.Close()
}

func readManifest(folder *os.Root) (manifest, error) {
	var described manifest
	file, err := folder.Open(manifestName)
	if err != nil {
		return described, fmt.Errorf("open the list of programs: %w", err)
	}
	defer func() { _ = file.Close() }()
	if err := json.NewDecoder(io.LimitReader(file, largestManifest)).Decode(&described); err != nil {
		return described, fmt.Errorf("read the list of programs: %w", err)
	}
	return described, described.validate()
}

func (m manifest) validate() error {
	if !release.IsVersion(m.Version) {
		return fmt.Errorf("%s: %q is not a version", manifestName, m.Version)
	}
	for _, program := range m.Programs {
		if !release.Program(program).IsValid() {
			return fmt.Errorf("%s: the entry %q is not valid", manifestName, program.Name)
		}
	}
	if m.PublicKey == "" {
		return nil
	}
	key, err := release.ReadKey(m.PublicKey)
	if err != nil {
		return fmt.Errorf("%s: %w", manifestName, err)
	}
	signed, err := m.Open(key)
	if err != nil {
		return fmt.Errorf("%s: %w", manifestName, err)
	}
	if signed.Version != m.Version || !slices.EqualFunc(signed.Programs, m.Programs, isSame) {
		return fmt.Errorf("%s: the signature belongs to another list, of version %s", manifestName, signed.Version)
	}
	return nil
}

func isSame(signed release.Program, listed Program) bool {
	return signed == release.Program(listed)
}

package programs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
)

const (
	manifestName    = "programs.json"
	largestManifest = 1 << 20
)

var (
	errNone = errors.New("this hub has no programs to give out")

	versionPattern  = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,99}$`)
	namePattern     = regexp.MustCompile(`^tsyn-[0-9a-z][0-9a-z.-]{0,80}$`)
	minimumPattern  = regexp.MustCompile(`^[1-9][0-9]{0,2}\.[0-9]{1,3}$`)
	checksumPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

	systems    = []string{"darwin", "linux", "windows"}
	processors = []string{"amd64", "arm64"}
)

type manifest struct {
	Version  string    `json:"version"`
	Programs []Program `json:"programs"`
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
	if !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("%s: %q is not a version", manifestName, m.Version)
	}
	for _, program := range m.Programs {
		if !program.isValid() {
			return fmt.Errorf("%s: the entry %q is not valid", manifestName, program.Name)
		}
	}
	return nil
}

func (p Program) isValid() bool {
	return namePattern.MatchString(p.Name) &&
		slices.Contains(systems, p.OS) &&
		slices.Contains(processors, p.Arch) &&
		(p.MinimumSystem == "" || minimumPattern.MatchString(p.MinimumSystem)) &&
		checksumPattern.MatchString(p.SHA256) &&
		p.SizeBytes > 0
}

package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/frontmatter"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	notesPatience  = 5 * time.Second
	notesIndex     = "MEMORY.md"
	noteEnding     = ".md"
	noteBeginning  = 8 << 10
	triesWithIndex = 3
)

var (
	errBadNote   = nodelink.Errorf(nodelink.CodeInvalid, "this is not the name of a note")
	errNoteBusy  = nodelink.Errorf(nodelink.CodeUnavailable, "an agent is writing its notes now, try again")
	errNotesSlow = nodelink.Errorf(nodelink.CodeUnavailable, "the notes of this project answer too slowly")

	notInFolderName = regexp.MustCompile(`[^a-zA-Z0-9]`)
	indexLine       = regexp.MustCompile(`^\s*[-*+]\s+\[(.*?)\]\(<?(?:\./)?([^()<>]+?)>?\)`)
)

type noteHead struct {
	About frontmatter.Line `yaml:"description"`
}

func (e *Executor) notes(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentNotesWanted
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, errBadNote
	}
	answer := nodelink.AgentNotes{Notes: []nodelink.AgentNote{}, Complete: true}
	folder, err := e.notesFolder(ctx, wanted.Directory)
	if errors.Is(err, fs.ErrNotExist) {
		return answer, nil
	}
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open the notes of a project: %w", withoutPath(err))
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the notes of a project: %w", withoutPath(err))
	}
	titles := titlesIn(noteIn(folder, notesIndex))
	for _, entry := range entries {
		details, err := entry.Info()
		if err != nil || !details.Mode().IsRegular() || !isNote(entry.Name()) {
			continue
		}
		answer.Notes = append(answer.Notes, nodelink.AgentNote{
			Name:      entry.Name(),
			Title:     shorten.To(visible(cmp.Or(titles[entry.Name()], strings.TrimSuffix(entry.Name(), noteEnding))), nodelink.LongestNoteTitle),
			ChangedAt: details.ModTime().UTC(),
		})
	}
	slices.SortFunc(answer.Notes, func(left, right nodelink.AgentNote) int {
		return cmp.Or(right.ChangedAt.Compare(left.ChangedAt), cmp.Compare(left.Name, right.Name))
	})
	if len(answer.Notes) > nodelink.MostNotes {
		answer.Notes, answer.Complete = answer.Notes[:nodelink.MostNotes], false
	}
	for index := range answer.Notes {
		if ctx.Err() != nil {
			return nil, errNotesSlow
		}
		answer.Notes[index].About = aboutOf(root, answer.Notes[index].Name)
	}
	return answer, nil
}

func (e *Executor) note(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentNoteWanted
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, errBadNote
	}
	file, err := e.noteNamed(ctx, wanted.Directory, wanted.Name)
	if err != nil {
		return nil, err
	}
	content, err := file.read()
	if err != nil {
		return nil, err
	}
	return nodelink.AgentNoteRead{Text: strings.TrimSpace(frontmatter.Rest([]byte(inApp(content)))), Version: sumOf(content)}, nil
}

func (e *Executor) deleteNote(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentNoteDelete
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, errBadNote
	}
	file, err := e.noteNamed(ctx, wanted.Directory, wanted.Name)
	if err != nil {
		return nil, err
	}
	e.textsWritten.Lock()
	defer e.textsWritten.Unlock()
	content, err := file.read()
	switch {
	case errors.Is(err, errTextGone):
		return nodelink.AgentNoteDeleted{Deleted: true}, takeFromIndex(file)
	case err != nil:
		return nil, err
	case sumOf(content) != wanted.Version:
		return nodelink.AgentNoteDeleted{}, nil
	}
	if err := takeFromIndex(file); err != nil {
		return nil, err
	}
	if err := os.Remove(file.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, notWritten("delete a note", err)
	}
	return nodelink.AgentNoteDeleted{Deleted: true}, nil
}

func (e *Executor) noteNamed(ctx context.Context, directory, name string) (textFile, error) {
	if !isNote(name) {
		return textFile{}, errBadNote
	}
	folder, err := e.notesFolder(ctx, directory)
	if errors.Is(err, fs.ErrNotExist) {
		return textFile{}, errTextGone
	}
	return noteIn(folder, name), err
}

func (e *Executor) notesFolder(ctx context.Context, directory string) (string, error) {
	project, err := e.projectOf(ctx, directory)
	if err != nil {
		return "", err
	}
	home, err := e.homeOf(claudeName)
	if err != nil {
		return "", err
	}
	chosen, err := chosenNotesFolder(home)
	if err != nil {
		return "", err
	}
	named := cmp.Or(chosen, filepath.Join(home, "projects", notInFolderName.ReplaceAllString(project, "-"), "memory"))
	folder, err := filepath.EvalSymlinks(named)
	if err != nil {
		return "", fmt.Errorf("find the notes of a project: %w", withoutPath(err))
	}
	places := homeOfUser()
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		places = append(places, resolved)
	}
	if !isAllowed(places, folder) {
		return "", errTextElsewhere
	}
	return folder, nil
}

func (e *Executor) projectOf(ctx context.Context, directory string) (string, error) {
	folder, err := e.openDirectory(directory)
	if err != nil {
		return "", err
	}
	program, err := e.git(ctx)
	if err != nil {
		return folder, nil
	}
	ctx, cancel := within(ctx, notesPatience)
	defer cancel()
	home, err := program.Home(ctx, folder)
	switch {
	case errors.Is(err, git.ErrNoRepository):
		return folder, nil
	case err != nil:
		return "", errNotesSlow
	}
	return allowedDirectory(e.allowed(), home.Main)
}

func chosenNotesFolder(home string) (string, error) {
	content, err := fs.ReadFile(os.DirFS(home), "settings.json")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read the settings of Claude Code: %w", withoutPath(err))
	}
	var settings struct {
		Notes string `json:"autoMemoryDirectory"`
	}
	_ = json.Unmarshal(content, &settings)
	if settings.Notes == "" {
		return "", nil
	}
	folder, err := node.ConfiguredDirectory(settings.Notes)
	if err != nil {
		return "", fs.ErrNotExist
	}
	return folder, nil
}

func isNote(name string) bool {
	return len(name) <= nodelink.LongestNoteName && filepath.Base(name) == name && !strings.HasPrefix(name, ".") &&
		strings.HasSuffix(name, noteEnding) && name != notesIndex && utf8.ValidString(name) &&
		!strings.ContainsAny(name, `/\`) && !strings.ContainsFunc(name, isUnfit)
}

func noteIn(folder, name string) textFile {
	return textFile{path: filepath.Join(folder, name), within: []string{folder}}
}

func aboutOf(folder *os.Root, name string) string {
	file, err := folder.Open(name)
	if err != nil {
		return ""
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, noteBeginning))
	if err != nil {
		return ""
	}
	head, err := frontmatter.Read[noteHead](content)
	if err != nil {
		return ""
	}
	return shorten.To(visible(string(head.About)), nodelink.LongestNoteAbout)
}

func titlesIn(index textFile) map[string]string {
	titles := map[string]string{}
	content, err := index.read()
	if err != nil {
		return titles
	}
	for line := range strings.Lines(inApp(content)) {
		if named := indexLine.FindStringSubmatch(line); named != nil {
			titles[named[2]] = strings.TrimSpace(named[1])
		}
	}
	return titles
}

func takeFromIndex(note textFile) error {
	index := noteIn(filepath.Dir(note.path), notesIndex)
	name := filepath.Base(note.path)
	for range triesWithIndex {
		content, err := index.read()
		if errors.Is(err, errTextGone) {
			return nil
		}
		if err != nil {
			return err
		}
		var kept strings.Builder
		text := inApp(content)
		for line := range strings.Lines(text) {
			if named := indexLine.FindStringSubmatch(line); named == nil || named[2] != name {
				kept.WriteString(line)
			}
		}
		if kept.Len() == len(text) {
			return nil
		}
		if isSaved, err := index.save(sumOf(content), kept.String()); err != nil || isSaved {
			return err
		}
	}
	return errNoteBusy
}

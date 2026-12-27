package git

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	savedBranches = "unfinished/"
	noBranchName  = "work"
	longestName   = 150
	sealLetters   = 8

	savedMessage = "Unfinished work"
	quietBuilds  = " [skip ci]"
	unknownName  = "tsynapse"
	unknownEmail = "tsynapse@localhost"
)

var (
	ErrNoRemote = errors.New("the repository has no remote")
	ErrAddress  = errors.New("the remote of the repository is no address in a network")
	ErrAllSent  = errors.New("nothing is left to push")
)

type Parcel struct {
	Address string
	Branch  string
	Commits int64
	Files   []string
	Omitted []Omitted
	Seal    string
	Mark    string

	inside private
	commit string
	target string
}

func (p Program) Pack(ctx context.Context, directory string, place Place, branch string) (Parcel, error) {
	inside, err := p.prepare(place, directory)
	if err != nil {
		return Parcel{}, err
	}
	parcel := Parcel{inside: inside.fromTop()}
	withFiles := branch == ""
	if withFiles {
		parcel.commit, branch, err = p.current(ctx, place.Top)
	} else {
		parcel.commit, err = p.commitOf(ctx, place.Top, branch)
	}
	if err != nil {
		return Parcel{}, err
	}
	if parcel.target, err = p.targetOf(ctx, place.Top, branch); err != nil {
		return Parcel{}, err
	}
	if parcel.Address = addressOf(parcel.target); parcel.Address == "" {
		return Parcel{}, ErrAddress
	}
	if parcel.commit != "" {
		if parcel.Commits, err = p.CountUnpushed(ctx, place.Top, parcel.commit); err != nil {
			return Parcel{}, err
		}
	}
	parcel.Mark = parcel.commit
	if withFiles {
		uncommitted, err := p.LookForUncommitted(ctx, directory, place.Top)
		if err != nil {
			return Parcel{}, err
		}
		parcel.Mark = uncommitted.Mark
		if err := parcel.addFiles(ctx, place, branch); err != nil {
			return Parcel{}, err
		}
	}
	if parcel.Commits == 0 && len(parcel.Files) == 0 {
		return parcel, ErrAllSent
	}
	parcel.Branch = savedBranches + shortName(branch) + "-" + parcel.commit[:sealLetters]
	parcel.Seal = parcel.sealed()
	return parcel, nil
}

func (p Program) targetOf(ctx context.Context, folder, branch string) (string, error) {
	remotes, err := p.remotes(ctx, folder)
	if err != nil {
		return "", err
	}
	if len(remotes) == 0 {
		return "", ErrNoRemote
	}
	wanted, err := p.pushRemoteOf(ctx, folder, branch)
	if err != nil {
		return "", err
	}
	if wanted != "" && !slices.Contains(remotes, wanted) {
		return wanted, nil
	}
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"remote", "get-url", "--push", "--", chosenRemote(remotes, wanted)}})
	if err != nil {
		return "", unreadable(err)
	}
	target, _, _ := strings.Cut(string(output), "\n")
	return strings.TrimSpace(target), nil
}

func shortName(branch string) string {
	name := strings.TrimPrefix(branch, savedBranches)
	if len(name) > longestName {
		name = strings.ToValidUTF8(name[:longestName], "")
	}
	return cmp.Or(name, noBranchName)
}

func (p *Parcel) sealed() string {
	content := []string{p.target, p.commit}
	for _, omitted := range p.Omitted {
		content = append(content, omitted.Path, strconv.Itoa(int(omitted.Why)))
	}
	return sealOf(content)
}

func (p *Parcel) addFiles(ctx context.Context, place Place, branch string) error {
	found, err := p.inside.gather(ctx, place, p.commit)
	if err != nil {
		return err
	}
	p.Omitted = found.omitted
	if len(found.files) == 0 {
		return nil
	}
	p.Files = found.files
	made, err := p.inside.commit(ctx, found, p.commit, branch)
	if err != nil {
		return err
	}
	p.commit = made
	return nil
}

func (p private) commit(ctx context.Context, found gathered, parent, branch string) (string, error) {
	name, err := p.program.answers(ctx, p.top, "config", "--get", "user.name")
	if err != nil {
		return "", fmt.Errorf("find who works here: %w", err)
	}
	email, err := p.program.answers(ctx, p.top, "config", "--get", "user.email")
	if err != nil {
		return "", fmt.Errorf("find who works here: %w", err)
	}
	name, email = cmp.Or(name, unknownName), cmp.Or(email, unknownEmail)
	date := strconv.FormatInt(p.newest(found.files).Unix(), 10) + " +0000"
	message := savedMessage
	if branch != "" {
		message += " on " + branch
	}
	arguments := []string{"commit-tree", found.tree, "-F", "-"}
	if parent != "" {
		arguments = append(arguments, "-p", parent)
	}
	output, err := p.runWith(ctx, signedBy(name, email, date), []byte(message+quietBuilds+"\n"), arguments...)
	if err != nil {
		return "", fmt.Errorf("commit the files of a folder: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func signedBy(name, email, date string) []string {
	return []string{
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + email, "GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + email, "GIT_COMMITTER_DATE=" + date,
	}
}

func (p private) newest(files []string) time.Time {
	newest := time.Unix(0, 0)
	for _, name := range files {
		if touched := lastTouched(filepath.Join(p.top, filepath.FromSlash(name))); touched.After(newest) {
			newest = touched
		}
	}
	return newest
}

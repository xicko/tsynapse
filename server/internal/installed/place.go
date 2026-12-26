package installed

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

const (
	RecordName = "update.json"
	KeysName   = "release-keys.json"
)

const (
	programName  = "tsyn"
	windowsEnd   = ".exe"
	nextMark     = ".next"
	previousMark = ".previous"
	partMark     = ".part-"
	awayMark     = ".old-"
	copyMark     = ".new"
)

type Place struct {
	folder    string
	isWindows bool
}

func At(folder, system string) Place {
	return Place{folder: folder, isWindows: system == "windows"}
}

func Itself() (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find this program: %w", err)
	}
	return At(filepath.Dir(program), runtime.GOOS).afterSwap(program), nil
}

func (p Place) afterSwap(program string) string {
	if program == p.Next() {
		return p.Program()
	}
	return program
}

func (p Place) Folder() string {
	return p.folder
}

func (p Place) Program() string {
	return p.file("")
}

func (p Place) Next() string {
	return p.file(nextMark)
}

func (p Place) Previous() string {
	return p.file(previousMark)
}

func (p Place) Part(checksum string) string {
	return filepath.Join(p.folder, programName+partMark+checksum)
}

func (p Place) Unfinished() string {
	return p.Program() + copyMark
}

func (p Place) file(mark string) string {
	name := programName + mark
	if p.isWindows {
		name += windowsEnd
	}
	return filepath.Join(p.folder, name)
}

func (p Place) Put(from string) error {
	unfinished := p.Unfinished()
	if err := Copy(from, unfinished); err != nil {
		return errors.Join(fmt.Errorf("copy the program: %w", err), Remove(unfinished))
	}
	if p.isWindows {
		if _, err := MoveAway(p.Program()); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("move the old program away: %w", err)
		}
	}
	if err := os.Rename(unfinished, p.Program()); err != nil {
		return fmt.Errorf("put the program in place: %w", err)
	}
	return nil
}

func (p Place) Swap() error {
	if _, err := os.Stat(p.Next()); err != nil {
		return fmt.Errorf("find the next program: %w", err)
	}
	if p.isWindows {
		return p.swapWhileItRuns()
	}
	if err := p.keepPrevious(); err != nil {
		return err
	}
	if err := os.Rename(p.Next(), p.Program()); err != nil {
		return fmt.Errorf("put the next program in place: %w", err)
	}
	return syncFolder(p.folder)
}

func (p Place) keepPrevious() error {
	if err := p.double(p.Program(), p.Previous()); err != nil {
		return fmt.Errorf("keep the present program: %w", err)
	}
	return nil
}

func (p Place) BringBack() error {
	if err := p.double(p.Previous(), p.Next()); err != nil {
		return fmt.Errorf("bring back the program before this one: %w", err)
	}
	return nil
}

func (p Place) double(from, to string) error {
	unfinished := p.Unfinished()
	if err := Remove(unfinished); err != nil {
		return err
	}
	if err := os.Link(from, unfinished); err != nil {
		if err := Copy(from, unfinished); err != nil {
			return errors.Join(err, Remove(unfinished))
		}
	}
	if err := os.Rename(unfinished, to); err != nil {
		return errors.Join(err, Remove(unfinished))
	}
	return nil
}

func (p Place) swapWhileItRuns() error {
	if err := Remove(p.Previous()); err != nil {
		if _, err := MoveAway(p.Previous()); err != nil {
			return fmt.Errorf("make room for the present program: %w", err)
		}
	}
	if err := os.Rename(p.Program(), p.Previous()); err != nil {
		return fmt.Errorf("keep the present program: %w", err)
	}
	if err := os.Rename(p.Next(), p.Program()); err != nil {
		return errors.Join(fmt.Errorf("put the next program in place: %w", err), os.Rename(p.Previous(), p.Program()))
	}
	return nil
}

func (p Place) Parts() []string {
	return p.find(p.Part("*"))
}

func (p Place) Replaced() []string {
	return append(p.find(p.Program()+awayMark+"*"), p.find(p.Previous()+awayMark+"*")...)
}

func (p Place) Leftovers() []string {
	return append(append(p.Replaced(), p.Parts()...), p.Unfinished(), p.Next(), p.Previous())
}

func (p Place) find(pattern string) []string {
	found, err := filepath.Glob(pattern)
	if err != nil {
		return nil
	}
	return found
}

func MoveAway(program string) (string, error) {
	away := program + awayMark + strconv.FormatInt(time.Now().UnixNano(), 36)
	return away, os.Rename(program, away)
}

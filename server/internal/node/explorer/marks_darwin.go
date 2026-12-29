package explorer

import (
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/node/systemlibrary"
)

const (
	copyRules = 1 << 0
	copyMarks = 1 << 2

	forkName    = "com.apple.ResourceFork"
	finderInfo  = "com.apple.FinderInfo"
	finderMarks = "com.apple.metadata:"
	ofApple     = "com.apple."

	allRules    = 0x100
	firstRule   = 0
	nextRule    = -1
	ruleForbids = 2

	locks = unix.UF_IMMUTABLE | unix.UF_APPEND

	twinMagic      = "\x00\x05\x16\x07"
	diskAnswerSize = 36
	diskCan        = 2
	diskKnows      = 6
	diskKeepsMarks = 0x4000
)

type diskAnswer [diskAnswerSize / 4]uint32

type marksLibrary struct {
	copy     func(from, to int, state uintptr, flags uint32) int32
	rules    func(file, kind int) uintptr
	rule     func(rules uintptr, which int32, rule *uintptr) int32
	kind     func(rule uintptr, kind *int32) int32
	free     func(rules uintptr) int32
	describe func(file int, asked *unix.Attrlist, answer *diskAnswer, size uintptr, options uint32) int32
}

var openMarks = sync.OnceValues(func() (*marksLibrary, error) {
	opened := &marksLibrary{}
	return opened, systemlibrary.Open(systemlibrary.System, map[string]any{
		"fcopyfile": &opened.copy, "acl_get_fd_np": &opened.rules, "acl_get_entry": &opened.rule, "acl_get_tag_type": &opened.kind, "acl_free": &opened.free, "fgetattrlist": &opened.describe,
	})
})

func isMark(name string) bool {
	return !strings.HasPrefix(name, ofApple) || name == forkName || name == finderInfo || strings.HasPrefix(name, finderMarks)
}

func lossOf(name string) error {
	if name == forkName {
		return errNoFork
	}
	return errNoMarks
}

func keepMarks(from, to *os.File) error {
	if library, err := openMarks(); err == nil {
		library.copy(int(from.Fd()), int(to.Fd()), 0, copyMarks)
	}
	missing := missingMarks(from, to)
	if missing != nil && !hasRoomFor(to, marksOf(from)) {
		return unix.ENOSPC
	}
	if errors.Is(missing, errNoFork) {
		_ = unix.Fremovexattr(int(to.Fd()), forkName)
	}
	return missing
}

func (l *marksLibrary) hasRules(file *os.File) bool {
	rules := l.rules(int(file.Fd()), allRules)
	if rules == 0 {
		return false
	}
	l.free(rules)
	return true
}

func keepRules(from, to *os.File) error {
	if details, err := from.Stat(); err == nil && isMarkedHidden(details) {
		_ = unix.Fchflags(int(to.Fd()), unix.UF_HIDDEN)
	}
	library, err := openMarks()
	if err != nil {
		return errNoRules
	}
	if !library.hasRules(from) {
		return nil
	}
	library.copy(int(from.Fd()), int(to.Fd()), 0, copyRules)
	if !library.hasRules(to) {
		return errNoRules
	}
	return nil
}

func forbids(folder *os.File) bool {
	library, err := openMarks()
	if err != nil {
		return true
	}
	rules := library.rules(int(folder.Fd()), allRules)
	if rules == 0 {
		return false
	}
	defer library.free(rules)
	var rule uintptr
	for which := int32(firstRule); library.rule(rules, which, &rule) == 0; which = nextRule {
		var kind int32
		if library.kind(rule, &kind) != 0 || kind == ruleForbids {
			return true
		}
	}
	return false
}

func clone(from *os.File, into *os.Root, name string) (*os.File, bool) {
	folder, err := into.Open(".")
	if err != nil {
		return nil, false
	}
	defer func() { _ = folder.Close() }()
	if err := unix.Fclonefileat(int(from.Fd()), int(folder.Fd()), name, unix.CLONE_NOOWNERCOPY); err != nil {
		return nil, false
	}
	made, err := into.Open(name)
	if err == nil {
		err = unlock(made)
	}
	if err != nil {
		_, _ = made.Close(), into.Remove(name)
		return nil, false
	}
	return made, true
}

func unlock(file *os.File) error {
	details, err := file.Stat()
	if err != nil {
		return err
	}
	told, isKnown := details.Sys().(*syscall.Stat_t)
	if !isKnown || told.Flags&locks == 0 {
		return nil
	}
	return unix.Fchflags(int(file.Fd()), int(told.Flags&^locks))
}

func withoutTwins(folder *os.Root, opened *os.File, names []string) []string {
	if !slices.ContainsFunc(names, func(name string) bool { return strings.HasPrefix(name, twinStart) }) || !keepsMarksApart(opened) {
		return names
	}
	all := make(map[string]bool, len(names))
	for _, name := range names {
		all[name] = true
	}
	return slices.DeleteFunc(names, func(name string) bool {
		owner, isApart := strings.CutPrefix(name, twinStart)
		return isApart && all[owner] && isTwin(folder, name)
	})
}

func isTwin(folder *os.Root, name string) bool {
	file, err := folder.Open(name)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	start := make([]byte, len(twinMagic))
	_, err = io.ReadFull(file, start)
	return err == nil && string(start) == twinMagic
}

func keepsMarksApart(folder *os.File) bool {
	library, err := openMarks()
	if err != nil {
		return false
	}
	var answer diskAnswer
	asked := unix.Attrlist{Bitmapcount: unix.ATTR_BIT_MAP_COUNT, Volattr: unix.ATTR_VOL_INFO | unix.ATTR_VOL_CAPABILITIES}
	failed := library.describe(int(folder.Fd()), &asked, &answer, diskAnswerSize, 0)
	return failed == 0 && answer[diskKnows]&diskKeepsMarks != 0 && answer[diskCan]&diskKeepsMarks == 0
}

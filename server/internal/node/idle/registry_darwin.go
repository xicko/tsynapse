package idle

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/systemlibrary"
)

const (
	foundationPath = "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"
	registryPath   = "/System/Library/Frameworks/IOKit.framework/IOKit"

	usualPort      = 0
	usualAllocator = 0
	noOptions      = 0
	encodedInUTF8  = 0x08000100
	wholeNumber    = 4
)

type reference uintptr

type registry struct {
	input uint32
	root  uint32

	unused   reference
	sessions reference
	owner    reference
	onScreen reference
	locked   reference

	property func(entry uint32, key, allocator reference, options uint32) reference
	count    func(list reference) int
	item     func(list reference, place int) reference
	value    func(dictionary, key reference) reference
	number   func(number reference, kind int, result *int64) bool
	truth    func(boolean reference) bool
	release  func(object reference)
}

var openRegistry = sync.OnceValues(func() (*registry, error) {
	opened := &registry{}
	var makeText func(allocator reference, text string, encoding uint32) reference
	var describe func(class string) reference
	var find func(port uint32, description reference) uint32
	var findRoot func(port uint32) uint32
	if err := systemlibrary.Open(foundationPath, map[string]any{
		"CFArrayGetCount":           &opened.count,
		"CFArrayGetValueAtIndex":    &opened.item,
		"CFDictionaryGetValue":      &opened.value,
		"CFNumberGetValue":          &opened.number,
		"CFBooleanGetValue":         &opened.truth,
		"CFRelease":                 &opened.release,
		"CFStringCreateWithCString": &makeText,
	}); err != nil {
		return nil, err
	}
	if err := systemlibrary.Open(registryPath, map[string]any{
		"IORegistryEntryCreateCFProperty": &opened.property,
		"IORegistryGetRootEntry":          &findRoot,
		"IOServiceGetMatchingService":     &find,
		"IOServiceMatching":               &describe,
	}); err != nil {
		return nil, err
	}
	for key, name := range map[*reference]string{
		&opened.unused:   "HIDIdleTime",
		&opened.sessions: "IOConsoleUsers",
		&opened.owner:    "kCGSSessionUserIDKey",
		&opened.onScreen: "kCGSSessionOnConsoleKey",
		&opened.locked:   "CGSSessionScreenIsLocked",
	} {
		*key = makeText(usualAllocator, name, encodedInUTF8)
	}
	opened.input, opened.root = find(usualPort, describe("IOHIDSystem")), findRoot(usualPort)
	return opened, nil
})

func look(context.Context) (State, error) {
	registry, err := openRegistry()
	if err != nil {
		return State{}, err
	}
	unused, isKnown := registry.unusedFor()
	if !isKnown {
		return State{}, errSilent
	}
	return State{Unused: unused, IsAway: !registry.shows(os.Getuid())}, nil
}

func (r *registry) unusedFor() (time.Duration, bool) {
	unused := r.property(r.input, r.unused, usualAllocator, noOptions)
	if unused == 0 {
		return 0, false
	}
	defer r.release(unused)
	return time.Duration(r.read(unused)), true
}

func (r *registry) shows(user int) bool {
	sessions := r.property(r.root, r.sessions, usualAllocator, noOptions)
	if sessions == 0 {
		return false
	}
	defer r.release(sessions)
	for place := range r.count(sessions) {
		session := r.item(sessions, place)
		if r.read(r.value(session, r.owner)) == int64(user) && r.holds(session, r.onScreen) {
			return !r.holds(session, r.locked)
		}
	}
	return false
}

func (r *registry) read(number reference) int64 {
	var result int64
	if number == 0 || !r.number(number, wholeNumber, &result) {
		return -1
	}
	return result
}

func (r *registry) holds(dictionary, key reference) bool {
	found := r.value(dictionary, key)
	return found != 0 && r.truth(found)
}

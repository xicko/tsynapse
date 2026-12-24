package power

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	currentServer = 0

	askUser    = 5
	askDetails = 25

	firstLevel  = 1
	stateLocked = 0

	lockTaskName = "tsynapse lock"
)

var querySession = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

type sessionDetails struct {
	level uint32
	_     uint32
	id    uint32
	state uint32
	flags int32
}

type session struct {
	found  bool
	id     uint32
	locked bool
}

func ownSession() (session, error) {
	user, err := ownName()
	if err != nil {
		return session{}, err
	}
	var list *windows.WTS_SESSION_INFO
	var count uint32
	if err := windows.WTSEnumerateSessions(currentServer, 0, 1, &list, &count); err != nil {
		return session{}, fmt.Errorf("list the sessions: %w", err)
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(list)))
	for _, listed := range unsafe.Slice(list, count) {
		if listed.State != windows.WTSActive || !belongsTo(listed.SessionID, user) {
			continue
		}
		details, err := detailsOf(listed.SessionID)
		if err != nil {
			return session{}, err
		}
		return session{found: true, id: listed.SessionID, locked: details.flags == stateLocked}, nil
	}
	return session{}, nil
}

func belongsTo(id uint32, user string) bool {
	loggedIn := ""
	err := ask(id, askUser, func(answer *uint16, _ uint32) error {
		loggedIn = windows.UTF16PtrToString(answer)
		return nil
	})
	return err == nil && strings.EqualFold(loggedIn, user)
}

func ask[T any](id uint32, question uintptr, use func(answer *T, size uint32) error) error {
	var answer *T
	var size uint32
	done, _, err := querySession.Call(currentServer, uintptr(id), question, uintptr(unsafe.Pointer(&answer)), uintptr(unsafe.Pointer(&size)))
	if done == 0 {
		return fmt.Errorf("look at the session: %w", err)
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(answer)))
	return use(answer, size)
}

func detailsOf(id uint32) (details sessionDetails, err error) {
	err = ask(id, askDetails, func(answer *sessionDetails, size uint32) error {
		if uintptr(size) < unsafe.Sizeof(sessionDetails{}) || answer.level != firstLevel {
			return errors.New("the answer has an unknown form")
		}
		details = *answer
		return nil
	})
	return details, err
}

func ownSID() (*windows.SID, error) {
	owner, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("read the account of the node: %w", err)
	}
	return owner.User.Sid, nil
}

func ownName() (string, error) {
	sid, err := ownSID()
	if err != nil {
		return "", err
	}
	user, _, _, err := sid.LookupAccount("")
	if err != nil {
		return "", fmt.Errorf("read the name of the account: %w", err)
	}
	return user, nil
}

func lockThroughTask(ctx context.Context) (finish func(), err error) {
	sid, err := ownSID()
	if err != nil {
		return nil, err
	}
	folder, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, fmt.Errorf("find the folder of Windows: %w", err)
	}
	task, err := lockTask(sid.String(), folder)
	if err != nil {
		return nil, err
	}
	file, err := os.CreateTemp("", "tsynapse-lock-*.xml")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writing := file.WriteString(task)
	if err := errors.Join(writing, file.Close()); err != nil {
		return nil, err
	}
	scheduler := filepath.Join(folder, "schtasks.exe")
	if _, err := runProgram(ctx, scheduler, "/Create", "/TN", lockTaskName, "/XML", file.Name(), "/F"); err != nil {
		return nil, fmt.Errorf("prepare the task: %w", err)
	}
	finish = func() {
		_, _ = runProgram(context.WithoutCancel(ctx), scheduler, "/Delete", "/TN", lockTaskName, "/F")
	}
	if _, err := runProgram(ctx, scheduler, "/Run", "/TN", lockTaskName); err != nil {
		finish()
		return nil, fmt.Errorf("start the task: %w", err)
	}
	return finish, nil
}

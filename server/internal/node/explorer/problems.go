package explorer

import (
	"errors"
	"io/fs"
	"syscall"

	"github.com/xicko/tsynapse/server/internal/node/trash"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const mostInFolder = 200_000

var (
	errInvalid       = nodelink.Errorf(nodelink.CodeInvalid, "the question about files is not valid")
	errStale         = nodelink.Errorf(nodelink.CodeExplorerStale, "the list of this folder is too old. Read it again")
	errBadName       = nodelink.Errorf(nodelink.CodeExplorerBadName, "this computer has no such name")
	errGone          = nodelink.Errorf(nodelink.CodeExplorerGone, "this disk or folder is not there any more")
	errMissing       = nodelink.Errorf(nodelink.CodeExplorerMissing, "it is not there any more")
	errDenied        = nodelink.Errorf(nodelink.CodeExplorerDenied, "the account of tsynapse on this computer may not open it")
	errOwnFolder     = nodelink.Errorf(nodelink.CodeExplorerDenied, "tsynapse keeps its keys and passwords there, so it stays closed here")
	errGuarded       = nodelink.Errorf(nodelink.CodeExplorerDenied, "macOS protects this folder. Allow full disk access for tsyn in the settings of that Mac first")
	errNoInbox       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "this computer receives no files. Turn that on there first")
	errNoFolder      = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is not a folder")
	errNoFile        = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is not a file that can be read")
	errChanged       = nodelink.Errorf(nodelink.CodeExplorerStale, "the file changed meanwhile. Open it again")
	errBusy          = nodelink.Errorf(nodelink.CodeExplorerBusy, "too many files of this computer are open at once")
	errNoDrawing     = nodelink.Errorf(nodelink.CodeExplorerMissing, "there is no small picture of it")
	errTooMany       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "this folder has more than %d entries", mostInFolder)
	errSlow          = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "this disk answers too slowly")
	errExists        = nodelink.Errorf(nodelink.CodeExplorerExists, "this name is taken")
	errOurName       = nodelink.Errorf(nodelink.CodeExplorerBadName, "tsynapse needs this name for itself")
	errHoldsOurs     = nodelink.Errorf(nodelink.CodeExplorerDenied, "tsynapse keeps its keys and passwords in this folder, so it stays where it is")
	errFull          = nodelink.Errorf(nodelink.CodeExplorerFull, "this disk has no free space left")
	errInUse         = nodelink.Errorf(nodelink.CodeExplorerBusy, "another program uses it")
	errLocked        = nodelink.Errorf(nodelink.CodeExplorerDenied, "this disk can only be read")
	errOtherDisk     = nodelink.Errorf(nodelink.CodeExplorerDenied, "another disk is connected in this folder, so it was left")
	errHoldsHome     = nodelink.Errorf(nodelink.CodeExplorerDenied, "the home folder is in it, so it stays")
	errNotEmpty      = nodelink.Errorf(nodelink.CodeExplorerNotEmpty, "something was put into this folder meanwhile")
	errMoved         = nodelink.Errorf(nodelink.CodeExplorerStale, "it changed meanwhile")
	errTooDeep       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "there are more than %d folders inside each other", deepest)
	errNoSuchWork    = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "this computer cannot do that with files")
	errTooMuchWork   = nodelink.Errorf(nodelink.CodeExplorerBusy, "too much work with files waits on this computer already")
	errNoJob         = nodelink.Errorf(nodelink.CodeExplorerMissing, "this job is not known here any more")
	errNoUndo        = nodelink.Errorf(nodelink.CodeExplorerStale, "this cannot be undone any more")
	errNotOver       = nodelink.Errorf(nodelink.CodeExplorerBusy, "this job is not over yet")
	errNoTrash       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "this disk has no trash. It can only be deleted forever")
	errInTrash       = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is in the trash already")
	errHoldsTrash    = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "the trash is in this folder, so it stays")
	errIntoItself    = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "a folder cannot go into itself")
	errOtherKind     = nodelink.Errorf(nodelink.CodeExplorerExists, "a file and a folder have the same name there")
	errNotAsked      = nodelink.Errorf(nodelink.CodeExplorerStale, "this question is answered already")
	errChangedSince  = nodelink.Errorf(nodelink.CodeExplorerStale, "it changed since then, so it stays")
	errTooLarge      = nodelink.Errorf(nodelink.CodeExplorerTooLarge, "this disk takes no file of this size")
	errNoAddress     = nodelink.Errorf(nodelink.CodeExplorerBadName, "this is no address of a server")
	errOldPassword   = nodelink.Errorf(nodelink.CodeExplorerLogin, "the password was given for another address, name or key. Type it again")
	errManyServers   = nodelink.Errorf(nodelink.CodeExplorerBusy, "this computer knows %d servers already", mostServers)
	errNotStored     = nodelink.Errorf(nodelink.CodeExplorerFailed, "this computer could not store the server")
	errNoLink        = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "a link stays where it is, because it leads nowhere on another computer")
	errNotWhole      = nodelink.Errorf(nodelink.CodeExplorerFailed, "it did not arrive whole, so it was not kept")
	errDeniedThere   = nodelink.Errorf(nodelink.CodeExplorerDenied, "the server does not allow it")
	errFailedThere   = nodelink.Errorf(nodelink.CodeExplorerFailed, "the server could not do it")
	errNoZip         = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is not a zip, or it is damaged")
	errLargeZip      = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "this zip has more than %d entries", mostInFolder)
	errOtherZip      = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is packed in a way that this computer does not know")
	errLocks         = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is locked with a password")
	errDamagedZip    = nodelink.Errorf(nodelink.CodeExplorerFailed, "it is damaged in the zip, so it was not kept")
	errLeadsOut      = nodelink.Errorf(nodelink.CodeExplorerDenied, "its name leads out of the folder")
	errLinkInside    = nodelink.Errorf(nodelink.CodeExplorerDenied, "a link in a zip can lead anywhere, so it was left out")
	errOnlyDisks     = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "files of another computer go into a folder on a disk of this one, not on a server")
	errNoGuest       = nodelink.Errorf(nodelink.CodeExplorerGone, "this computer takes no files for this job")
	errHalfGone      = nodelink.Errorf(nodelink.CodeExplorerStale, "the beginning of this file is gone, so it begins again")
	errSilentThere   = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the other computer does not answer")
	errBrokeOff      = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the connection to the other computer ended in the middle of a file")
	errNotTakenThere = nodelink.Errorf(nodelink.CodeExplorerUnreachable, "the folder on the other computer is gone, or that computer takes no more files for this job")
	errDeniedAcross  = nodelink.Errorf(nodelink.CodeExplorerDenied, "the account of tsynapse on the other computer may not do that")
	errFailedAcross  = nodelink.Errorf(nodelink.CodeExplorerFailed, "the disk of the other computer could not do it")
	errFullAcross    = nodelink.Errorf(nodelink.CodeExplorerFull, "the disk of the other computer has no free space left")
	errNamedAcross   = nodelink.Errorf(nodelink.CodeExplorerBadName, "the other computer cannot have such a name")
	errLockedAcross  = nodelink.Errorf(nodelink.CodeExplorerDenied, "the disk of the other computer can only be read")
	errNotRead       = nodelink.Errorf(nodelink.CodeExplorerFailed, "the disk could not read it")
)

func asNewName(err error) error {
	if errors.Is(err, syscall.EINVAL) {
		return errBadName
	}
	return err
}

func saidThere(err error) error {
	known := explained(err)
	switch {
	case errors.Is(known, errDenied):
		return errors.Join(errDeniedThere, err)
	case errors.Is(known, errNotRead):
		return errors.Join(errFailedThere, err)
	default:
		return err
	}
}

var saidOfTheOther = map[*nodelink.Error]*nodelink.Error{
	errDenied: errDeniedAcross, errNotRead: errFailedAcross, errFull: errFullAcross, errBadName: errNamedAcross, errLocked: errLockedAcross,
}

func saidAcross(err error) error {
	var known *nodelink.Error
	if !errors.As(explained(err), &known) {
		return nil
	}
	if told, isOther := saidOfTheOther[known]; isOther {
		return told
	}
	return known
}

func explained(err error) error {
	var known *nodelink.Error
	switch {
	case err == nil:
		return nil
	case nodelink.HasCode(err, nodelink.CodeUnavailable):
		return errSlow
	case errors.As(err, &known):
		return known
	case errors.Is(err, trash.ErrNone):
		return errNoTrash
	case errors.Is(err, trash.ErrHolds):
		return errHoldsTrash
	case errors.Is(err, trash.ErrInTrash):
		return errInTrash
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ELOOP):
		return errMissing
	case isNotEmpty(err):
		return errNotEmpty
	case errors.Is(err, fs.ErrExist):
		return errExists
	case isFull(err):
		return errFull
	case errors.Is(err, syscall.EFBIG):
		return errTooLarge
	case isInUse(err):
		return errInUse
	case errors.Is(err, syscall.EROFS):
		return errLocked
	case errors.Is(err, fs.ErrPermission):
		return errDenied
	case errors.Is(err, syscall.ENOTDIR):
		return errNoFolder
	case errors.Is(err, syscall.ENAMETOOLONG):
		return errBadName
	default:
		return errNotRead
	}
}

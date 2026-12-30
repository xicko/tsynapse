# Files

What would lose a file, send it to the wrong place, or open one that nobody chose when somebody changed it by mistake. How files travel is in [files.md](../architecture/files.md) of the architecture.

## Uploads and downloads

| Decision | Why |
| --- | --- |
| On Android an upload reads the chosen file where it lies. A copy is made only when no lasting permission is given, or when 500 files already wait (120 before Android 11) | A copy of a 10 GB video froze the app and needed the space twice. Android forgets the oldest permission silently when there are more than 512, or 128 before Android 11 |
| A file that is chosen again continues an upload only if its SHA-256 is the same. A node reads an unfinished file again when its size or time changed | A name and a size can match while the content differs, and the saved state of a hash does not notice it |
| A user-initiated job moves files from Android 14 on. It names no size to Android, and the worker for older versions stays for transfers that continue from the background | With a size Android holds the job back on a slow network. Such a job may only be asked for while the app is visible |
| On Android more than 100 MB wait while the network is metered. In a group, what is left of all files counts | An upload of 1.5 GB continued over mobile data silently when the Wi-Fi was switched off |
| How long a file is kept counts from its last byte, and for a file with a recipient from its delivery | Counted from the start, a slow upload was discarded before it could finish, and a file for a computer that was off was gone |
| "Send" waits until the list of devices is there | A file for one device would go to every device |
| The notification of a transfer can pause and never cancel | Cancelling throws away what arrived, and a notification does not ask again |
| A deleted group stays closed for its key for a week | Its sender may still be uploading, and the group would come back with the files that were left |
| The zip of a group announces its length before | Without it a download that ends early looks complete |
| A preview is a file named by its own id with `.preview`, not a row and not only the id | As rows, each backup wrote all of them again. The version before removes every content without a row that it knows, but does not see this name |

## What a file may open

| Decision | Why |
| --- | --- |
| The hub finds the type of a file in its content and keeps it in its own field. `mediaType` stays what the sender said | A type that a sender chooses would let a page run with the rights of the hub |
| The hub makes both keys when a computer offers a file to a phone | A key that a device sends could end up in the answer to a wrong request or in a log |
| Between two Android phones a file goes directly, and through the hub only when that fails | The hub needs no copy, and two phones in one Wi-Fi do not have to use the internet |
| A device in the top row of the share sheet has a random token | It gets the files without another press, and other apps could do the same |
| "Send to" of the Explorer is a shortcut to a program, not a `.cmd` file | Windows runs what follows an `&` in the name of a file as a command |
| The page of the desktop app reads a dropped file by a number, not by its path | With a path, the app would have to open whole folders to the page |
| A phone gives the app its folder for screenshots, not access to its photos, also with root | Android has no right that means only screenshots |
| To copy photos of the camera, the app asks for all photos, and with only some of them it says so | With one folder, as for screenshots, each look would read the names of thousands of files, and photos on a memory card or in a numbered folder would be missing |
| What was copied is remembered by its SHA-256, and stays remembered when the switch is turned off | Android gives every photo a new number when it builds its list again, and everything would be copied a second time |
| Screenshots go only to a computer that knows the `shelf`, and never through the hub | An older computer would announce hundreds of them one by one, and the disk of the hub is small |
| The page of a PDF is in the web view of Expo and locks itself, and that view is never transparent | `react-native-webview` (14.0.1) gives a DOM component its props too late on Android, so it stays empty. A system may stop drawing in a view that nobody can see |

## Synced folders

| Decision | Why |
| --- | --- |
| The version of Syncthing is fixed in our code, and it never updates itself | 2.1.3 is the last one that runs on macOS 12 |
| Each joining of a computer has a number | Without it, a computer that was removed and added again would report its emptied folder as deleted files |
| A folder without its mark is not made again | An empty folder in the place of a lost one would delete the files on every other computer |
| A folder is "in sync" only when every computer has read the list of every other one | Each Syncthing alone says that nothing is missing before it has heard of the files of the other |

## The file explorer

| Decision | Why |
| --- | --- |
| `known_hosts` is read with `skeema/knownhosts` (1.3.3) on top of `golang.org/x/crypto` | Alone, the server may show another kind of key than the one that is known, and a good server looks like a stranger |
| The answers to an SMB login are read a second time by us (`watched`) | `go-smb2` (September 2026) looks for a guest only in the first answer. A server that lets unknown names in then looks like a good login, and nothing is signed |
| A certificate that the owner compared is checked by us, with `InsecureSkipVerify` and `VerifyConnection`, in `node/servers/certificate.go` alone | A disk station at home has a certificate of its own, so the usual check can never pass. Without a fingerprint the usual check stays |
| Logging in to a WebDAV server is a small layer of ours over `gowebdav` (0.13.0), and no redirect is followed. Without HTTPS it takes Digest before Basic | The library refuses a name with a space or a `%`, and turns a question into a `GET` after a redirect. Digest does not send the password |
| FTP is asked with `LIST -a` first, and with `MLSD` only where that list lacks a name. A data connection never replaces the TLS session of its control connection (`sessionOfControl`) | In `MLSD` the library takes a link for a file. ProFTPD (1.3.8) refuses every other session, so the second list failed |
| An archive is read with `archive/zip` and `archive/tar` of Go, but the tree of its names, the parts that are read and the checksum are our own (`node/archives`) | `fs.FS` of `archive/zip` refuses a whole archive for one bad name and has no limit. A server needs few, larger reads, and a preview begins in the middle of a file |
| On the phone the list of a zip is read by us before `ZipFile` opens it (`ZipList.kt`) | `ZipFile` takes a list of any length into memory, and tells neither links nor passwords |
| Nothing is unpacked beside an archive for a look | It would need the room of the whole archive, and half of it would stay after a crash |
| `rclone` never works on the disk of a computer for us | `rclone -L purge` (1.76.1) deleted all files behind a link, outside of the folder |
| The trash is code of our own that only renames into the trash of the system | `wastebasket` (2.0.3) asks Windows to delete without a question, and Windows deletes forever what the trash cannot take |
| macOS copies attributes and access rules itself, with `fcopyfile` through `purego`. The rules come after the last name | `golang.org/x/sys` knows no access rules of a Mac. One that forbids deleting forbids a new name, too |
| A copy to another computer in the explorer has its own way, and does not go through `tsyn send` | `tsyn send` puts each file into the folder for received files, lists it there, tells its owner, and takes at most 500 in a group. It cannot ask about a taken name, and a folder with 10,000 files would be 10,000 entries |

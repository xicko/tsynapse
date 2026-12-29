# The file explorer

One explorer shows the files of every device. The reasons are in [files.md](../decisions/files.md#the-file-explorer) of the decisions, and the security guarantees in [security.md](../security.md#the-file-explorer).

## Places and paths

A device has **places**: the home folder, its usual folders such as Documents, each disk, and the root of the system. A path is always inside a place and has `/` between its parts on every system. The app never sees whether a place is a disk or something else.

- **Names are as on the disk.** A byte that is not UTF-8, as in old archives on Linux, is written as `‛` and two hex digits, `caf‛E9.txt`, and `‛` itself twice. So such a file can be opened, too.
- **The usual folders** come from the settings of the system. One that points to the home folder is left out.
- **A disk is what somebody would call one:** what is mounted below `/media`, `/run/media`, `/mnt` or `/Volumes`, a drive of Windows, or a device that is mounted anywhere outside of the system on Linux. Its place is gone as soon as it is taken out.

## A folder

- **The node reads a folder once,** sorts it, and keeps that list for 2 minutes for the next pages. So a file that arrives meanwhile moves nothing. An expired cursor returns `explorer:stale`, and the app starts again.
- **Each list has a mark,** a hash over its entries. A job for the whole folder names it, and the node does nothing when one entry is different by then. A time would not do, because a file that is moved in keeps its old one.
- **Folders come first,** and names sort as people count: `2.jpg` before `10.jpg`.
- **Limits:** 200,000 entries in a folder, 8 kept lists.

## A new folder and a new name

- **Neither ever replaces something.** The node asks the system for a rename that fails when the name is taken (`renameat2` on Linux, `renameatx_np` on macOS, `MoveFileEx` on Windows). A disk that does not know this, such as a drive of Windows in WSL, gets a look first. A name with other capital letters works also where the disk takes both for the same.
- **A name that the system cannot have is refused,** never changed in silence, such as `CON` or one with a dot at its end on Windows.
- **A disk that hangs** can still do it later. The app gets `explorer:unreachable`, and the audit log says that nobody knows.

## The content of a file

The link between hub and node carries JSON, and a video would hold up everything else. So the content takes its own way:

1. The app asks the hub, `GET /explorer/content`, with `Range` if it wants. The node opens the file, and says its size, a version made from size, time and file number, and the first 512 bytes. The hub finds the type in those bytes and never trusts a type that a node names.
2. The hub makes a **ticket** for this device and this length and asks the node to send. A file with another version by then is refused with `explorer:stale`, so nobody gets half of the old and half of the new one.
3. The node sends the bytes as the body of `POST /explorer/tickets/{ticket}`, and the hub passes them on as fast as the app reads. It stores nothing. A ticket is good once.

If the node, the disk or the app breaks off, the other side ends, too, and the app gets fewer bytes than announced. At most 16 files of a device are open at once. The node keeps its computer awake meanwhile, and an update waits.

**Small pictures** are made on the computer, two at a time, so a folder of photos does not send the photos.

## A disk that hangs

A network drive whose server is gone blocks every program that touches it. So a question touches only the place that it names, ends after 15 seconds, and at most 8 wait for the same place and the same folder directly in it (`node/slowdisk`). The next one is refused immediately.

A folder can hold a drive or a link to one. Each folder and each link in a list has 1 second of its own. Then the folder is shown without its time, and the link without saying where it leads. After 2 slow links to the same disk, the others are not asked. The free space of a disk has 2 seconds, then it is left out.

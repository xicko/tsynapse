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

## A disk that hangs

A network drive whose server is gone blocks every program that touches it. So each question ends after 15 seconds, and at most 8 wait for the same place (`node/slowdisk`). The next one is refused immediately, and other places are not affected. The free space of a disk has 2 seconds, then it is left out.

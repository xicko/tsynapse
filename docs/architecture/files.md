# Files

How files are uploaded, kept and handed to a computer or a phone, and how files on the computers are found. The reasons are in [files.md](../decisions/files.md) of the decisions.

## On the hub

The content lies on the disk of the hub under `TSYN_FILES_DIR`, the details are in Postgres.

- **An upload can always go on.** The client creates it, sends chunks at the offset that the hub names, and the hub checks the SHA-256 before the file appears. The row is the truth: a chunk is on the disk before its offset is saved. What broke off is kept for 7 days.
- **A lost answer starts nothing twice,** because the client sends an `Idempotency-Key`.
- **Room is promised when an upload starts.** The hub keeps 1 GiB free. When room is missing, uploads that stopped long ago go first and then old backups, but never the last two good ones.
- **Other features keep contents here, too,** through `core.Contents`. Each is a `core.ContentOwner`, so the cleanup and the backups know what belongs to it.
- **`TSYN_FILES_DIR/.tsynapse` names the database that the folder belongs to.** When it does not match, for example because a disk is not mounted, the hub removes nothing and takes no uploads. **After a change of the disk,** move this file together with the content. If the content is lost for good, delete the files in the app, and the hub takes over the empty folder.

**A group** is a folder, or more than 3 files that were sent in one step. It is one entry in every list and gives one message. The sender makes up its key and sends it with every file, so there is no request that can be missing. The sender also says how many files the group has, and the hub refuses one more. A deleted group does not come back piece by piece. Its download is a zip without compression that is written while it is sent, so the hub needs no room for it.

### What an agent made

"Save to Files" (`POST /agent-artifacts/files`) puts a copy of a page, a document, a picture or a sent file into Files. The app never loads the content for it.

- **What the hub holds** it copies on its own disk (`files.Keep`), with the check of the SHA-256 and the room of an upload. The row appears in one step when the copy is complete.
- **A page or document that an answer only named** the hub asks from the computer, once. When that is away, nothing is saved and the app says why. Of what has a star it then takes the version that it kept, and says that too.
- **A sent file** went straight to its device in most cases, so the hub looks in Files for the same name and size, and asks the computer (`agent.file`) with the hashes of what it found. The computer names the one that is the same, or says at once whether it can send the file and sends it the way of `tsyn send`. When it does not answer or no longer has the file, the one in Files counts, and the app says that nothing compared the content. A folder has no hash, so nothing compares one: it counts only when the computer says that the path is no file, or does not answer. A failure that comes later is told in a message.
- **The name** is the title with the ending of its type. A name that is there already gets a number, such as `Report (2).html`. Nothing is replaced.
- **The same content twice** is not stored again: the app says that it is there and offers to open it. A file that will be deleted does not count, and neither does one inside a group.
- **It stays like a file that somebody uploaded,** without an end, and no other device gets a message. The list names the project in the place of the computer.

## To a computer

| From | To | Way |
| --- | --- | --- |
| any app | a connected computer that receives files | straight, else through the hub |
| any app | such a computer that is off | the hub keeps the file for it |
| a page opened over https | a computer | through the hub, because a browser does not let such a page call an http address |
| a computer, with `tsyn send`, an agent or **Get it here** | an Android phone that fetches files | straight, else through the hub |
| the desktop app | such a phone | straight, else through the hub |
| any other app, and a page | such a phone | through the hub, which wakes the phone |
| any device | every device | through the hub, and each one takes it by hand |

**Straight:** the hub introduces the two. It tells the node who will send what, and gives the sender the address, an id and two keys, one that proves the sender and one that proves the computer. The port of the computer is open only in between. The content never passes the hub.

**Straight to a phone** the phone does the work, because it cannot listen while it sleeps. The sender keeps the file ready and offers it on the hub (`POST /file-offers`). The hub makes the two keys, takes the address from Tailscale, and wakes the phone, which fetches the file with `Range`.

- **The hub takes over** when nobody comes within 10 seconds, when nothing moves for 30, or when the phone says no. The offer stays open meanwhile: a phone that wakes late still fetches straight, and the upload stops.
- **An offer counts for 5 minutes** after the hub last confirmed it. When the hub is away for longer, a computer hands nothing out until it is back.
- **The offer and the upload have the same id,** so the phone goes on at its last byte on either way.
- **The sender asks the hub whether the file arrived.** An offer closes when it is taken or withdrawn, or 5 minutes after the last word of its sender.
- **Of a folder** a computer offers up to 16 files at once, and a phone 3.
- **An older app or hub** does not know offers, so there everything goes through the hub.
- **An Android phone that sends** can hand a file straight to another one, but this is switched off (`HANDS_OUT_FILES`) until two real phones have tried it. Until then it opens no port and sends through the hub. Switched on, it listens on its own Tailscale address, only while the job of the transfer runs. The lock changes nothing. When it moves from Wi-Fi to mobile data, the address stays and the other phone goes on at its last byte. With more than 100 MB left both wait for Wi-Fi. When Android ends the app, the job starts it again and offers the file anew. When the owner pauses it, the offer closes after 5 minutes.
- **The desktop app** gives the place of the file to `tsyn deliver`, which sends it like `tsyn send` and tells how far it is. The app knows the place of what comes from the Explorer or the Finder and of what its own dialog chose, so nothing is copied and the page reads nothing. Of a file that was dropped on the window or pasted the page has only the content. It gives that to the app, which keeps a copy until the file is there or stopped, if 5 GB stay free on the disk. When `tsyn deliver` cannot go on, the page sends the file through the hub itself.

To a computer:

- **The way changes at most once,** and a computer that has the file already does not store it twice.
- **Every side goes on after a restart,** an update or a crash.
- **A file that was never delivered is not deleted in silence.** It waits 30 days. Every device hears of it a day before and when it is deleted.
- **What arrived** is in a list for 30 days, without content.

## On a phone

- **Android moves files in the native module,** also while the app is closed. The app only shows its table. Something has to hold the engine: the visible app, a user-initiated job (Android 14 and newer) or a worker.
- **More than 100 MB left waits on a metered network,** unless the owner allows it.
- **A phone fetches what is for it,** from the hub or from the computer that offers it. A push message without a text wakes it, and it looks every 15 minutes anyway. The list of the hub is the truth.
- **A finished download** goes to Pictures, Movies or Download, each in a folder `tsynapse`. Before Android 10 it stays in the app, because writing there needs a permission for all files.
- **An iPhone and a page** move files only while the app is open.
- **A PDF opens inside the app** with pdf.js in a web view (`view/document`). The web view asks the app for parts of the file, and the app reads them from the hub. A browser and the desktop app show a PDF themselves.
- **The share sheet** sends nothing before a press, except to a device in its top row, which is the press.
- **Screenshots** can go to one computer by themselves. Android gives the app this one folder and no photos. They go straight to the computer and never through the hub. Nothing is deleted there.

## The search on every computer

The app asks each computer that is on. `node/filesearch` asks the list that the system has already, at that moment, and the hub stores neither words nor names.

| System | Asked | What it does not know |
| --- | --- | --- |
| macOS | Spotlight, with `mdfind` | |
| Windows | the index of Windows | folders that Windows does not index |
| Linux | `plocate` or `locate` | what is newer than the list, which is made once a day |
| without an answer of these | a walk through the home folder, for 3 seconds | everything outside of it |

**macOS must not ask in a window that nobody sees.** Without full disk access for `tsyn` the node leaves out the folders for which macOS would ask.

**Get it here** asks a computer to send a file that was found. It goes the way of `tsyn send`. The computer answers at once whether it can, and a failure that comes later is told in a message.

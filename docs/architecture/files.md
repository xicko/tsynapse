# Files

How files are uploaded, stored and delivered to a computer or a phone, and how files on the computers are searched. The reasons are in [files.md](../decisions/files.md) of the decisions.

## On the hub

The content is stored on the disk of the hub in `TSYN_FILES_DIR`, the metadata in Postgres.

- **An upload can always go on.** The client creates it, sends chunks at the offset that the hub names, and the hub checks the SHA-256 before the file appears. The row is the truth: a chunk is on the disk before its offset is saved. What broke off is kept for 7 days.
- **A lost answer starts nothing twice,** because the client sends an `Idempotency-Key`.
- **Room is promised when an upload starts.** The hub keeps 1 GiB free. When room is missing, uploads that stopped long ago go first and then old backups, but never the last two good ones.
- **Other features keep contents here, too,** through `core.Contents`. Each is a `core.ContentOwner`, so the cleanup knows what belongs to it. The backups name its table themselves, in `backup/attachments.go`.
- **`TSYN_FILES_DIR/.tsynapse` names the database that the folder belongs to.** When it does not match, for example because a disk is not mounted, the hub removes nothing and takes no uploads. **After a change of the disk,** move this file together with the content. If the content is lost for good, delete the files and the sessions with attachments or pages in the app. Then the hub takes over the empty folder.

**A group** is a folder, or more than 3 files that were sent in one step. It is one entry in every list and causes one message. The sender generates its key and sends it with every file, so no separate request can get lost. The sender also sends the number of files in the group, and the hub rejects additional ones. Late files do not recreate a deleted group. A group is downloaded as an uncompressed zip that is generated while it is sent, so the hub needs no additional disk space.

### What an agent made

"Save to Files" (`POST /agent-artifacts/files`) copies a page, a document, a picture or a sent file into Files. The app never downloads the content for this.

- **What the hub holds** it copies on its own disk (`files.Keep`), with the check of the SHA-256 and the room of an upload. The row appears in one step when the copy is complete.
- **A page or document that an answer only named** the hub asks from the computer, once. When that is away, nothing is saved and the app says why. Of what has a star it then takes the version that it kept, and says that too.
- **A sent file** went straight to its device in most cases. The hub looks in Files for the same name and size, and the computer says by the hash which one is the same, or sends the file. When it cannot compare them, the one in Files counts, and the app says so. A failure that comes later is told in a message.
- **The name** is the title with the ending of its type. A name that is there already gets a number, such as `Report (2).html`. Nothing is replaced.
- **The same content twice** is not stored again: the app says that it is there and offers to open it. A file that will be deleted does not count, and neither does one inside a group.
- **It stays like a file that somebody uploaded,** without an end, and no other device gets a message. The list names the project in the place of the computer.

## To a computer

| From | To | How |
| --- | --- | --- |
| any app | an online computer that receives files | directly, otherwise through the hub |
| any app | such a computer that is offline | the hub stores the file for it |
| a page opened over https | a computer | through the hub, because a browser blocks requests of such a page to an http address |
| a computer, with `tsyn send`, an agent or **Get it here** | an Android phone that receives files | directly, otherwise through the hub |
| the desktop app | such a phone | directly, otherwise through the hub |
| any other app, and a page | such a phone | through the hub, which wakes the phone |
| any device | every device | through the hub, and each device downloads it manually |

**Direct transfer to a computer:** the hub sets up the connection. It tells the node who will send what, and gives the sender the address, an ID and two keys, one that authenticates the sender and one that authenticates the computer. The port of the computer is only open during the transfer. The content never passes through the hub.

**Direct transfer to a phone:** the phone starts the download, because it cannot listen while it sleeps. The sender offers the file on the hub (`POST /file-offers`). The hub creates the two keys, gets the address from Tailscale, and wakes the phone, which downloads the file with `Range` requests.

- **The hub takes over** when nobody comes, when nothing moves, or when the phone says no. The offer stays open meanwhile: a phone that wakes late still fetches straight, and the upload stops.
- **An offer counts for 5 minutes** after the hub last confirmed it. When the hub is away for longer, a computer hands nothing out until it is back.
- **The offer and the upload have the same id,** so the phone goes on at its last byte on either way.
- **The sender asks the hub whether the file arrived.** An offer closes when it is taken or withdrawn, or at most 5 minutes after the last word of its sender.
- **An older app or hub** does not know offers, so there everything goes through the hub.
- **An Android phone that sends** opens no port and sends through the hub. The way straight to another phone is built and switched off (`HANDS_OUT_FILES`).
- **The desktop app** gives the place of the file to `tsyn deliver`, which sends it like `tsyn send` and tells how far it is. The app knows the place of what comes from the Explorer or the Finder and of what its own dialog chose, so nothing is copied and the page reads nothing. Of a file that was dropped on the window or pasted the page has only the content. It gives that to the app, which keeps a copy until the file is there or stopped, if 5 GB stay free on the disk. When `tsyn deliver` cannot go on, the page sends the file through the hub itself.

For all transfers to a computer:

- **The method changes at most once,** and a computer that already has the file does not store it twice.
- **Every side resumes after a restart,** an update or a crash.
- **A file that somebody deletes on its way does not arrive.** Its recipient stops fetching it and removes the part that it has. A download by another device runs to its end.
- **An undelivered file is never deleted silently.** It is kept for 30 days. Every device gets a message a day before and when it is deleted.
- **Received files** are listed for 30 days, without content.

## On a phone

- **Android transfers files in the native module,** also while the app is closed. The app only shows its state. The engine needs a host: the visible app, a user-initiated job (Android 14 and newer) or a worker.
- **Transfers with more than 100 MB left wait on a metered network,** unless the owner allows it.
- **A phone downloads the files that are addressed to it,** from the hub or from the computer that offers them. A push message without a text wakes it, and it also polls every 15 minutes. The list of the hub is authoritative.
- **A finished download** is moved to Pictures, Movies or Download, each in a folder `tsynapse`. Before Android 10 it stays in the app, because writing there needs a permission for all files.
- **An iPhone and a web page** only transfer files while the app is open.
- **PDF files open inside of the app** with pdf.js in a web view (`view/document`). The web view requests ranges of the file from the app, and the app reads them from the hub. Browsers and the desktop app have their own PDF viewer.
- **The share sheet** only sends after a press. Selecting a device in its top row is such a press.
- **Screenshots** can be sent to one computer automatically. Android gives the app access to this one folder and to no photos. They are sent directly to the computer and never through the hub. Nothing is deleted there.

## The search on every computer

The app asks each computer that is online. `node/filesearch` queries the existing index of the system on demand, and the hub stores neither queries nor names.

| System | Index | Limitation |
| --- | --- | --- |
| macOS | Spotlight, with `mdfind` | |
| Windows | the index of Windows | folders that Windows does not index |
| Linux | `plocate` or `locate` | what is newer than the list, which is made once a day |
| when these do not answer or find nothing | a walk through the home folder, for 3 seconds | everything outside of it |

**macOS must not show a permission dialog that nobody sees.** Without full disk access for `tsyn`, the node excludes the folders for which macOS would ask.

**Get it here** asks a computer to send a file that was found. It works like `tsyn send`. The computer says immediately whether it can send the file, and later errors are reported in a message.

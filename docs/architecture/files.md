# Files

How files are uploaded, stored and delivered to a computer or a phone, and how files on the computers are searched. The reasons are in [files.md](../decisions/files.md) of the decisions.

## On the hub

The content is stored on the disk of the hub in `TSYN_FILES_DIR`, the metadata in Postgres.

- **Uploads are resumable.** The client creates an upload and sends chunks at the offset that the hub returns. The hub verifies the SHA-256 before the file appears. The database row is authoritative: a chunk is flushed to disk before its offset is saved. Interrupted uploads are kept for 7 days.
- **Requests are idempotent,** because the client sends an `Idempotency-Key`. So a lost response never creates a duplicate.
- **Disk space is reserved when an upload starts.** The hub keeps 1 GiB free. If space is needed, it deletes interrupted uploads that were inactive for long first, and then old backups, but never the last two good ones.
- **Other features store content here, too,** through `core.Contents`. Each is a `core.ContentOwner`, so that cleanup knows what belongs to it. Backups name its table themselves, in `backup/attachments.go`.
- **`TSYN_FILES_DIR/.tsynapse` identifies the database that the folder belongs to.** If it does not match, for example because a disk is not mounted, the hub deletes nothing and rejects uploads. **When you replace the disk,** move this file together with the content. If the content is lost permanently, delete the files and the sessions with attachments or pages in the app. Then the hub adopts the empty folder.

**A group** is a folder, or more than 3 files that were sent in one step. It is one entry in every list and causes one message. The sender generates its key and sends it with every file, so no separate request can get lost. The sender also sends the number of files in the group, and the hub rejects additional ones. Late files do not recreate a deleted group. A group is downloaded as an uncompressed zip that is generated while it is sent, so the hub needs no additional disk space.

### What an agent made

"Save to Files" (`POST /agent-artifacts/files`) copies a page, a document, a picture or a sent file into Files. The app never downloads the content for this.

- **Content on the hub** is copied on its disk (`files.Keep`), with the same SHA-256 verification and reservation as an upload. The row is created in one step when the copy is complete.
- **A page or document that an answer only mentioned** is requested from the computer once. If the computer is offline, nothing is saved and the app shows the reason. For an item with a star the hub uses its stored version, and the app says so.
- **A sent file** was usually transferred directly to its device. The hub looks in Files for the same name and size, and the computer identifies the matching one by its hash, or sends the file. If they cannot be compared, the candidate in Files is used, and the app says so. Later errors are reported in a message.
- **The name** is the title with the extension of its type. If the name already exists, a number is added, such as `Report (2).html`. Nothing is overwritten.
- **Identical content** is not stored twice: the app says that it exists and offers to open it. A file that will expire does not count, and neither does one inside of a group.
- **The copy has no expiry date,** like an uploaded file, and other devices get no message. The list shows the project instead of the computer.

## To a computer

| From                                                      | To                                     | How                                                                                  |
| --------------------------------------------------------- | -------------------------------------- | ------------------------------------------------------------------------------------ |
| any app                                                   | an online computer that receives files | directly, otherwise through the hub                                                  |
| any app                                                   | such a computer that is offline        | the hub stores the file for it                                                       |
| a page opened over https                                  | a computer                             | through the hub, because a browser blocks requests of such a page to an http address |
| a computer, with `tsyn send`, an agent or **Get it here** | an Android phone that receives files   | directly, otherwise through the hub                                                  |
| the desktop app                                           | such a phone                           | directly, otherwise through the hub                                                  |
| any other app, and a page                                 | such a phone                           | through the hub, which wakes the phone                                               |
| any device                                                | every device                           | through the hub, and each device downloads it manually                               |

**Direct transfer to a computer:** the hub sets up the connection. It tells the node who will send what, and gives the sender the address, an ID and two keys, one that authenticates the sender and one that authenticates the computer. The port of the computer is only open during the transfer. The content never passes through the hub.

**Direct transfer to a phone:** the phone starts the download, because it cannot listen while it sleeps. The sender offers the file on the hub (`POST /file-offers`). The hub creates the two keys, gets the address from Tailscale, and wakes the phone, which downloads the file with `Range` requests.

- **The transfer falls back to the hub** if the phone does not connect, if there is no progress, or if the phone refuses. The offer stays open: a phone that wakes up late still downloads directly, and the upload stops.
- **An offer is valid for 5 minutes** after the hub last confirmed it. If the hub is offline for longer, a computer stops serving files until it is back.
- **The offer and the upload have the same ID,** so the phone resumes at its last byte with either method.
- **The sender asks the hub whether the file arrived.** An offer closes when it is accepted or withdrawn, or at most 5 minutes after the last request of its sender.
- **An older app or hub** does not support offers, so all transfers go through the hub.
- **An Android phone that sends** opens no port and uses the hub. Direct transfer to another phone is implemented but disabled (`HANDS_OUT_FILES`).
- **The desktop app** passes the path of the file to `tsyn deliver`, which sends it like `tsyn send` and reports the progress. The app knows the path of files from Explorer, Finder and its own dialog, so nothing is copied and the page reads nothing. For a file that was dropped on the window or pasted, the page only has the content. It passes that to the app, which keeps a copy until the transfer is finished or cancelled, if 5 GB of the disk stay free. If `tsyn deliver` fails, the page sends the file through the hub itself.

For all transfers to a computer:

- **The method changes at most once,** and a computer that already has the file does not store it twice.
- **Every side resumes after a restart,** an update or a crash.
- **A file that somebody deletes on its way does not arrive.** Its recipient stops fetching it and removes the part that it has. A download by another device runs to its end.
- **An undelivered file is never deleted silently.** It is kept for 30 days. Every device gets a message a day before and when it is deleted.
- **Received files** are listed for 30 days, without content.

## Downloads of the desktop app

The page passes the ID, the name, the size and the SHA-256 of a file to the app, and `tsyn deliver` downloads it into the folder for downloads of the system.

- **A download resumes at its last byte** after a pause, a crash or a restart of the app. The part, the offset and the state of the hash are saved every 64 MB and when the program ends. The page keeps the list of its downloads and asks for them again when it opens.
- **The part is a hidden file** next to the finished one, `.tsynapse-….download`. A cancelled download removes it at once, and one that nobody continues is removed by the next download after 7 days. The node uses another ending, so neither removes the files of the other, also in the same folder.
- **A group arrives as a folder,** and each of its files resumes separately. A browser still downloads it as a zip, which cannot resume.
- **A running download keeps the page open** while the window is hidden. If the hub is offline for longer than 10 minutes, the hidden page closes and the download continues when the window opens again.
- **Before the app quits,** it names a running download. An update on its own waits for its end.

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

| System                                  | Index                                   | Limitation                                                       |
| --------------------------------------- | --------------------------------------- | ---------------------------------------------------------------- |
| macOS                                   | Spotlight, with `mdfind`                |                                                                  |
| Windows                                 | Windows Search                          | folders that Windows does not index                              |
| Linux                                   | `plocate` or `locate`                   | files that are newer than the index, which is updated once a day |
| if these do not respond or find nothing | a scan of the home folder for 3 seconds | everything outside of it                                         |

**macOS must not show a permission dialog that nobody sees.** Without full disk access for `tsyn`, the node excludes the folders for which macOS would ask.

**Get it here** asks a computer to send a file that was found. It works like `tsyn send`. The computer says immediately whether it can send the file, and later errors are reported in a message.

# Files

How files are uploaded, kept, sent together and handed to a computer or a phone, and how files on the computers are found.

## On the hub

File contents live on the hub's disk under `TSYN_FILES_DIR`; Postgres holds the details. Uploads are resumable: create one, append chunks at the offset the hub reports, and the hub checks the SHA-256 before the file appears.

- **One id, one path.** Content is written to `TSYN_FILES_DIR/<id>` from the first byte and never moves. The row decides whether it is an upload or a file, so completing one is a single update.
- **A lost answer starts nothing twice.** A client that sends an `Idempotency-Key` and gets no answer sends the same request again and hears about the upload it already has. A second one would hold room that nobody uses, and an empty file would appear twice.
- **The row is the truth about progress.** A chunk is flushed to disk before its offset and the state of the hash are saved. After a crash, whatever lies past the saved offset is cut off and sent again.
- **An unfinished upload is kept for 7 days after its last byte**, or until its `expiresAt`. Nothing that is arriving is deleted, unless its own `expiresAt` says so. `keepSeconds` counts from the last byte, so a slow upload does not use up the time its file is kept.
- **A chunk that breaks off is kept.** The hub saves the bytes that arrived, also when it stops or when nothing arrives for 30 seconds.
- **One chunk at a time.** A second append waits for the first, then hears the right offset. A first one that brought nothing for 3 seconds ends at once, because its connection is probably gone. `GET /uploads/{uploadId}` ends such a silent one too, so it names every byte that arrived. It waits at most 45 seconds, and at most 8 appends wait per upload. The newest goes first, because an older one often belongs to a connection that is already gone.
- **A download ends** when the client takes less than 64 KiB in 30 seconds or when the hub stops. The client asks for the rest with a range.
- **Space is promised when an upload starts.** The hub counts what unfinished uploads still need and keeps 1 GiB free. `GET /file-space` reports the rest as `availableBytes`. After an hour without progress an upload loses the promise but keeps its content, and goes on if there is still room.
- **Space is taken back when it is needed.** When an upload does not fit, the hub discards uploads that stopped more than a day ago, the one that stopped first before the others, and only as many as it needs. If that would not be enough, it discards none. If it is still not enough, old backups make room, but never the last two good ones. `availableBytes` counts all this space as free, and `unfinishedBytes` says how much unfinished uploads hold.
- **A preview is a file beside the content,** `TSYN_FILES_DIR/<id of the preview>.preview`, and the row of its file has its id, size and SHA-256. Its file never changes: a new preview gets a new id and the old one is removed, so a backup can hold it with a hard link. The hub makes one for a picture when somebody first looks, and the sender adds one for a film (`files/previews.go`).
- **A preview that is gone or damaged** is found when somebody asks for it. The hub forgets it, and makes that of a picture again. A film then has none. While the disk is not mounted, nothing is forgotten.
- **Older previews** were rows of `file_thumbnails`. A few seconds after its start the hub begins to move them, 20 at a time with 5 seconds between, and reads each from where it is. An old backup brings such rows back, so the table and the move stay.
- **Cleanup** runs at start, then every minute for expired files and every hour for content without a row and rows without content. `TSYN_FILES_DIR/.tsynapse` names the database the directory belongs to. If it does not match, for example because a disk is not mounted, the hub logs an error, removes neither, and answers 503 to new uploads and chunks.
- **Other features keep contents here, too,** through `core.Contents`. Pictures and files for agents lie in the same directory under ids of their own, and their rows belong to `agents`. A feature that does so is a `core.ContentOwner`, so the cleanup, the check of a missing disk and the backups know its contents.
- **After a disk change**, move `.tsynapse` together with the content. If the content is lost for good, delete the files in the app. The hub takes over an empty directory once no file or upload is left.

### Files that are sent together

A folder, and more than 3 files in one step, are one entry in every list: a **group**. It belongs to one sender and to one recipient or none. Its files have a `folder` inside it, and there are no groups in groups.

- **The sender names a group, the hub makes it.** Every `POST /uploads` and `POST /upload-introductions` of the group carries the same `key`, `name` and `count`, and its own `folder`. The hub finds or creates the group by sender and key in the transaction that creates the upload, so there is no group without a file and no request that can be missing. The key of one sender never opens a group of another.
- **`GET /file-entries`** lists files and groups together: the newest, the oldest or the largest first. A file of a group is only in its group there. `GET /files` still lists every file, for older apps, and only those of one group with `groupId`.
- **`count` is what the group has and what still comes.** `arrived` is what the hub has now, and `delivered` what the recipient has. A file that was deleted counts in neither.
- **A group ends with its last file.** The row stays for a week without being listed, so that a late file still finds it. Whoever deletes a group ends it: what is still on its way is refused with 410, so it does not come back piece by piece.
- **`GET /file-groups/{groupId}/content`** is a zip without compression that is written while it is sent. The hub needs no room for it and holds 64 KiB of it at a time. The length is known before the first byte, because the hub writes the same zip without the contents first. So a browser shows how long it takes, and an answer that ends early, for example because a file was deleted, is an error for every client. It cannot go on where it stopped.
- **Several things are deleted in one request** with `POST /file-deletions` and `POST /notification-deletions`, up to 500 at a time, in one transaction. What is already gone is passed over.
- **One message for a group**, when its last file is there. If nothing came for 10 minutes and some are missing, the message says "38 of 40 files", and another one follows when the rest arrives. The hub counts in the row of the group, so a restart changes nothing.
- **On a computer** the files land in a folder with the name of the group. The node writes down which folder that is, so all files of the group end there, also after a restart and when some came straight and some through the hub. A second group with the same name gets a number. A node from before groups puts all files into the one folder.
- **The app makes one group of each folder** and one of the loose files when there are more than 3 (`bundles.ts`). Its transfers have the key of their group, and the list of transfers draws one row for each key, with the speed of all its files together. The Files page asks for `/file-entries` and takes `/files` from a hub that does not know it. The same hub refuses the field `group`, so the app sends the file once more without it.
- **On a phone** each file of a group is a row of its own with the group in it. Pictures and videos go where the others go, the rest to `Download/tsynapse/<group>/<folder>`. The progress notification has one line for a group, and its buttons act on all of it. The end is told once: when no file moves any more, or for a group that comes by itself with its last file. If some are still missing after 10 minutes, a worker tells how many came.
- **A folder chosen on a phone** is read with one permission for the whole folder. The phone gives it back when neither the sheet nor a transfer needs a file of it.
- **`tsyn send`** sends a folder, or more than 3 files, as a group. The key of the group comes from its files, their sizes and times, so the same command goes on after an interruption, and a changed folder is sent as a new group.

### The Files page

The page has tabs (`PageTabs` of `packages/ui`), and `tab` in the address says which one is open.

| Tab | What it shows |
| --- | --- |
| Files | What the hub has. The search, the room and at most one low line stand above the list and scroll away with it |
| Arrived | What came to this device, one row for each file, on a phone only. A press opens it, the menu has the rest, and one press clears them all. A download that still runs is a card above them |
| Sent | What this device is sending now, and below it what reached any device in the last 30 days |
| Synced folders | [The folders](folders.md) that are the same on several computers |

- **Nothing that arrives makes the list smaller.** One line of 44 px tells the most urgent thing and leads to its tab: a file that needs help, then what is moving, then what is paused, then what arrived (`transfer-news.ts`).
- **What arrived is new until somebody looked.** The ids of the files that were seen are kept on the device (`seen-arrivals.ts`). The number beside "Arrived" and the line go with them, the rows stay until they are cleared.
- **"Open in another app"** on Android gives a film, a sound, a picture or a PDF to another app without a download. That app gets the address of `GET /files/{fileId}/view`, the type that the hub found and the name, and reads what it needs with ranges. When no app takes such an address, the page says so and asks for a download.
- **A finished upload has no button to close it.** It is a row in "Sent" until the tab was looked at, and it is left out when the list of the hub has it already.

### Transfers on Android

`apps/mobile/modules/tsynapse-native` moves the files itself, in `transfers/`. The app only shows the rows of its table and passes on what the person taps. An iPhone, a page and the desktop app use the engine in TypeScript behind the same interface.

- **The row is the truth.** Each step is saved before the next request, so a process that ends in any moment goes on from there. An upload asks the hub for the offset, a download flushes every 64 MiB and reads its part again to know the hash.
- **Something has to hold the engine:** the visible app, a user-initiated job (Android 14 and newer) or a worker. Without one it stops at once and keeps its place. A job that sees no new byte for 10 minutes gives up its time, and Android starts it again after 30 seconds, then later and later. The app that comes to the front, a network that arrives and a check that reaches the hub start it at once.
- **A chunk has up to 64 MiB** and is read from the file while it is sent, with a buffer of 256 KiB. A download is one request from the offset to the end.
- **After a change of the network** a connection that moved nothing for 5 seconds is ended and opened again.
- **More than 100 MB left waits on a metered network.** The files of a group count together. The rule is checked when a transfer starts, before each chunk or request, and when the cost of the network changes. A chunk that is on its way is cut, and one short question to the hub or the computer says how much of it arrived. A waiting transfer takes no lane, so smaller ones overtake it.
- **Two jobs share the work.** One needs any network and ends when nothing may move. The other needs an unmetered network and stays until everything is done, so that Android stops it with the Wi-Fi and starts it again with the next one. Both show the same notification. Older versions of Android have two workers with the same constraints.
- **"Stop" in the list of active apps** pauses everything. The first thing the engine does in a new process is to read why the last one ended.
- **The notification** shows the file or the number of files, percent, speed and time left. It appears after a second and a half, so a small file does not flash. How a transfer ended is told only while the app is not in front. When downloads ended, there is one message for all of them, which opens and shares what arrived.
- **A finished download goes to the folders of the phone:** pictures to Pictures/tsynapse, videos to Movies/tsynapse, the rest to Download/tsynapse. It arrives in the cache first. After its hash was checked it is copied through MediaStore, and other apps see it only once it is complete. That needs no permission, but twice the room for a moment. A file with the same name is never replaced.
- **When the folder does not take a file** that somebody asked for, it stays in the app and can be opened, shared and saved from there. Before Android 10 this is always so, because writing to a shared folder needs a permission for all of them there.

### Files for a phone

An Android phone from version 10 on can be chosen like a computer. The sender uploads to the hub, and the phone fetches the file, also while the app is closed.

1. The phone reports `receivesFiles` with its facts. The switch "Fetch files sent to this phone" in Background services turns it off, and then nobody can choose the phone.
2. When a file for it is complete, the hub sends a push message with nothing but `nudge: files`. The phone shows nothing for it and starts a worker.
3. The worker asks `GET /waiting-files`, gives each file to the engine and tells the hub with `PUT /files/{fileId}/delivery` that it arrived, or why not. It also looks with the battery report every 15 minutes, so a lost push message only costs time.

- **The list of the hub is the truth.** A file leaves it only with a report, so a report that was lost is sent again with the next look. The phone remembers the last 100 files that it took and those that were stopped on it, so none comes twice.
- **The usual rules apply:** three files at a time, and one with more than 100 MB left waits for Wi-Fi.
- **A download that was stopped on the phone** is not started again. The hub hears about it, keeps the file, and the details of the file say so. One that ended with a problem, such as a full phone, is tried again after 6 hours.
- **An older hub** does not know the path or the fact. The phone then reports its facts without the new one and fetches nothing.

### The share sheet of Android

- **Files of any type, text and links** can be shared to tsynapse. Files open the upload sheet with the device chosen last on top, text and links are added to the note that is being written. Where there are agents, or a text is shared while the [clipboard of all devices](clipboard.md#on-an-android-phone) is on, a sheet asks first (`features/share/share-sheet.tsx`): the files or the notes, the clipboard, a question to whoever has room, a new agent, or one of the 8 agents that changed last. Nothing is sent before a press. The files wait until the app is unlocked and a hub is known.
- **Files are read where they lie.** Android gives the app a permission for each address. Where it lasts, the upload goes on after a restart. Where the other app gives it only for now, the app makes a copy, as for the file picker.
- **For an agent it becomes a draft.** Text goes behind what is already written in the message field, into the box "Ask anything", or into the first prompt of a new agent, and files become attachments there. Words that another app sends together with a picture come along too, but not for the devices. When a share starts the app, it asks the hub for up to 1.5 seconds whether there are agents, and without an answer it goes the way without them, unless this device already started one.
- **Up to 8 devices are in the top row** as sharing shortcuts, for pictures, videos, sound and documents. A press sends the files at once and opens the Files page, where the transfer can be stopped. The app renews the row when the devices change. Text is not offered there, because a note goes to every device.

### Screenshots that go to a computer

An Android phone can send every new screenshot to one computer, also while the app is closed. The switch is in Background services. It is off until somebody turns it on, and only what is taken after that is sent.

- **The app reads one folder and no photos.** The picker of Android opens at the folder for screenshots, `Pictures/Screenshots` or `DCIM/Screenshots`, and gives the app only that one. The app takes no folder with another name, so neither the camera nor what tsynapse saved itself is ever sent.
- **Android wakes a worker when a picture was added or changed** (`schedule/ScreenshotWorkers.kt`). That trigger needs no permission and says nothing about the picture. The worker looks into the folder, and starts another one that sends only if there is something new. The look every 15 minutes catches what the trigger missed.
- **New is what was changed after the switch was turned on and is not in the list of sent ones.** The list has the name, the time and the size, so a screenshot that was cut afterwards goes once more, beside the first. A name that starts with a dot is a file that Android still writes.
- **They go straight to the computer and never through the hub.** The hub only introduces the two, as for any other file. While the computer is off, the hub cannot be reached or more than 100 MB wait on a metered network, they stay on the phone, and the page says how many and why.
- **They have a list of their own** (`screenshots/`) and are no transfers, so they take no lane from what somebody sends by hand, and "Stop" in the list of active apps does not pause them.
- **A shelf on the computer.** The introduction names a `shelf` with the kind and the time. The node puts the file into `Screenshots/<phone>/<year-month>` in its folder for received files and gives it that time. It tells neither the owner nor the hub, so 200 screenshots make no 200 messages and no 200 rows. The answer has `shelved`. Without it the computer is too old, and the phone sends nothing.
- **Nothing is deleted.** A screenshot that is deleted on the phone stays on the computer.

### Straight to a computer

A file can be for one computer. If that computer runs a node with `files`, the sender gives it the content directly and the hub only introduces them.

| From | To | Way |
|---|---|---|
| any app: phone, browser, desktop | a connected computer that receives files | straight, else through the hub |
| any app | such a computer that is not connected | the hub keeps it until the computer is back or the file expires |
| a page opened over https | a computer | through the hub, because a browser does not let such a page call an http address |
| any device | an Android phone that fetches files | through the hub, which wakes the phone |
| any device | every device | through the hub, and each one takes it by hand |

1. The app sends name, size and SHA-256 to `POST /upload-introductions`. The hub tells the node with `files.expect` who will send what, and answers with the address of the computer, an upload id and two keys. The first key proves the sender, the second one proves the computer.
2. The app asks the computer for the offset and sends chunks, with the same requests that the hub takes for `/uploads/{uploadId}`. After the last chunk the computer compares the hash, gives the file its name and only then answers that all of it arrived.
3. If the app gives up on the straight way, it uploads the file to the hub with the same `Idempotency-Key` and the computer as `recipientId`. The hub nudges the node with `files.look`, and the node asks for waiting files, fetches them and reports the result. The row of the transfer says which way was used.

- **A computer that has the file does not store it twice.** The key of the introduction is also the key of the upload. When only the last answer was lost, the node recognises the file on the hub and reports it as delivered. It remembers finished files for 7 days, also after a restart.
- **The way changes at most once per transfer.** Once the hub is chosen the rest goes there, from the first byte, because the hub has none of the content yet. The computer keeps what it has and fetches only the rest.
- **A break is not the end of the straight way.** After a break the app asks for a new introduction with the same key, and the computer says at which byte it is. While the hub cannot be reached the app only waits, because then it is most likely the phone that has no network.
- **An introduction** that nobody uses ends after a minute, and an upload without progress after 10. Questions about it are not progress. The port is open only in between. What arrived stays for a day, and the next introduction with the same key goes on there.
- **A node goes on after a restart, an update or a crash.** Every 64 MiB, and when a transfer stops, it writes the content to disk and then saves the offset and the state of the hash in a file next to its settings. So a crash costs at most the last 64 MiB. This works for several files at once. If the hidden file has another size or time than the saved one, the node reads it again and compares the hash. If the hash of a continued file is wrong at the end, the node fetches the file once more from the first byte.
- **Leftovers end by themselves.** An unfinished file from the hub is removed 7 days after its last byte, or as soon as the hub does not offer it any more. One that came directly is removed after a day, or earlier when a new file needs the room. When the owner turns receiving off or uninstalls the node, all of them are removed, and the records with them. After a change of the folder, what lies in the old one also ends after that time.
- **Small files overtake large ones.** The node fetches two files at a time: one of up to 64 MiB and one that is larger. In both groups the one with the least left comes first, and the node asks for the list again when the hub nudges it. Two large files still wait for each other.
- **The app gives up on a computer** that has nothing yet at the first failure, and on one that has a part after three introductions without a new byte. For a computer that the hub cannot reach and that has 1 GB or a tenth of the file, it waits 10 minutes. The owner can take the hub at any time.
- **The node takes every waiting file.** The hub offers 100 at a time, and the node asks for the next ones after the last id. A file that cannot be stored after its download is not fetched again for 15 minutes, then twice as long after each failure, up to a day. The reason shows in the details of the file.
- **A file waits for its computer or phone for 30 days**, or for `keepSeconds` if that is longer. `keepSeconds` starts when it was delivered. While it is fetched, the file stays for at least 7 more days. An `expiresAt` that the client names is a fixed limit instead.
- **A file that was never delivered is not deleted in silence.** Every device gets a message a day before and one when it is deleted, with what the computer said the last time. A hub that was off in the meantime sends the first one when it is back and waits another day.
- **A delivered file stays on the hub** as long as the sender asked for, and other devices see it in the list. It sends no push message.
- **The computer says what arrived.** Once a file has its final name, the node prints a message for the desktop app, such as "contract.pdf from phone". It waits 2 seconds for more, and sums up more than three. A node that runs as a service prints nothing. The app gives `TSYN_RECEIVE_DIR` to `tsyn news` as well, which then leaves these files to the node. When the installed node works instead, `tsyn news` tells these files itself: one through the hub as soon as the hub has it, and a direct one from the list below.
- **The hub keeps a list of what computers and phones received**, for 30 days: name, size, sender, recipient, time, and which way it went. It has no content. For a file through the hub the report of the delivery adds the entry. For a direct one the node reports `files.received`, and keeps the report with its record of the file until the hub took it. A report that comes twice adds nothing. `GET /file-arrivals` lists them, and `DELETE /file-arrivals` clears the list.

### The search on every computer

`GET /file-search?nodeId=&query=` asks one computer for files by name. The app sends one request for each computer that is on, so a slow one holds nobody up. Nobody keeps an index for it: `node/filesearch` asks the list that the system has already, at the moment of the search, and the hub passes the answer on without storing it.

| System | Asked | `source` | What it does not know |
|---|---|---|---|
| macOS | `mdfind`, with a query for the name | `spotlight` | |
| Windows | the index of Windows, through `Search.CollatorDSO` in a fixed PowerShell script | `windows_search` | folders that Windows does not index |
| Linux | `plocate`, or `locate` | `locate` | what is newer than the list, which is made once a day |
| each one, when its list does not answer or finds nothing | a walk through the home folder, for at most 3 seconds | `walk` | everything outside the home folder |

- **Every word must be in the name**, in any order, without regard to case and accents. The node checks this itself for each name it hears, so the systems only have to find candidates.
- **The order** is the exact name, with or without its ending, then names that begin with the words, then the others. In each group the last changed comes first. At most 100 are answered. While it reads, the node keeps 500 names of each group from the home folder and 500 from elsewhere, so an exact name is not lost behind thousands of others.
- **`complete` is false** when there are more, when time ran out or when a folder could not be read. The app says so, and also what the system does not know.
- **Left out** are `.git`, `.worktrees`, `node_modules`, caches and the bin.
- **The walk goes level by level**, so the folders near the top are seen first, and hidden folders and `Library` last. It reads four folders at a time and follows no link.
- **Windows is asked twice.** Its index knows words, so names with a word that begins with the text come after about a tenth of a second. What is only inside a word needs a look at every name, which takes seconds. When the time is over before that ends, the names that came already are the answer, and it is not `complete`. The index answers a node that runs as a service, too.
- **macOS must not ask in a window that nobody sees.** Without full disk access for `tsyn`, the walk skips the folders for which macOS would ask, and of files that Spotlight names there, the node does not read the size and the date. With it, every folder is like the others.
- **Time.** Most answers take less than a second. The node stops after 9.5 seconds and the hub after 10, because the index of Windows can need that long for its first answer after a pause. When the app leaves the search or asks for other words, the request ends, and with it the program on the computer.
- A node that is too old answers `outdated`, and the app says that `tsyn` there needs an update.

Computers that sleep stand below the answers. Each one has a button that wakes it, and *Wake all* wakes all of them. The page waits as every other one that wakes a computer, and asks each computer as soon as its node is there. Nothing keeps it awake afterwards, so it sleeps again by its own rules. A computer that woke gets its place below the answers that are there already.

In the app the page *Search all computers* asks after a pause of 400 ms. The search with ⌘K never asks a computer: its last entry opens this page with the same words.

### A file that somebody asks for

`POST /file-requests` asks a computer to send a file that lies there: with `nodeId`, `path` and, for another device than the calling one, `to`. In the app this is *Get it here* at a file that the search found.

- **The computer looks first and answers at once.** The file must be a normal one. A link is followed, and the file it leads to must be a normal one too. A folder, a file that is gone and a file that `tsyn` may not read are refused with the reason. The answer has the name and the size.
- **A large file is not sent unasked.** With `largestBytes` a larger file is only measured, and the answer says `sent: false`. The app asks above 1 GB, and sends the request again without a limit after a yes. A file above 64 GB is always refused.
- **Then it goes like `tsyn send`**, through `node/send`: straight to a computer that is on, and otherwise through the hub, whose limits hold as for every upload. The computer sends two such files at once and lets up to 100 wait.
- **A device that does not receive files** gets it through the list of files, where every device sees it. The hub deletes it after a week. A file for one device stays on the hub for a week after it was delivered.
- **The same request sends once.** The node remembers the `Idempotency-Key` for an hour, and the key of the upload is made from it as well, so a request that comes again after a restart of the node finds the upload that it began. Another request for the same file sends it again.
- **What fails later is told.** The node reports `terminal.fileNotSent` with the reason, and every device gets a message. The report waits in memory while the hub is away. A request that was not finished is forgotten when the node ends, so an update of `tsyn` waits for it, and a computer does not go to sleep over it.
- **It ends with the trust.** When the hub no longer trusts the computer with `terminal`, or the computer turns it off, what is being sent stops.
- **macOS must not ask in a window that nobody sees.** In Desktop, Documents and the other folders that it protects, the node refuses unless `tsyn` has full disk access. It finds out by opening a file that needs this access, for which macOS never asks.

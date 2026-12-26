# Files

How files are uploaded, kept and handed to a computer or a phone, and how files on the computers are found. The reasons are in [files.md](../decisions/files.md) of the decisions.

## On the hub

The content lies on the disk of the hub under `TSYN_FILES_DIR`, the details are in Postgres.

- **An upload can always go on.** The client creates it, sends chunks at the offset that the hub names, and the hub checks the SHA-256 before the file appears. The row is the truth: a chunk is on the disk before its offset is saved. What broke off is kept for 7 days.
- **A lost answer starts nothing twice,** because the client sends an `Idempotency-Key`.
- **Room is promised when an upload starts.** The hub keeps 1 GiB free. When room is missing, uploads that stopped long ago go first and then old backups, but never the last two good ones.
- **Other features keep contents here, too,** through `core.Contents`. Each is a `core.ContentOwner`, so the cleanup and the backups know what belongs to it.
- **`TSYN_FILES_DIR/.tsynapse` names the database that the folder belongs to.** When it does not match, for example because a disk is not mounted, the hub removes nothing and takes no uploads. **After a change of the disk,** move this file together with the content. If the content is lost for good, delete the files in the app, and the hub takes over the empty folder.

**A group** is a folder, or more than 3 files that were sent in one step. It is one entry in every list and gives one message. The sender makes up its key and sends it with every file, so there is no request that can be missing. A deleted group does not come back piece by piece. Its download is a zip without compression that is written while it is sent, so the hub needs no room for it.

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
- **A PDF opens inside the phone app** (`view/document`), on the page that HTML files have too. `reader-view.tsx` is an Expo DOM component with pdf.js, so it runs in a web view with bundled files. It has no address of the hub: it asks the app for a part of the file, and the app reads it with a range of 256 KB or a few of them from `GET /files/{fileId}/view`, up to four times. Only what is looked at is loaded. Two fingers or two taps make a page larger. The two decoders for scanned pages (JBIG2 and JPEG 2000) are WebAssembly and are read only when a page needs them. A browser and the desktop app open the address, because they show a PDF themselves.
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

- **Files of any type, text and links** can be shared to tsynapse. Files open the upload sheet with the device chosen last on top, text and links are added to the note that is being written. Where there are agents, a sheet asks first (`features/share/share-sheet.tsx`): the files or the notes, a question to whoever has room, a new agent, or one of the 8 agents that changed last. Nothing is sent before a press. The files wait until the app is unlocked and a hub is known.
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
| --- | --- | --- |
| any app | a connected computer that receives files | straight, else through the hub |
| any app | such a computer that is off | the hub keeps the file for it |
| a page opened over https | a computer | through the hub, because a browser does not let such a page call an http address |
| any device | an Android phone that fetches files | through the hub, which wakes the phone |
| any device | every device | through the hub, and each one takes it by hand |

**Straight:** the hub introduces the two. It tells the node who will send what, and gives the sender the address, an id and two keys, one that proves the sender and one that proves the computer. The port of the computer is open only in between. The content never passes the hub.

- **The way changes at most once,** and a computer that has the file already does not store it twice.
- **Every side goes on after a restart,** an update or a crash.
- **A file that was never delivered is not deleted in silence.** It waits 30 days. Every device hears of it a day before and when it is deleted.
- **What arrived** is in a list for 30 days, without content.

## On a phone

- **Android moves files in the native module,** also while the app is closed. The app only shows its table. Something has to hold the engine: the visible app, a user-initiated job (Android 14 and newer) or a worker.
- **More than 100 MB left waits on a metered network,** unless the owner allows it.
- **A phone fetches what is for it.** A push message without a text wakes it, and it looks every 15 minutes anyway. The list of the hub is the truth.
- **A finished download** goes to Pictures, Movies or Download, each in a folder `tsynapse`. Before Android 10 it stays in the app, because writing there needs a permission for all files.
- **An iPhone and a page** move files only while the app is open.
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

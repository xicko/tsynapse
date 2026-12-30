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

## Looking into an archive

A `.zip`, `.tar`, `.tar.gz` or `.tgz` opens like a folder, and its entry has `isArchive`. The path goes on through it, `Documents/Trip.zip/day/a.txt`, so the list, the order, the search, the details, the content and a copy out of it need no request of their own. The list then names the `archive`, and nothing in it can be changed. A real folder called `x.zip` stays a folder.

- **A zip is not unpacked for a look.** Its list is at its end, so the node reads that, and later only the part of the file that is opened. For a zip of 1 GB with 1,000 files that was 140 KB. On a server it asks for these parts only, for every kind of server.
- **A tar has no list,** so the node goes through it once, from the head of one file to the next. A `.tar.gz` has to be read as a whole for that. The app gets `explorer:reading` and asks again each second. Without a question for 30 seconds the node stops.
- **Only the names stay, in memory,** for 8 archives and 2 minutes. An archive that changed is read again. Nothing is written to the disk.
- **Names are cleaned while they are read.** One that leads out, begins at the root or has a drive letter is left out, and of two with the same name the first counts. The first folder of the archive says in `notShown` how many entries that were and why, and the app writes it below the list. When no name is left, the archive answers `explorer:damaged`. A link is shown and never followed.
- **Limits:** 200,000 entries, 32 MB for the list, 200 folders inside each other. An archive beyond one of them answers `explorer:too-large`. A file above 1 GB that would become more than 200 times as large stays packed.
- **A zip with a password** answers `explorer:locked`, and a broken one `explorer:damaged`. Each file of a zip is compared with its checksum when it is read as a whole. (`TestALockedZipSaysSo`)
- **There are no small pictures** for a `.tar.gz` and for an archive on a server, because each one would need everything before it. A file far inside a large `.tar.gz` is not shown, only copied out.
- **An archive inside an archive** is copied out first, and its details say so.

**The phone** does the same for a zip of its own, with what Android has (`ZipFile`), and takes no tar. It has smaller limits, 100,000 entries and 16 MB for the list. It leaves an archive closed as a whole when one name leads out of it, as Android does since version 14, and when one file has a password. The app says which of the two it is. A file that is opened is unpacked into the cache of the app, up to 256 MB. The cache keeps at most 512 MB and nothing longer than an hour after the next look. (`no name leads out of an archive`, `a locked zip says so`, `a small archive cannot become a large one`)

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

## Work that takes longer

Deleting, copying, moving and counting can take minutes, so they are **jobs**. The computer does them, not the app, so they go on when the app closes.

- **A job survives a restart.** It is a small file in the settings folder of the node with what it is about and how far it is. When the node starts again, it goes on. What is gone by then counts as done.
- **Two at a time,** the others wait, at most 100. The computer stays awake meanwhile, and an update waits.
- **A job is about files, not about names.** It keeps when each chosen file was made, and leaves another one that has the name by then, for example after a long time off. That is asked again right before and right after a file goes to the trash, and before it comes back. A disk that does not tell this time, such as a drive of Windows seen from WSL, is not compared, and neither is what a slow one has not told after 5 seconds.
- **One file that fails does not end it.** The first 20 are kept with their reason. A job is `failed` when nothing came through, or when the disk was full: it stops there, and what came through stays.
- **When the other side does not answer,** a server or another computer, the job waits (`away.go`). It asks again after 2 seconds, then after longer pauses of at most 30 seconds. `isAway` says so, and the app shows the same words for both. The job takes no turn, so other jobs go on, and the computer stays awake for the first 5 minutes. After 5 minutes the job fails for a server, and after 24 hours in which this computer was awake for another computer. A wrong password, another key and a missing right fail at once. (`TestAServerThatRefusesIsNotAskedAgain`)
- **"Everything in this folder"** is compared with the mark of the list, and each name that shall stay has to be in it. Otherwise the job does not begin, and the app gets `explorer:stale`.
- **The hub hears that a job changed,** at most once a second, and passes on `explorer.job.updated` without a name. The app then asks the computer.
- **An upload gives up** only after 5 minutes without progress and at least three tries, because a server that has just come back often refuses the first ones. While it waits, `doneBytes` stays where it was.
- **The line at the bottom of a folder tells what ended while that folder is open.** What went well is there for 10 seconds with "Undo". What failed says its name, the time and the reason, and stays until the owner closes it, opens another folder or begins something new. What ended before is never told there, so an old failure does not follow a new copy.
- **"Try again" runs the same job again,** `POST /explorer/jobs/{jobId}/retry`, for what is missing. `canRetry` says when that is possible: after a failure, or when files were left out. A zip that was made has none, because a second try would not open it again. An undo and a job of the phone itself have none either.
- **The end of a job of more than a minute gives one push message,** also when it failed, but not when somebody stopped it. The node keeps the news with the job until the hub has taken it, so a restart of either loses nothing. The message opens the folder. An app that is open shows it as a short message on the page instead, and leaves the push message out. The event for that is `explorer.job.updated` with `isNews`.
- **A short message in the app is left out** when a visible folder of the same device already says the same in its line. One with problems always comes.
- **A job is forgotten a day after its end.** When the capability is turned off, every job stops.

### The trash, and bringing back

- **A file goes to the trash of the system,** so the owner finds it there on the computer, too: that of the desktop on Linux with one on each disk, the one of macOS, and `$Recycle.Bin` on Windows. It only ever moves. A disk without a trash, such as a network drive, answers `explorer:unsupported`, and the app can offer to delete forever.
- **The job writes down each step,** in a file beside it. `POST /explorer/jobs/{jobId}/undo` makes a new job that goes through them backwards. It replaces nothing: when the name is taken by then, that file stays in the trash and is among the problems.
- **Only a job that is over can be undone.** After a stop the undo waits until the file in work is done, so it knows every step. The steps are written through to the disk at the end. When they are lost all the same, the undo fails and says so, and the files stay in the trash.
- **Deleting works on a full disk, too.** The job then lives only in memory until there is room again, so a restart before that ends it.
- **What can be undone stays in the app** under "Last changes", in the menu of a folder that also has the order. Everything from the last day that can be undone or that failed is there, with its button. It comes from `canUndo` and `canRetry` of the jobs, so it is the same on every device of the owner.
- **A second press gives the same job,** and after a day the steps are forgotten. The files stay in the trash.
- **A folder that holds one of tsynapse or another disk** stays as a whole, because it would go along.

### The trash of a phone

- **Android has none for files,** so the app keeps one on each volume: `.Trash/files`, with a note for each item in `.Trash/info`, in the format of the trash of a Linux desktop. The note says where the item was, relative to its volume.
- **"Put back" reads the note.** It makes the folders again when they are gone, also for one file out of a folder in the trash, and asks as every job does when the name is taken. Undoing it writes the note again.
- **Without a note, or when its volume is not connected,** the item stays in the trash. The app says why and offers "Move". Only a phone puts back this way, because a computer has no place for its trash in the explorer.

### Copying and moving

- **A file gets its name when it is whole.** Until then it is `.tsynapse-<job>.part` beside its place. A stop or a full disk takes that part away. The files before it stay. A source that changes while it is read is not taken.
- **After a cut, a restart or "Try again" a large file goes on** from the part that is there (`goon.go`). Every 64 MB the job notes how far it is and the hash up to there. It goes on only when size and time of the source are the same and the end of the part matches the source. On a disk the whole part is compared with that hash first. Otherwise the file begins again.
- **A large file out of an archive goes on, too,** and only while the archive is the same one. The archive is read from the start of that file again, so its checksum still counts.
- **A file that went on is checked before it gets its name.** On a disk, out of an archive, and for a move to a server, all of it is read again and compared with the hash of the source. For a copy to a server 32 samples and the place where it went on are compared, because the source is still there. When something differs, the part goes away and the file begins again.
- **The half file of a failed job stays for "Try again",** until the job is forgotten a day later.
- **A taken name** is replaced, skipped or numbered. With `whenThere: ask` the job has the state `asks` and says what is on both sides. It then takes no turn, does not keep the computer awake, and waits for `POST /explorer/jobs/{jobId}/answers`, for one or for all. A copy beside its source always gets a number, and so does a file that would replace one that the same job brought, such as `a.txt` out of two folders. An answer counts for the file that was shown. When that is another one by then, the job asks again.
- **Two folders of the same name are joined.** Replacing counts for each file in them, never for the folder. A file does not replace a folder, nor a folder a file.
- **On the same disk a move is only a new name,** also for a large folder. When something closed is below, or on another disk, each file goes alone. There its source goes only after the copy and its name are written through to the disk, and only when the name still leads to the file that was read. A folder that is mounted below stays.
- **Bringing back** takes away what was made and is still as it was. What somebody changed since stays and is among the problems. A job that replaced something, or that moved to another disk, cannot be undone (`canUndo`).
- **A copy keeps** the time, the permissions and a link as a link, not the owner. On Linux and on a Mac it keeps the extended attributes and the access rules, too, and on a Mac so the tags, the comments, the resource fork and whether something is hidden, but not a lock. Rules that a file only has from its folder come from the new folder. On Windows only the content arrives, and what belongs to a link itself stays behind everywhere.
- **On one disk a Mac clones a file,** so a large one is there at once and takes no more room.
- **What a disk cannot keep is said,** as a problem of that file, although it arrived. A stick with exFAT or FAT keeps the tags and the resource fork, in a file `._name` that macOS makes beside it, but no access rules. The answer of macOS is not enough: on a full disk it says that half a resource fork is whole, so the node compares what arrived.
- **A resource fork is content.** When it cannot arrive, a move leaves the file where it is.
- **`._name` beside `name` is not a file of its own** on a disk that keeps attributes that way. It is not counted, and it goes where its file goes.

### Copying to another computer

`POST /explorer/jobs` on one computer, with a folder of another one in `to.deviceId`. It is a job of the computer that has the files, with everything above: progress, a stop, the question about a taken name, and what is closed. The app shows it in both folders, because the job names the other computer in `toDeviceId`.

- **The other computer agrees first.** The hub asks it for a permit for this folder and this sender (`explorer.admit`), and then gives the job to the sender (`explorer.send`). The permit has the same number as the job, so the half file is `.tsynapse-<job>.part` there, too.
- **The sender asks, the other one does.** It can look at a name, make a folder, write a piece of a file and give a whole file its name, each only below the folder of the permit. The other computer checks every path itself.
- **Straight when they reach each other, otherwise through the hub.** The hub introduces them (`explorer.meet`). The other computer then opens a port on its Tailscale address, and closes it 2 minutes after the last request. When that fails, each piece goes through the hub with a ticket, and the hub stores nothing. After 30 seconds, and then at most every 10 minutes, the sender tries the straight way again.
- **A file travels in pieces** of at most 8 MB, each with its SHA-256. A piece that breaks off is sent again, and smaller, down to 256 KB. So a slow line gets through, too. The next piece is on its way while the disk still writes the last one.
- **A small file is one question.** One that fits into a piece brings its name along, so the other computer writes it and gives it the name in one visit. In a folder that the job has just made, the sender knows which names are taken and does not ask. Everywhere else it looks first. A move writes the file and gives it the name in two visits, because the source goes away afterwards. An older computer does not see the name and answers with nothing, so the sender then gives the name in a second visit and looks at the result.
- **The newest question counts.** When a connection dies, the sender asks again on another one. The other computer then ends the older visit at once, and a visit that arrives late, after a newer one, is refused. So it can never touch the file that is in work by then.
- **A computer that is away** ends nothing at once, see [above](#work-that-takes-longer).
- **After a restart of either one** the job goes on. The file that was in work begins again, because its last piece may not have reached the disk. The ones before it stay.
- **No half file stays.** The sender takes it away at a stop or an error. When it cannot, the other computer does, after 10 minutes without a word. A permit ends with its job, or when the explorer is turned off there. After a failure it stays for "Try again", until the job is forgotten or 3 days pass without a word.
- **A move takes a source away** only after its copy is on the disk of the other computer and was compared.
- **What arrives:** the content, the time and the permissions. A link stays where it is, because it leads nowhere on another computer. It is named among the problems, and so is what else a disk keeps beside a file, such as tags and access rules.
- **Only a folder on a disk** of the other computer takes files. A server has its place on the computer that connects to it, so its files go there first. The files themselves can come from a server.
- **It cannot be undone** (`canUndo`), because the other computer may have changed them since.

### Packing into a zip

- **The computer writes the zip** into a folder on one of its disks, also when the files are on a server. A folder on a server takes no zip, so `can` has no `zip` there.
- **What is closed stays out,** also far below, and is named among the problems. When nothing is left to pack, there is no zip.
- **The zip gets its name when it is whole,** and a taken name gets a number. A stop, an error or a full disk takes the half one away, and after a restart it begins again.
- **A file that cannot be opened** is left out and named. When reading breaks off inside a file, the whole job ends, because a zip cannot take back what it has begun.
- **What goes in:** the content, the time, the permissions and links as links. A name that is not UTF-8 stays as it is on the disk. Pictures, videos and archives are not compressed again.

### Unpacking an archive

- **Each archive gets a new folder** with its name, or with a number when that is taken. So nothing that is there is changed, and one with a thousand files at its top makes one folder.
- **A name that leads out of that folder is left out,** and so are links, because one can lead anywhere, and the names that tsynapse needs for itself. All are named among the problems, and the rest comes out.
- **It does not begin when there is too little room** for what the archive says it holds. A file that turns out longer than it said ends there and is not kept.
- **After a restart it goes on** with the next file. A damaged file is not kept.
- **It can be undone,** which takes away what came out and is still as it was.
- **It is the same as copying out of it,** so it takes the same kinds, also from a server and to one. One with a password is not unpacked. (`TestALockedZipSaysSo`)

### Files that are sent into a folder

`POST /explorer/expected-files` tells a computer the keys of the next uploads of the caller, and a folder. The uploads then go the usual way, straight or through the hub, and need nothing new: they can break off, go on and wait for the computer.

- **The computer looks at the folder first,** so a closed one, one that can only be read and one that is gone are refused before the first byte. It must also receive files.
- **A file arrives in the folder for received files,** and a job `move` brings it on under its own name. Files that arrive together share a job. A taken name gets a number. The folder can also be on a server.
- **A group goes on as one folder** when all its files are there.
- **When it cannot go on,** the file stays in the folder for received files. If no job could begin, for example because the explorer was turned off, the computer tells it like any other file. Otherwise the job says why.
- **The computer keeps this for 40 days,** also over a restart, and only for the device that asked.

A folder is opened from the one above it, and its number on the disk is compared before and after, so one that is swapped for a link meanwhile is not entered. Deleting stops where another disk begins. A folder of the same disk that is mounted a second time (`mount --bind`, as for a `chroot`) has the same number of its disk, so Linux is asked for that, too.

## Servers

A server is a place of the **computer** that connects to it (`node/servers`). So the app needs no way to it, only the computer does. The kinds are SFTP, SMB 2 and 3, WebDAV and FTP.

- **Adding connects first.** `POST /explorer/server-checks` tries it and stores nothing. `POST /explorer/servers` stores only what worked, and the same server twice is one.
- **SFTP: the key comes before the password.** When `known_hosts` of the account has the key, nobody is asked. Otherwise the check answers `unknown_key` with the fingerprint, the owner compares it, and it comes back as `trustFingerprint`. From then on only that key is taken, and another one is `changed_key`. (`TestNoPasswordGoesToAServerThatNobodyTrusts`)
- **SFTP without a password:** the SSH keys of the account, those of its agent and `id_ed25519`, `id_ecdsa` and `id_rsa` without a passphrase.
- **SMB:** the first part of a path is the share, and a place without a folder shows the shares that the server names. Without a login it is a guest. With a password every message is signed, and a server that answers with a guest instead is refused. (`TestAGuestBehindAPasswordIsNoLogin`)
- **WebDAV** goes through HTTPS unless `isEncrypted` is off. A certificate that the computer trusts needs no question. Any other one, such as that of a disk station at home, is compared by its SHA-256 like the key of SFTP. A server that sends one on to another address is refused. The folders above the one where the place begins need no WebDAV.
- **FTP** is encrypted (`AUTH TLS`, or from the start on port 990) unless `isEncrypted` is off, with the certificate as for WebDAV. It can do one thing at a time, so one connection answers all questions and each download has another one. The list of a folder is kept for 3 seconds, because a server tells the details of a file only in it. Its times can be a few hours off, and have only the day when a file is older than half a year. When the server finds no way for a list or a file (425, 426), that counts as no answer, so a job waits and tries again.
- **One session for each server** serves everything, and ends after 2 minutes without a question. When the server does not answer for 15 seconds it is cut, also when nobody waits for the answer any more, and the next question makes a new one. A question that is given up, or refused because too many wait, leaves the connection alone, because a file may come over it. A server that was changed gets a new one.
- **The list of places connects to nothing.** The state of a server is that of its last question. `address` has what was typed for it, so that a form can change it, and never the password. (`TestAPasswordOfAServerGoesOnlyToItsComputer`)
- **A new folder and a new name** work there, too, and never replace anything. Only WebDAV and OpenSSH look for a taken name themselves. With SMB and FTP the computer looks just before, so a file that somebody makes in that moment under the same name would be replaced.
- **Deleting and measuring** are jobs, as on a computer. A folder is emptied file by file and then removed itself, because WebDAV would take a whole folder at once, with a closed one inside. When the job ends because the server stays away, "Try again" deletes the rest. A server has no trash, so nothing comes back.
- **A server that goes away in the middle ends no job at once,** see [above](#work-that-takes-longer).
- **Copying and moving** go through the computer, also from one server to another. A move within one server is only a new name there. A file gets its name when it is whole and its size was compared, as on a disk. A large file goes on after a cut from every kind of server, and to SFTP and SMB. To WebDAV and FTP it begins again, because they have no safe way to write on in a file. A stop takes the half file away. A server that does not answer any more keeps it, under its name `.tsynapse-<job>.part`. A full server ends the job, as a full disk does. FTP servers seldom say that they are full, so there each file fails alone.
- **Replacing** is one step with SMB, WebDAV and OpenSSH. Where a server refuses that, the old file is `.tsynapse-<job>.old` for a moment, and it comes back when the new one cannot take its place, also after a cut and after a restart.
- **What arrives:** the content, and the time of a file where the server lets a program set it. WebDAV has no way for that, so a file has the time of its upload there. Permissions arrive over SFTP only, and nobody else may write there. A link stays where it is, because it leads nowhere on another computer. What else a disk keeps beside a file, such as tags and access rules, is lost and named among the problems.
- **Only a copy from a server to the computer can be undone.** For all others `canUndo` is false, because the server may have changed since and nobody would notice.
- **A link that the server does not show as one** is emptied like a folder. A Samba server does that with its links, for every program that connects to it: deleting a folder with such a link deletes the files where it leads. SFTP and FTP show links, and there only the link goes.
- **Links are resolved one by one,** from the root on, because not every server resolves a path itself.
- **There are no small pictures,** because the whole picture would have to come over the network first.

## A disk that hangs

A network drive whose server is gone blocks every program that touches it. So a question touches only the place that it names, ends after 15 seconds, and at most 8 wait for the same place and the same folder directly in it (`node/slowdisk`). The next one is refused immediately. Two kinds of questions wait for longer on something else than the disk, so they have places of their own and take none away. The files that another computer brings wait for the network, and each of its jobs has its own place. Small pictures wait for each other. So a folder with many photos that somebody just opened does not turn a copy away.

**Small pictures stand in line** (`slowdisk.AskInTurn`). Four of a folder are in work, and the others wait for up to 2 minutes instead of being refused. Who no longer wants a picture leaves the line at once: the app in a browser asks only for pictures near the screen and gives up what is scrolled away, and the hub passes that on. When all four take longer than 15 seconds, the disk hangs. Then the line ends, and the next one is refused immediately.

A folder can hold a drive or a link to one. Each folder and each link in a list has 1 second of its own. Then the folder is shown without its time, and the link without saying where it leads. After 2 slow links to the same disk, the others are not asked. The free space of a disk has 2 seconds, then it is left out.

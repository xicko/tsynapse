# Synced folders

The owner chooses a few small folders and the computers that hold them. A change on one is on the others some seconds later, or as soon as they are on again. **It is not a backup:** a deletion travels, too.

[Syncthing](https://github.com/syncthing/syncthing) does the work, directly between the computers. The hub keeps only the wish: folder, computers and paths. It never sees a file or a name of one. `node/folders` checks the place, fetches Syncthing, runs it and sets it up.

## How they agree

- **A computer asks for everything that it shall hold,** when it links, when the hub tells it to look, and once an hour. There is only this one way, so an old message cannot overtake a newer one. Without the hub it goes on with the last answer.
- **Each joining of a computer has a number.** A computer that comes back begins anew, also when it never heard that it was taken out.
- **Files of two computers come together only after a yes.**

## Whether a folder is in sync

The app says "In sync" only with a proof. While the page is open it asks `GET /folder-states` every 5 seconds. The hub then asks each computer (`folders.state`), at most once a second, and decides by itself (`folders/judge.go`). One computer alone can never say it.

- **What a computer tells** for each folder: what its engine does, how much is missing, how many files it could not write, how long its own list is, and for each other computer whether it is linked, when it was last, why not, and **how far it has read the list of the other**. No name of a file is in it.
- **In sync** means: the computers are linked, directly or through a third one. Each of them rests, nothing is missing and nothing failed. And each has read the list of the other up to its newest entry. The last point matters: right after two engines meet, both say "linked" and "nothing is missing", because none has heard of the files of the other yet.
- **An answer that is missing is a doubt.** A computer with an older version, one that does not answer in time, or a hub that cannot be reached: the app then says "Turned on" in grey. It also forgets an answer that is older than 25 seconds, for example when the phone lost its connection.
- **Not reached** means that the other computer is on, and no way leads to it. The reason comes from the last call of the engine: nothing answers (mostly a firewall), it answers and Syncthing does not listen, no network leads there, none of the two can be called, or the call breaks off. A computer that is off is no problem and is shown as off.
- **A limit:** Syncthing notices a change on the disk after a moment. The node sets this to 1 second instead of the usual 10, so together with the 5 seconds between two questions the page can be wrong about a file that was saved in the last few seconds. When Syncthing cannot watch a folder at all, for example because Linux allows no more watches, it looks once a day, and the page says so instead.
- **A cut that nobody hears of,** such as a firewall that begins to drop packets, ends a link only after several minutes. A file that changes in that time shows as not done.
- **While nobody looks,** the hub asks every 30 minutes. When a computer has not reached the others for a day, although all of them are on, the owner hears it once ([problems](operation.md)). Syncthing remembers when it was, so a restart of the hub changes nothing. The message names the computers and not the folder.

| State | When |
| --- | --- |
| `in_sync` | proven for this computer and all in `others` |
| `ahead` | everything is here, another computer is not done |
| `behind` | files are missing here, with their number and size |
| `working` | it compares or changes files, or has not read the whole list of another one |
| `stuck` | files could not be written, or Syncthing stopped the folder |
| `unwatched` | Syncthing cannot watch the folder and looks once a day |
| `apart` | a computer that is on is not reached, with the reason and since when |
| `alone`, `paused`, `untold` | no other one is on, the folder rests, nobody knows |

A test runs two real engines with a gate between them that opens and closes (`node/folders/live_test.go`). Whenever the numbers prove "in sync", it compares the files. It runs when `TSYN_LIVE_SYNCTHING` names the program.

## What keeps files safe

- **A folder that is gone is never taken for an empty one.** The node leaves a mark (`.stfolder`) in it, once. Without the mark the folder rests there. Otherwise an empty new folder would delete the files everywhere.
- **A computer that was taken out** gets the files of the others when it comes back, and deletes none.
- **What another computer deleted or replaced** lies in `.stversions` in the folder for 30 days. A file that was changed on two computers stays in both forms, one with `.sync-conflict-` in its name.
- **Taking a computer out, or removing the folder, changes no file.**
- `.DS_Store`, `Thumbs.db`, `desktop.ini` and `.git` stay on their own computer.

## The engine

- **It is fetched from GitHub when the first folder needs it.** Version and SHA-256 are fixed in our code, and it is checked again at each start. It never updates itself: a new version comes with a release of tsynapse. macOS 12 gets the last version that was built for it.
- **It does not touch a Syncthing that the owner installed.** It has its own home in the settings folder of the node, and ends with the node.
- **It looks for nobody.** Discovery, relays and reports are off before its first start. It connects only to the addresses that the node gives it.

To turn it on, a computer has to offer `folders`, and the owner has to allow it from another device, as for a shell. What it promises is in [security.md](../security.md#synced-folders).

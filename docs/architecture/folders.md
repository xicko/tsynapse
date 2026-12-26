# Synced folders

The owner chooses a few small folders and the computers that hold them. A change on one is on the others some seconds later, or as soon as they are on again. What was deleted or replaced can be taken back for 30 days.

[Syncthing](https://github.com/syncthing/syncthing) does the work. The hub knows which folder belongs on which computer and never sees a file or a name of one.

| Part | What it does |
| --- | --- |
| `folders` in the hub | Keeps the wish: folder, computers, paths. Passes on the public id, the port and the Tailscale address of each engine |
| `node/folders` | Checks the path, gets Syncthing, runs it, and sets it up |
| Syncthing, called the engine | Syncs the folders, directly between the computers |

## How a folder begins

1. The app asks `POST /folder-checks` what would happen. Each computer looks at the place and says how many files are there, or why it refuses.
2. `POST /folders` asks the computers again and stores the wish. If more than one of them already has files there, it needs `join`, because the files of both come together.
3. Each time a computer joins a folder, that joining gets a number of its own. A computer that comes back therefore begins anew, also when it never heard that it was taken out.
4. The hub tells each computer to look (`folders.look`), and the computer asks for everything that it shall hold (`folders.wanted`). There is only this one way, so an old message can never overtake a newer one.
5. The node starts its engine and reports the id and the port (`folders.report`). The hub tells the other computers of the folder to look again, and the engines find each other.

A computer that is away can be chosen, too. It checks the place when it is back. When there are files that nobody knew of, it waits until somebody says yes to them.

A computer asks for its folders when it links, when it is told to look, and once an hour. It keeps the last answer in `folders/state.json` in its settings folder, so the folders stay in sync also without the hub. After a start it first waits for a new answer, for at most a minute, before the engine begins. So a computer that was taken out of a folder while it was off sends nothing any more, unless the hub is away, too.

## The engine

- **It is fetched when the first folder needs it,** from GitHub, once. The SHA-256 of the archive and of the program are fixed in our code. The program is checked again at each start.
- **Two versions are in use.** macOS 12 gets 2.1.3, the last one that was built with Go 1.26. Everything else gets 2.2.0. Both work together.
- **The node sets it up over its local REST interface.** A `PUT` of the list of folders or computers there only adds and replaces, so the node removes with `DELETE` what is no longer wanted.
- **It never updates itself.** A new version comes with a release of tsynapse.
- **It has its own home** in the settings folder of the node, and does not touch a Syncthing that the owner installed.
- **It looks for nobody.** Discovery, relays, NAT, usage reports and crash reports are off before it starts for the first time. It connects only to the addresses that the node gives it, and only inside of the tailnet.
- **It listens on the Tailscale address of its computer,** on port 22000 or, when that is taken, on another one that it keeps. One open side is enough for two computers. The older version on macOS 12 opens no port and only connects to others, because it gets no more fixes.
- **Its page** is on loopback, on a new port and with a new key at each start, and with a random password that nobody knows. Without a password that page would give its settings to every program on the computer.
- It ends with the node. One that was left by a killed node is ended by the next, also when folders are off by then or none is left to keep. When it does not end, no second one starts, and the node tries again. `tsyn uninstall` ends it too, and takes the marks of the engine out of each folder.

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

- **A folder that is gone is never taken for an empty one.** The node leaves a mark (`.stfolder`) in a folder when it takes it, once. Without the mark the folder rests on that computer, and the app says that it is gone. Otherwise an empty new folder would delete the files everywhere.
- **A computer that was taken out knows nothing of the folder any more.** When it comes back, even with an empty folder, it gets the files of the others and deletes none.
- **"Add again" on the page** does both in one request (`again` for that computer). When the computer refuses the place, nothing changes. An older node takes the folder for another one that is in the way. It does not name the folder in its answer, so the page says that it is too old.
- **A damaged `folders/state.json`,** for example after a power cut, does not turn folders off. The node asks its engine which folders it held, lets go of each of them, and begins anew with those that the hub names. Where files lie, it waits for the yes that they come together, unless that yes was already given.
- What another computer deleted or replaced goes into `.stversions` in the folder for 30 days.
- A file that was changed on two computers stays in both forms, one of them with `.sync-conflict-` in its name.
- `.DS_Store`, `Thumbs.db`, `desktop.ini` and `.git` stay on their own computer.
- Taking a computer out of a folder, or removing the folder, changes no file.

**It is not a backup.** A deletion travels, too.

## In the app

The page is under Files. Its first words are that this is not a backup and that a deletion travels.

- **Turn it on:** the switch "Sync folders" in the settings of the desktop app, or `folders` in the capabilities of the install command. Then allow the computer from another device, on the page itself or under Computers.
- **A new folder** is called "Personal" and lies on every computer that may hold one, until the owner changes that. The app asks each computer about its place while the owner chooses, and warns above 1 GB or 10,000 files.
- **The yes to bring files together** counts for the computers and places that were shown. When another one with files is chosen, the app asks again.

## Trust

`folders` needs trust from both sides, like a shell. The computer has to offer it, and the owner has to allow it from another device. A computer that loses the trust stops its engine, and the others stop talking to it at once. See [security.md](../security.md#synced-folders).

# Synced folders

The owner chooses a few small folders and the computers that hold them. A change on one is on the others some seconds later, or as soon as they are on again. **It is not a backup:** a deletion travels, too.

[Syncthing](https://github.com/syncthing/syncthing) does the work, directly between the computers. The hub keeps only the wish: folder, computers and paths. It never sees a file or a name of one. `node/folders` checks the place, fetches Syncthing, runs it and sets it up.

## How they agree

- **A computer asks for everything that it shall hold,** when it links, when the hub tells it to look, and once an hour. There is only this one way, so an old message cannot overtake a newer one. Without the hub it goes on with the last answer.
- **Each joining of a computer has a number.** A computer that comes back begins anew, also when it never heard that it was taken out.
- **Files of two computers come together only after a yes.**

## Whether a folder is in sync

**The app says "In sync" only with a proof.** The hub asks every computer and decides by itself, because one alone cannot know it: right after two engines meet, both say "linked" and "nothing is missing", since none has heard of the files of the other yet. The proof is that each has read the list of the other up to its newest entry.

- **An answer that is missing is a doubt.** With an older version, a computer that does not answer, or an answer older than 25 seconds the app claims nothing.
- **Not reached** means that the other computer is on and no way leads to it, mostly because of a firewall. One that is off is no problem. After a day the owner hears it once.
- **What it can miss:** a file that was saved in the last few seconds, and for some minutes a link that a firewall cut without a word.
- **Where Syncthing cannot watch a folder,** for example because Linux allows no more watches, it looks once a day, and the page says so.

`node/folders/live_test.go` runs two real engines with a gate between them and compares the files whenever the numbers prove "in sync". It runs when `TSYN_LIVE_SYNCTHING` names the program.

## What keeps files safe

- **A folder that is gone is never taken for an empty one.** The node leaves a mark (`.stfolder`) in it, once. Without the mark the folder rests there. Otherwise an empty new folder would delete the files everywhere.
- **A computer that was taken out** gets the files of the others when it comes back, and deletes none.
- **What another computer deleted or replaced** lies in `.stversions` in the folder for 30 days. A file that was changed on two computers stays in both forms, one with `.sync-conflict-` in its name.
- **Taking a computer out, or removing the folder, changes no file.**
- **Some files stay on their own computer:** `.git`, `.DS_Store` and the like, folders such as `.ssh` and `.config`, known files of browsers, and at the top of the folder `bin` and the PowerShell folders. The list is in `stays_out.go`. The node keeps it at the top of `.stignore`, because the first line that fits decides, and leaves the lines of the owner below it alone.
- **A folder that was deleted elsewhere stays where it still holds such files,** because they may be keys. The page says how many there are, and not their names, since the hub never learns one.

## The engine

- **It is fetched from GitHub when the first folder needs it.** Version and SHA-256 are fixed in our code, and it is checked again at each start. It never updates itself: a new version comes with a release of tsynapse. macOS 12 gets the last version that was built for it.
- **It does not touch a Syncthing that the owner installed.** It has its own home in the settings folder of the node, and ends with the node.
- **It looks for nobody.** Discovery, relays and reports are off before its first start. It connects only to the addresses that the node gives it.

To turn it on, a computer has to offer `folders`, and the owner has to allow it from another device, as for a shell. What it promises is in [security.md](../security.md#synced-folders).

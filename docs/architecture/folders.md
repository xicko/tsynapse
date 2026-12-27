# Synced folders

The owner chooses a few small folders and the computers that share them. A change on one computer appears on the others within seconds, or as soon as they are online again. **This is not a backup:** deletions are synced, too.

[Syncthing](https://github.com/syncthing/syncthing) syncs the files directly between the computers. The hub only stores the configuration: folder, computers and paths. It never sees a file or a file name. `node/folders` checks the path, downloads Syncthing, runs it and configures it.

## Configuration

- **A computer asks for everything that it shall hold,** when it links, when the hub tells it to look, and once an hour. There is only this one way, so an old message cannot overtake a newer one. Without the hub it goes on with the last answer.
- **Each joining of a computer has an id of its own.** A computer that comes back begins anew, also when it never heard that it was taken out.
- **Files of two computers come together only after a yes.**

## Whether a folder is in sync

**The app only shows "In sync" when it is proven.** The hub asks every computer and combines the answers, because one computer alone cannot know it: right after two Syncthing instances connect, both report "connected" and "nothing missing", since neither has received the index of the other. The proof is that each has processed the index of the other up to its latest sequence number.

- **A missing answer means unknown.** The app claims nothing if a computer has an older version, does not answer, or if its answer is older than 25 seconds.
- **Not reached** means that the other computer is online but not reachable, mostly because of a firewall. An offline computer is not a problem. The owner gets one message after a day.
- **Known gaps:** a file that was saved in the last few seconds, and for some minutes a connection that a firewall dropped silently.
- **If Syncthing cannot watch a folder,** for example because the inotify limit on Linux is reached, it scans the folder once a day, and the page says so.

`node/folders/live_test.go` runs two real Syncthing instances with a controllable connection between them, and compares the files whenever the numbers prove "in sync". It runs when `TSYN_LIVE_SYNCTHING` names the binary.

## What keeps files safe

- **A folder that is gone is never taken for an empty one.** The node leaves a mark (`.stfolder`) in it, once. Without the mark the folder rests there. Otherwise an empty new folder would delete the files everywhere.
- **A computer that was taken out** gets the files of the others when it comes back, and deletes none.
- **What another computer deleted or replaced** lies in `.stversions` in the folder for 30 days. A file that was changed on two computers stays in both forms, one with `.sync-conflict-` in its name.
- **Taking a computer out, or removing the folder, changes no file.**
- **Some files stay on their own computer,** such as keys, `.git` and files of browsers (`stays_out.go`). The node keeps the list at the top of `.stignore`, because the first line that fits decides, and leaves the lines of the owner below it alone.
- **A folder that was deleted elsewhere stays where it still holds such files,** because they may be keys. The page says how many there are, and not their names, since the hub never learns one.

## Syncthing

- **It is downloaded from GitHub when the first folder needs it.** Version and SHA-256 are pinned in the code, and the hash is verified at every start. It never updates itself: a new version comes with a release of tsynapse. macOS 12 uses the last version that supports it.
- **It does not affect a Syncthing installation of the owner.** It has its own home directory in the settings folder of the node, and stops with the node.
- **It does not look for other devices.** Discovery, relays and usage reports are disabled before its first start. It only connects to the addresses that the node configures.

To use synced folders, a node has to offer the capability `folders`, and the owner has to approve it from another device, as for a shell. The security guarantees are in [security.md](../security.md#synced-folders).

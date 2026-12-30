# Synced folders

The owner chooses a few small folders and the computers that share them. A change on one computer appears on the others within seconds, or as soon as they are online again. **This is not a backup:** deletions are synced, too. The reasons are in [files.md](../decisions/files.md#synced-folders) of the decisions.

[Syncthing](https://github.com/syncthing/syncthing) syncs the files directly between the computers. The hub only stores the configuration: folder, computers and paths. It never sees a file or a file name. `node/folders` checks the path, downloads Syncthing, runs it and configures it.

## Configuration

- **A node requests its complete configuration** when it connects, when the hub notifies it, and once an hour. This is the only way, so an old message cannot overwrite a newer one. Without the hub it keeps the last configuration.
- **Each time a computer joins a folder it gets a new ID.** A computer that joins again starts from the beginning, even if it was never told that it had been removed.
- **Existing files of two computers are only merged after a confirmation.**

**The menu of a folder in the [explorer](explorer.md) has "Keep in sync…".** It opens the same form with this computer and this folder filled in, or the synced folder that already lies there. Only a folder below the home folder has it, because a synced folder can lie nowhere else.

## Whether a folder is in sync

**The app only shows "In sync" when it is proven.** One computer alone cannot know it: right after two Syncthing instances connect, both report "connected" and "nothing missing", since neither has received the index of the other. So the hub asks every computer. Each must have processed the index of the others up to its latest sequence number.

- **A missing answer means unknown.** The app claims nothing if a computer has an older version, does not answer, or if its answer is older than 25 seconds.
- **"Cannot reach …"** means that the other computer is online but not reachable, mostly because of a firewall. An offline computer is not a problem. The owner gets one message after a day.
- **Known gaps:** a file that was saved in the last few seconds, and for some minutes a connection that a firewall dropped silently.
- **If Syncthing cannot watch a folder,** for example because the inotify limit on Linux is reached, it scans the folder once a day, and the page says so.

`node/folders/live_test.go` runs two real Syncthing instances with a controllable connection between them, and compares the files whenever the numbers prove "in sync". It runs when `TSYN_LIVE_SYNCTHING` names the binary.

## What keeps files safe

- **A missing folder is never treated as an empty one.** The node creates a marker (`.stfolder`) in the folder once. Without the marker, syncing pauses. Otherwise an empty new folder would delete the files everywhere.
- **A computer that was removed and joins again** receives the files of the others and deletes none.
- **Files that another computer deleted or replaced** are kept in `.stversions` in the folder for 30 days. If a file was changed on two computers, both versions stay, one with `.sync-conflict-` in its name.
- **Removing a computer or the folder from tsynapse changes no file.**
- **Some files are never synced,** such as keys, `.git` and files of browsers (`stays_out.go`). The node writes the list to the top of `.stignore`, because the first matching pattern wins, and leaves the owner's own patterns below it unchanged.
- **A folder that was deleted elsewhere stays if it still contains such files,** because they may be keys. The page shows how many there are but not their names, since the hub never learns them.

## Syncthing

- **It is downloaded from GitHub when the first folder needs it.** Version and SHA-256 are pinned in the code, and the hash is verified at every start. It never updates itself: a new version comes with a release of tsynapse. macOS 12 uses the last version that supports it.
- **It does not affect a Syncthing installation of the owner.** It has its own home directory in the settings folder of the node, and stops with the node.
- **It does not look for other devices.** Discovery, relays and usage reports are disabled before its first start. It only connects to the addresses that the node configures.

To use synced folders, a node has to offer the capability `folders`, and the owner has to approve it from another device, as for a shell. The security guarantees are in [security.md](../security.md#synced-folders).

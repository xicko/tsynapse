# Backups

**What you need for a full recovery:**

| What | Who keeps it |
| --- | --- |
| The data of the hub | a backup every night, on the disk of the hub |
| A copy that survives this disk | one of your computers, after you choose it, see [below](#a-copy-on-another-computer) |
| `hub.env` and `credentials/` | you. No backup includes them, because they contain passwords and keys |
| The [signing keys](updates.md#the-keys) in `~/.tsynapse-release` | you, on the computer where you build |

Store the last two in a safe place, such as a password manager. A restore lists the settings that you have to set again.

**A backup is private and not encrypted.** It contains your chat and files, the notifications of your phones, your sessions with coding agents, and the tokens for push messages. The same applies to a copy on another computer: only your user account can read it, and an encrypted disk protects it when the computer is stolen.

## The backups of the hub

**The hub creates a backup every night,** at 04:00 UTC by default. You can change the hour in the app under **Settings > Hub > Backups**. There you also choose how many backups to keep, disable them, or create one now. The app shows the time of the last good backup. After 36 hours without one, you get a message with the reason.

Each backup is verified after it was written, and once a week one is restored into a temporary database as a test. Backups are incremental: each one contains a compressed dump of the database and only the files that are new. They are stored next to the files of the hub. When the disk gets full, the oldest backups are deleted first. The last two good ones are always kept.

```bash
~/tsynapse/hub.sh backups
~/tsynapse/hub.sh restore 2026-12-27T040000Z
```

The first command lists the backups with their names, the second one restores one. It verifies the backup before it changes anything, and saves the current data. If that fails, it stops. `--without-backup` continues without saving the current data. If files in the backup are damaged or missing, for example because a copy of it was cut off, it names them and stops. `--without-missing` restores everything else. If the database in the backup is damaged, nothing can be restored from it, so take another backup. If the backup needs a newer version of the hub, it names the version and stops. Update the hub first, and restore again.

A restore takes about one minute per gigabyte, and longer on a slow disk. If the power fails during a restore, the data from before is still there, but the hub stays stopped. Restore again, or continue with that data: `~/tsynapse/hub.sh start`. If the hub does not start with the restored data, the command prints how to go back. Uploads that were not finished when the backup was created start again from the beginning.

**Check afterwards what is allowed.** The backup also brings back approvals that you had revoked since then. The command and the app list them. A lost phone whose access you took away since then has it again, so take it away once more. Saved commands wait for a new approval, and commands that agents could always run ask again.

### A copy on another computer

**These backups are on the same disk as the hub,** so a disk failure destroys them, too. Let one of your computers keep copies:

1. The app on your phone asks once, under **Settings > Hub**, when a computer with `tsyn` is connected. Later you find the same choice under **Settings > Hub > Backups**.
2. From then on, that computer downloads each new backup automatically, only the parts that it does not have, and keeps the last 14. Interrupted downloads resume.
3. The app shows the time of the last copy. After 7 days without one you get a message.

The computer needs enough disk space for all files of the hub, and it always leaves a part of its disk free. `tsyn copies` lists the copies and their folder. `tsyn uninstall` does not delete them, so delete the folder yourself when you do not need them. To exclude a computer permanently, install its node with `--keep-backups false`.

### One file

To create a full backup in one file, for example for external storage:

```bash
~/tsynapse/hub.sh backup
```

This writes it to `~/tsynapse/backups` while the hub runs, and keeps the last 7. To change the number, run `~/tsynapse/hub.sh keep 30` once. `hub.sh restore <file>` restores it, also on a [new server](#a-new-server).

## A new server

This moves the hub with all its devices, also when the old server is lost. Nothing changes on the old server, so you can return to it at any time.

1. **Create a full backup.** If the old server still works, stop its hub first, so that it receives no new data:

   ```bash
   ~/tsynapse/hub.sh stop
   ~/tsynapse/hub.sh backup
   ```

   The last command prints the name of a file in `~/tsynapse/backups`, such as `tsynapse-2026-12-27T204500Z.tar`. Copy it to your home folder on the new server **and name it `tsynapse.tar` there**, because step 4 uses this name. Copy `~/tsynapse/hub.env` and `~/tsynapse/credentials/`, too. With SSH, on the new server:

   ```bash
   scp me@old-hub:tsynapse/backups/tsynapse-2026-12-27T204500Z.tar ~/tsynapse.tar
   scp me@old-hub:tsynapse/hub.env ~/old-hub.env
   scp -r me@old-hub:tsynapse/credentials ~/old-credentials
   ```

   If the old server is lost, export the last copy from the computer that keeps them. The program is in `~/.local/bin`, on Windows in `%LOCALAPPDATA%\Programs\tsynapse`. With only the desktop app it is inside the app, on macOS as `/Applications/tsynapse.app/Contents/MacOS/tsyn`:

   ```bash
   tsyn copies
   tsyn copies --export newest > tsynapse.tar
   ```

   Copy `tsynapse.tar` to your home folder on the new server.

   In PowerShell, run the second one with `cmd /c`, because the redirection of PowerShell corrupts binary files: `cmd /c "tsyn copies --export newest > tsynapse.tar"`.

2. **Install the hub** as in [step 2 of the setup](setup.md#2-the-hub), with the same version as before or a newer one. The new server still has a different address, so no device sees the empty hub. It needs free disk space of about two and a half times the size of `tsynapse.tar`, because during the restore all files are on the disk twice. Delete `tsynapse.tar` when everything works.

3. **Restore the settings.** Copy the lines that you had added from the old `hub.env` into the new `~/tsynapse/hub.env`, and the keys into `~/tsynapse/credentials/`. Without the old files, set them again as in [step 3](setup.md#3-a-computer) and [step 4](setup.md#4-the-phone) of the setup.

4. **Restore.** This also starts the hub with the settings from before:

   ```bash
   ~/tsynapse/hub.sh restore ~/tsynapse.tar
   ```

5. **Give the new server the address of the old one.** In the admin console of Tailscale, remove the old server, or give it another IPv4 address if you still need it. Then give its IPv4 address and its name to the new server. The hub there detects it within a minute and restarts. Every phone, browser and computer then finds the hub where it was. If you skip this step, enter the new address on every device, and confirm when it asks whether this is your hub.

6. **Wait a minute.** Phones, browsers and nodes reconnect automatically. Your computers stay approved. The app lists what is approved, and saved commands wait for a new approval. A node verifies that the new server has the key of your hub, which is in the backup, and logs `the hub moved to another computer`. A computer that is off now does this later. The computer that keeps copies continues in the same folder and only downloads new data.

If a node logs `another computer answers at the address of the hub` instead, it never received the key, because the backup or its `tsyn` is from an older version. Run the command from [step 3](setup.md#3-a-computer) of the setup there again, with the same `--capabilities` and folders. In the desktop app, disable the capabilities and enable them again.

**A macOS app that was added later** is not in a backup. Copy the folder `~/tsynapse/macos` as well, or add the app once more from a Mac.

**Check it** in the app: the page of each computer under **Devices** says that it is connected, and **Settings > Hub > Backups** shows a new backup after some minutes and a new copy after that.

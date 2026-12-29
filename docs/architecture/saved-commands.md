# Saved commands

A saved command is a job of the kind `command`: a shell command or a short script for one computer. The code is in `server/internal/jobs` (`command*.go`), the reasons are in [schedules.md](../decisions/schedules.md) of the decisions, and the permissions are described in [security.md](../security.md#saved-commands).

## When its computer is offline

1. **The hub wakes the computer first,** if this is enabled and possible (`command_wake.go`).
2. **Otherwise the run waits,** if the command allows it (`waitHours`). Without it the run fails immediately. "Run when it is back" on that run lets the command wait once, for 24 hours.
3. **When the node connects again, the run starts** with the same ID. Its result is reported as usual.

How it waits (`command_waits.go`):

- **The run stays open** with `wait_until` in `job_runs`, so it survives a restart of the hub. The app shows until when it waits, and "Remove" cancels it.
- **Each command has at most one waiting run.** Another press retries it immediately. The next scheduled run replaces it, or is skipped if only this one run waits, so a computer that was offline for a week does not run seven backups.
- **It never runs twice.** One SQL statement ends the waiting before the command is sent. If the hub or the link fails after that, the run fails and is not repeated.
- **A command that needs a confirmation asks again.** When the computer is back, a message asks, and the run keeps waiting for the confirmation until its time is over.
- **What ends the waiting:** the timeout, "Remove", a change of the command, deleting it, or pausing its schedule if that started the run. A changed name or time does not. The history shows the reason.
- **Restoring a backup starts nothing.** The run stores the database in which it waits, and a run from another database is marked as failed.
- **Waiting costs nothing.** The hub checks when a node connects, and once a minute while something waits.

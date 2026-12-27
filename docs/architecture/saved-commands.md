# Saved commands

A saved command is a job of the kind `command`: a text for the shell of one computer. The code is in `server/internal/jobs` (`command*.go`), and who may do what is in [security.md](../security.md#saved-commands).

## When its computer is offline

1. **It wakes the computer first,** when that was chosen and works (`command_wake.go`).
2. **Else it waits,** when the command says for how long. Without that the run fails at once, and "Run when it is back" on that run lets the command wait one time, for a day.
3. **The computer links again, and the run starts,** with the same id. The end of it is told as after any press.

How it waits (`command_waits.go`):

- **The run stays open** with `wait_until` in `job_runs`, so it is still there after a restart of the hub. The app shows until when, and "Take off" ends it.
- **There is one waiting run for each command.** Another press tries it again now. The next time of a schedule replaces it, or is left out when only this one run waits, so a computer that was away for a week does not do seven backups.
- **It never runs twice.** One statement takes the run out of waiting before the command is sent. When the hub or the link breaks off after that, the run fails and is not repeated.
- **A command that asks first asks again.** When the computer is back a message asks, and the run goes on waiting for the yes until its time is over.
- **What ends it:** its time, "Take off", a change of the command, its deletion, or the pause of its schedule when that began the run. A changed name or time does not. The history says which it was.
- **A backup that is restored starts nothing.** The run remembers the database it waits in, and one from another database ends as failed.
- **At rest it costs nothing.** The hub looks when a computer links, and once a minute while something waits.

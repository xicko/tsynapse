# Rules

A rule says: when this happens, do that. The code is in `server/internal/rules`.

| Part | Now |
| --- | --- |
| What happens | a device goes on or off, a phone comes home or leaves |
| What is done | one to three of `core.Actions`: wake a computer, run a job, send a message |

- **A feature tells what happened with `core.TellMoment`** and does not wait for an answer. The rules take one moment after the other, so a slow one holds up nobody.
- **A moment is a change, never a state.** What was already so when the hub started is none, and neither is a phone that is seen at home again after nobody knew where it was. A restart that the hub asked for is not "off".
- **To add a moment,** give it a name in `core/moments.go` and tell it where the feature notices the change. **To add an action,** add it to `server/internal/actions`. NFC tags use the same list, without messages.
- **A run is done, failed or skipped,** with the reason in words. The same reason again only counts up.
- **A trial** checks everything that a run checks, asks each action what it would do, and does nothing.

# Schedules

What would run twice, too late or for nobody when somebody changed it by mistake.

| Decision | Why |
| --- | --- |
| The hub reads cron schedules with its own parser. A job with a fixed hour runs exactly once on a day the clock changes, one with `*` in the hour follows real time | The common Go library skips the times in the missing hour and runs those in the repeated hour twice |
| A health change is pushed first and stored after | In the other order a stop in between loses the message. This way it comes twice |
| A job that is due while the hub is away starts up to 5 minutes late, and a planned prompt waits up to 12 hours for its computer. Later the time is skipped | Each new version restarts the hub, which should not swallow a reminder. A reminder that is hours late misleads |
| Three failures in a row end a planned prompt | It protects the subscription while nobody looks |
| A command that began is never repeated by itself, also when nobody knows how it ended | It may have done half of its work |
| A command waits for its computer only when somebody chose that, and at most one run of it waits | Whoever pressed it may have done the work in another way by then. Several runs would do the same thing one after the other |
| A command from a computer waits until a phone or tablet allows it | An agent reaches the hub as its computer, and nothing tells the two apart. It could save a command for another computer and let a schedule run it |
| A suggested command is left out when its name has more than letters, digits and `_:./+-`, and asks first when the script behind it may delete something | The name would mean something to the shell. `npm run clean` looks harmless, and the `rm` is in the project |
| One time is a separate field beside the cron expression | Cron has no year, so an expression for one night would come back a year later |

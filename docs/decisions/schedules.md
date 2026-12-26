# Schedules and health checks

Jobs, reminders, checks and prompts for later.

| Decision | Why |
| --- | --- |
| The hub reads cron schedules with its own parser. A job with a fixed hour runs exactly once on a day the clock changes; one with `*` in the hour field follows real time | The common Go library skips the times in the missing hour and runs those in the repeated hour twice |
| A health check may reach private and tailnet addresses, but never loopback, link-local or cloud metadata addresses | Services at home are what it is for. The refused ones belong to the hub's own computer or its cloud provider |
| A health change is pushed first and stored after. If the hub and the database stop in between, the message comes twice | The other order could lose the message |
| A scheduled job that is due while the database is away starts when it is back, up to 5 minutes late. After that the time is skipped | A short restart should not swallow a daily reminder, and a reminder that is hours late misleads |
| At most 100 jobs, and 20 health checks at the same time | Even if every check times out, all of them fit into one minute, and the hub stays responsive |
| The app offers common schedules and stores only the cron expression. An expression that no choice can show stays as it was written | The hub knows one format, and a second field for the choice could contradict it |
| A job says in `healthy` what its check found last, and the desktop compares it | The result of a run is also "failed" when the hub stopped or a push could not be sent, so it would have raised false alarms |
| Runs of a schedule that ended the same way become one entry with a count, but only after the newest 50 | A check every minute says the same thing half a million times a year. The newest runs answer "what happened just now", and a failure never joins a success |
| A prompt for later is a new kind of job, not a second scheduler | Cron expressions, time zones, the clock change, the history of runs and the page for it exist already. What an agent needs is a small interface in `core`, so neither feature knows the other |
| One time is a field of its own beside the cron expression | Cron has no year. An expression for one night would come back a year later, or need a rule that deletes it |
| A planned prompt that is late waits up to 12 hours for its computer, and a reminder still only 5 minutes | A laptop that is opened again some hours later should still do the work, and a prompt does not mislead when it is late. The owner can choose 1 to 48 hours, or to skip it |
| The id of a run is the key of the session and the id of the message | One id for all steps makes each of them repeatable. With a second one the hub would have to remember which belongs to which, and could forget it in a crash |
| Three failures in a row end a plan, and this number is not a setting | It protects the subscription while nobody looks. A higher number has no use that anybody named, and the owner can turn the plan on again with one press |
| The message of the morning is worked out from what the sessions already have. Only the day that was told last is stored | A list of the night would be a second copy that can disagree with the sessions. The page reads the same rows a moment later |
| The time zone of the owner is a setting that the phone keeps right by itself | The hub may run in a data center in another zone, and nobody should have to enter a zone. A computer does not change it, because it often stays at home while the owner travels with the phone |
| A planned prompt wakes its computer once for each run, and this is on for new plans | Somebody who plans a prompt for a computer wants it to run there, and a computer that sleeps would let it wait for hours. The packets are repeated for a minute already, so a second try would only wake a computer that somebody just turned off |
| A plan that existed before does not wake anything | Nobody agreed to that when it was made, and a computer that starts at night surprises |
| A run keeps the state of its message for each device in one column, not in a table of deliveries | There are a few devices for each run, they are read and deleted only with it, and one statement changes one of them. A run stays "succeeded" when a phone is off, because the reminder was made and still waits for it |

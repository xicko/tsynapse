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
| A command that somebody saves is a kind of job, with a schedule or without one | A schedule is the same thing with a time. The form, the runs, their history and the message exist, and two lists of things that run would have to be searched both |
| A saved command is one line for `sh`, or for PowerShell on Windows, and not a list of arguments | A person writes what they would type, with pipes and variables. The list of arguments is for what an agent asks for, where the owner has to see each one |
| A command from a computer waits until a phone or tablet allows it, with the rule for trust in a computer | An agent reaches the hub as its computer, and nothing else tells the two apart. Without the wait it could save a command for another computer and let a schedule run it |
| A press always gets a message at the end, a schedule and a rule only when it failed | Whoever pressed waits for the answer, also at a tag. A message each night that all is well is soon not read any more |
| What a command printed is kept for the last 10 runs, in a table of its own | It is read when something went wrong, and that is seen soon. The lists of runs are read often and would carry it each time |
| The form finds the icon of a command, and whether it asks first, from its words, such as `restart` or `rm`. A choice by hand wins | Both are easy to forget, and a command that deletes something without a question is the one mistake that hurts |
| A command has a button to run it in every list, also when it has a schedule. Its pause is in the menu | One presses a command, and a switch beside it looks like the button |
| A running command sends what it prints once a second over the call that started it, and an older node only sends the end | No new method and no second connection is needed, and both sides understand an older one. The app reads it over REST while its page is open, because a socket for a few lines would be one more thing to keep alive |
| A saved command may take 6 hours, and one of an agent 10 minutes as before | A backup takes longer than 10 minutes. A person sees it run and can stop it, while an agent waits for the answer and nobody looks |
| A new command wakes its computer first, and the form has a switch for it. One that existed before does not | Whoever presses a command wants it to run, and a press that only says "not connected" sends them to another page to wake the computer and back. Nobody agreed to it for an older one |
| A computer that is on but has no `tsyn` yet gets 30 seconds, and no wake packet | It may have been woken a moment ago, and its node links some seconds after Tailscale does |

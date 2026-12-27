# Rules

A rule says: when this happens, do that. The code is in `server/internal/rules`.

| Part | Now |
| --- | --- |
| What happens | a device goes on or off, a phone comes home or leaves, an app sends a message, the hub finds a problem, a job is done or fails, an agent is done, an NFC tag is tapped |
| What is done | one to three of `core.Actions`: wake a computer, run a job, send a message, ring a phone, send a page to a computer, start an agent, pause all agents or let them go on |

- **A feature tells what happened with `core.TellMoment`** and does not wait for an answer. The rules take one moment after the other, so a slow one holds up nobody.
- **A moment is a change, never a state.** What was already so when the hub started is none, and neither is a phone that is seen at home again after nobody knew where it was. A restart that the hub asked for is not "off".
- **To add a moment,** give it a name in `core/moments.go` and tell it where the feature notices the change. **To add an action,** add it to `server/internal/actions` and name there what it causes (`effects.go`), or a circle through it ends only at the limit for an hour. NFC tags use the same list, but only wake computers, run jobs and start rules.
- **A message counts once,** on the first device that shows it, also when it came without a sound. One that was removed already, that only changed its text or that is older than 10 minutes starts nothing. Its words are compared in memory from the start of a word, without case, accents and punctuation.
- **A rule can begin with something that happened.** Holding a notification offers "Make a rule", and so does its page. The form that is there opens with the app and up to four words of the title. It takes only plain words, up to the first number, address or link, and never the text below, because these words stand in the name of the rule. The device is left out: the same message often comes to several, counts once, and a rule for one device would sometimes miss it. The hub and the app read the same examples, `words-of-titles.json`, so a rule finds the message again that it was made from.
- **A problem counts when it is new,** not as long as it lasts. One that comes back within a day counts only when it is urgent, as with its message. A problem that the owner muted still starts its rules.
- **A job counts when a run ends,** a health check only when its result changes. A run that somebody stopped counts as neither.
- **An agent counts when its turn ended** and nothing waits for it, as with the message "Finished". One whose task came from a job counts through that job, also after a restart, a limit or a hand-over, so a rule cannot start itself through an agent.
- **A tag starts its rules besides what it does itself,** or only them. While the app lock is closed, a rule that starts an agent is skipped, one of which the hub cannot tell fails and starts nothing, and a tag that only starts rules asks for the lock.
- **Rules start one another, but never in a circle** (`chains.go`). Each action names the moments that it causes and how long they can take: a computer that is woken comes on within 4 minutes, a job ends within a day, and its computer goes on and off as long as the job runs and 4 minutes longer. A moment that was named belongs to the rule that caused it, and what starts then goes on in the same chain. A rule runs once in a chain, and a chain has at most 5 rules.
- **A chain that is stopped names its rules,** in the history of the rule that did not run and in a message to the owner, once a day for each rule. The next moment that no rule caused starts that rule again, so nobody has to open anything. A rule of somebody else is "a rule of somebody else".
- **A chain keeps the app lock it began with.** What a tag started while the lock was closed starts no agent through another rule either.
- **What a rule sent is no message.** The hub remembers it for 12 hours, because a computer can show what a phone got.
- **A message of a rule opens the rule,** and shares its kind of notification with reminders.
- **An agent that a rule starts** is a question without a folder. It begins on the computer that the rule names, else where it happened, else where there is room, and never with more than the policy `ask`. It hears what happened in the words of the hub and on which device, but not the text of a message, because a stranger may have written it. A rule starts one agent at most, and the end of that agent starts no rule. When its computer goes away during the start, the history says so, and the agent starts when the computer is back.
- **An agent can suggest a rule** with the tool `propose_rule`. It gives names, and the hub looks up the ids and says what there is when a name does not fit. The question to the owner has the sentence that the hub makes from the rule (`rules/words.go`, the same words as in `rule-words.ts` of the app), never a sentence of the agent. The yes makes the rule and turns it on, for the person who asked the agent last. The answer to the agent has what a trial finds in the way. It cannot suggest one that sends a page, because an address can lead anywhere.
- **A run is done, failed or skipped,** with the reason in words. The same reason again only counts up.
- **A trial** checks everything that a run checks, asks each action what it would do, and does nothing.

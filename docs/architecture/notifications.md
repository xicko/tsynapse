# Notifications

How notifications of phones and computers reach the hub, and which of them ring elsewhere. What the hub sends is in [push.md](push.md), the reasons in [notifications.md](../decisions/notifications.md) of the decisions.

## From a device to the hub

A device keeps its notifications in a queue and hands them over in batches, a phone over REST and a computer over its link.

- **None is lost while the hub is away, and none is stored twice.** They wait for up to 14 days. Each queue has an id and numbers its entries, so a lost answer does no harm. When the room is full, the app that takes the most loses its oldest.
- **One bad notification does not hold up the others.**
- **The queue belongs to a hub, not to an address.** When the new address turns out to be another hub, it is deleted. Answers that are not sent yet, transfers and what the owner turned on for this hub go along when the hub named the new address or the owner says that it is the same hub. That is the tiles, the apps that may copy, screenshots, answers from other devices and telling whether the phone is in use. Otherwise all of it is off, the answers are deleted, and the transfers stay with the old address.
- **The list is in the order in which notifications were shown,** also when they come late or from a device with a wrong clock.
- **Never sent:** those of tsynapse itself and of ntfy, progress bars, and what a program calls transient. The hub also recognises its own pushes when they come back.

| System | How they are read |
| --- | --- |
| Android | A listener that the owner allows once. Android can disconnect it, so the app asks for it again |
| Linux | The node becomes a monitor of the session bus |
| Windows | Only a program in the session of the user can read them. So the desktop app does it, also beside an installed node, and then sends them itself. At its start it sends what Windows still shows from the time while it was closed, with the real time |
| macOS, iPhone | Not possible. No app may read the notifications of another one |

## What rings elsewhere

The list has all of them. `notifications/announcer.go` decides which ones are pushed.

- **Fresh ones** ring one by one, up to a limit for each device. What had to wait, and what is above the limit, becomes one message that is counted on without a sound.
- **One message on several devices rings once,** whatever phone or copy of the app shows it. A device that shows it itself gets no copy. Only the beginning of a long text counts, because newer versions of Android cut it at 1,024 characters. This needs no setup. `TSYN_APP_ALIASES` still joins apps by hand.
- **What a program itself calls unimportant,** what made no sound and what the owner had dismissed is stored and not pushed.
- **A device that cannot read its notifications any more** gives one push. One that says nothing at all gives none, because the hub cannot tell a phone without the app from one that sleeps. The apps then say since when nothing was heard.

## An answer from another device

A notification that has a field for an answer on the phone can be answered from any device of the owner, and its own buttons can be pressed there. Off at first, and the switch is on the phone.

```
any device  -- POST .../answers -->  hub, in memory  -- nudge -->  phone  -- takes it once, answers in the app, says how it ended -->  hub  -->  any device
```

- **Only what is offered.** While its switch is on, a phone says with each notification if it has a field and which buttons. The hub refuses everything else.
- **Never late.** What the phone does not fetch within 20 seconds is thrown away. An answer to a chat of an hour ago would come as a surprise.
- **Never twice.** Each answer has an `Idempotency-Key` from the app that asks, and the phone gets it once. The hub writes this key down before it hands the answer over, and knows it for a day, also after a restart. When the phone fetched it and then said nothing more, the app says that nobody knows if it was sent.
- **The text is in memory only,** until the phone fetched it, and never in a log. The audit log says who answered on which phone and how it ended.
- **The chat stands above the field.** The hub finds the last six messages of the same chat among what it stored, by the key that the phone gives to all of them. When something came after the opened message, the app shows that instead of what came before, so nobody answers an old question.

## A summary by an agent

When the owner turned it on, an agent on one of their computers sums up what came while a device was away.

- **The plain message comes at once.** The summary takes the place of its text later, without a sound, and does not bring back what was read.
- **It costs nothing extra:** only accounts with a limit and enough room are asked, a few times a day at most. An account with an API key is never used.
- **It is no session** and is stored nowhere. Claude Code runs without tools, and the node takes no answer from a process that has one. Codex needs 0.179.0 for the same.
- **What may leave** is decided on the hub, see [security.md](../security-of-agents.md#notifications-that-an-agent-sums-up).

## An agent that reads them

With a second switch, also off at first, a session gets the tool `read_notifications`, to answer a question such as "what did Ann write about Friday?". Not in `auto`, because such a session runs commands without asking, and a text of a stranger could ask for one. The same rules decide what it never sees, and the search looks only at what the agent may see, so nobody can guess a code by searching for it.

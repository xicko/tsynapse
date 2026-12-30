# Notifications

How notifications of phones and computers reach the hub, and which of them are shown on other devices. Messages of the hub itself are described in [push.md](push.md), the reasons in [notifications.md](../decisions/notifications.md) of the decisions.

## From a device to the hub

A device queues its notifications and sends them in batches, a phone over REST and a computer over its node link.

- **None is lost while the hub is offline, and none is stored twice.** They are queued for up to 14 days. Each queue has an ID and numbers its entries, so a lost response does no harm. When the queue is full, the app with the most entries loses its oldest ones.
- **One invalid notification does not block the others.**
- **The queue belongs to a hub, not to an address.** If the hub announced its new address, or the owner confirms that it is the same hub, the queue, unsent answers, transfers and everything that the owner enabled for this hub are kept. For a different hub all of that is turned off, the queue and the answers are deleted, and the transfers stay with the old address.
- **The list is sorted by the time at which notifications were shown,** also when they arrive late or from a device with a wrong clock.
- **Never sent:** notifications of tsynapse itself and of ntfy, progress bars, ongoing ones such as music, and transient notifications. The hub also recognizes its own push messages when they come back.
- **An app, one kind of its notifications, or a word can be blocked,** for one device or for all. Such a notification is not stored. A kind is a channel of Android, with the name that its settings show. Other systems have none, and there the app or a word is blocked. A rule for an app or a kind can be limited to the messages with one text. A rule can also only collect: the hub keeps the notification, and no other device shows a message for it. Rules with such a limit have a table of their own, because an older hub would block everything that they name. After a step back to it they rest. (`TestABlockedNotificationLeavesNoTrace`)
- **Notifications that are opened or dismissed on the phone** are removed from the other devices. The hub keeps how each one ended: opened, swiped away, removed by its app, or answered from another device. Only Android says it.
- **The hub counts what comes often and is never opened** (`unopened.go`), for the last 30 days and for each kind, without any model. A kind is listed when at least 5 of its messages were swiped away or taken back by their app and none was opened or answered. An open in tsynapse counts, too, and the same message on several devices counts once. Those that rang most come first. Never listed are:
  - calls, alarms, reminders, events and messages, by the category that Android gives them, and each kind that belongs to a chat,
  - kinds with a code or an amount of money in one of the newest 200 texts, and banks, by the same lists of words and the same category of Google Play as for the [summary](#summaries-by-an-agent),
  - an app that the hub has not looked up on Google Play yet. One that is not there is judged by its name and texts,
  - what a rule blocks already, and what the owner keeps,
  - an app as a whole when it has channels, because some of its messages came before the phone sent the channel.
- **When some messages of a kind were opened, the hub looks for a word in the others** (`repeated_words.go`), such as the name of a district in the weather. It is in at least 5 messages that were swiped away or taken back, in none that was opened, and always written with a capital letter. Scripts without capital letters have no such condition. At most 3 words of a kind are listed, those in the most messages first. Apps that Google Play lists under communication are left out, because a word there is often the name of a person.
- **On a phone that showed such a kind, its row also leads to the page of the channel in the settings of Android,** or to that of the app when it has no channels. A rule stops the message on the other devices, and only Android can silence it on the phone itself. For a single word there is no such page.
- **One-time codes** are hidden from the app by Android 15 and newer, unless it has permission to see them. A phone with a SIM card that hides them says so on Notifications and in its setup, and the other devices show it too. On a rooted phone one press allows it, on others one ADB command.

| System        | How notifications are read                                                                                                                                                                                                                                         |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Android       | A notification listener that the owner enables once. Android can disconnect it, so the app reconnects it                                                                                                                                                           |
| Linux         | The node monitors the session bus                                                                                                                                                                                                                                  |
| Windows       | Only a program in the user session can read them. So the desktop app does it, also next to an installed node, and sends them itself. At its start it also sends notifications that Windows still shows from the time while it was closed, with their original time |
| macOS, iPhone | Not possible. No app may read the notifications of other apps. An iPhone can only [send its one-time codes](#one-time-codes-of-an-iphone) |

### One-time codes of an iPhone

An automation of Apple's app Shortcuts runs when a message comes, and sends its text to `POST /text-messages`. The hub takes the device from the Tailscale connection, so the automation holds no key. A message without a one-time code is neither stored nor logged. One with a code becomes a notification of that iPhone and goes [the way of every code](#what-is-pushed-to-other-devices). The app shows the steps on the iPhone, under **Settings > Messages > Push messages**. (`TestAnIPhonePassesOnOnlyCodes`)

## What is pushed to other devices

The list contains all notifications. `notifications/announcer.go` decides which ones are pushed.

- **New ones** are pushed individually, up to a limit per device. Delayed ones, and those above the limit, are pushed as up to three messages and then combined into one that is updated. Only the first can ring, and only if it is recent.
- **A one-time code is pushed at once** ([one rule](../../server/internal/secrecy/login_code.go) reads it). The phone that gets it does not gather it with others, and the hub skips its limits, the catch-up and "Quiet at a computer". The code is the title, Copy is the first button, and the message disappears after 10 minutes. A rule of the owner that only collects still wins. On Android it has a channel of its own that may pass Do Not Disturb. A wrong guess cannot ring all day: each sender rings 3 times this way and then once every 5 minutes, and never twice with the same code. Above that it is a notification like others.
- **One message on several devices is pushed once,** regardless of which phone shows it, or which copy of the app, since some phones can install an app twice. A device that already shows it gets no copy. Only the beginning of a long text is compared, because newer versions of Android truncate it at 1,024 characters. This needs no configuration. `TSYN_APP_ALIASES` joins apps manually.
- **The lines of one chat are one message,** as on the phone itself, with the last lines. Only the phone knows which lines it shows as one entry, and the name of that entry can contain a phone number. So the hub gives them an ID of its own, `chatId`, until the chat is opened or removed on the phone. `tsyn news` on a computer uses it (`node/news/chats.go`): the lines that nobody read yet stay in the message.
- **Notifications with low priority or without a sound,** and those that the owner had dismissed, are stored but not pushed.
- **If a device can no longer read its notifications,** the owner gets one push message. There is none for a device that is completely silent, because the hub cannot distinguish a phone without the app from a sleeping one. The apps then show since when nothing was received, and a phone that is online and silent for half a day is reported as a [problem](operation.md#problems).

## Answering from another device

If a notification on the phone has a reply field, it can be answered from any device whose login the hub allows, and its action buttons can be pressed there. This is off by default, and the switch is on the phone.

```
any device  -- POST .../answers -->  hub, in memory  -- nudge -->  phone  -- fetches it once, answers in the app, reports the result -->  hub  -->  any device
```

- **Only offered actions.** While the switch is on, the phone reports for each notification whether it has a reply field and which buttons it has. The hub rejects everything else.
- **Never late.** An answer that the phone does not fetch within 20 seconds is discarded. An answer to a chat from an hour ago would be a surprise.
- **Never twice.** Each answer has an `Idempotency-Key` from the requesting app, and the phone gets it once. The hub stores this key before it delivers the answer, and keeps it for a day, also across a restart. If the phone fetched the answer but reported nothing, the app says that the result is unknown.
- **The text is only kept in memory** until the phone fetched it, and never logged. The audit log contains who answered on which phone and the result. (`TestTheTextOfAnAnswerIsWrittenNowhere`)
- **The app shows the chat above the reply field.** The hub finds the last six messages of the same chat with the key that the phone assigns to them. If newer messages arrived after the opened one, the app shows those instead, so that nobody answers an outdated question.

## Summaries by an agent

If the owner enables it, an agent on one of their computers summarizes what arrived while a device was offline.

- **The plain message is sent immediately.** The summary replaces its text later, silently, and does not restore messages that were read.
- **It has no extra cost:** only accounts with a usage limit and enough usage left are used, a few times a day at most. An account with an API key is never used.
- **It is not a session** and is not stored. Claude Code runs without tools, and the node rejects an answer from a process that has one. (`TestAnAnswerOfAnAgentWithToolsIsRefused`)
- **The hub decides which notifications are included,** see [security.md](../security-of-agents.md#notifications-that-an-agent-sums-up).

## Access for agents

A second switch, also off by default, gives sessions the tool `read_notifications`, to answer questions such as "what did Ann write about Friday?". It is not available in `auto`, because such a session runs commands without asking, and a text of a stranger could ask for one. The same rules filter what the agent sees. The search only covers these filtered notifications, so an agent cannot find a code by searching for it. (`TestNotificationsAreOfferedOnlyWhileTheOwnerAllowsIt`, `TestAnAgentReadsNothingThatIsSecret`)
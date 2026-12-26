# Notifications

How notifications of phones and computers reach the hub, and how the hub notices that a device went silent. What the hub sends out is in [push.md](push.md).

## Mirrored notifications

A device collects its notifications in a queue and hands them over in batches of up to 100: a phone with `POST /devices/{deviceId}/notifications/batch`, a computer with `notifications.mirrorBatch` over the node link. The calls for a single notification stay for older apps and nodes.

- **A lost answer stores nothing twice, however long it takes.** Every queue has an id and gives each notification the next number. The hub locks the row of the queue, passes over numbers that it has settled, and raises the last number in the transaction that stores the rest. The device forgets everything up to `lastSequence` in the answer. The hub forgets a queue after 90 days of silence.
- **One bad notification does not hold up the others.** The hub cuts texts that are too long and answers `refused` for one that it cannot read. If Postgres refuses the batch because of what one of them holds, the hub stores them one by one. For any other failure it stores nothing and answers 503, or `unavailable` on the link.
- **The route takes unknown fields**, unlike all others, so a newer app can say more to an older hub. The body may be compressed with gzip and may expand to 1 MiB.
- **One batch is one event** and one call for push messages.
- **The list is in the order in which notifications were shown.** The id of a notification is a UUIDv7 made from that time, so cursors, indexes and older apps need nothing new. The time is corrected when the clock of the device is more than 30 seconds off. A time in the future or more than 30 days ago counts as the time of arrival. A single call says nothing about its clock, so there the id has the posted time only when that is more than a minute old.
- **The same text within 30 seconds** counts once, unless the device says that it is one message of a conversation.
- **The device and the app are stored once.** `notification_sources` has a row for each device with each app and its name, and a notification has only its number. The number is made from these texts by `notification_source_id`, so it needs no sequence. When its last notification goes, the source goes too.
- **A search reads all notifications,** which takes about 6 ms for the 9,000 of a month and 60 ms for 108,000. An index for parts of words took more room than the notifications themselves, and every dismissal wrote to it.

## Notifications of a phone

The Kotlin module in `apps/mobile/modules/tsynapse-native` keeps its queue in the database `tsynapse-services.db`. Nothing of it depends on the app being open.

- **Notifications wait for up to 14 days and up to 16 MiB**, or 2 MiB while the phone has less than 200 MB of free space. Over the limit, the oldest one leaves of the app that takes the most room. The table `dropped` counts for each app how many were left out, and from when to when. An update of the app changes the tables and keeps what is in them.
- **A single message goes out at once.** What arrives in the next 2 seconds goes out together after them. After a failed attempt the phone only stores for 30 seconds, then for up to 5 minutes, unless the network changes.
- **A new network or the tailnet coming up** starts a delivery after 2 seconds, one for many changes. A hub that is down while the network works is tried for about 5 minutes, then after 5 and 10 more, and after that by the workers that run every 15 minutes. While the phone sleeps, Android decides when any of this happens.
- **A batch holds up to 100 notifications and 256 KiB**, compressed with gzip. After a timeout or a refusal the next one is half as large, down to a single one, and only that one is dropped or moved to the end. A hub that answers 404 or 405 to the batch route is older: it gets single notifications for an hour, with the fields it knows.
- **Each message of a conversation is its own entry**, with its own sender and time. Android itself puts only the last one into the text of a notification. The phone remembers a fingerprint of the last 2,000 messages, so it sends only what was added, also after a restart. Answers of the owner are not sent. When all messages are from the owner, the notification is read like any other.
- **When Android connects the listener again**, the phone looks at everything that is still shown and sends what it has not seen, with its real time. The first time it gets access it sends nothing of what is already there. Work that runs every 15 minutes asks Android for the listener when it is gone.
- **What the owner has dismissed on the phone** before it was sent is marked, so the hub stores it without a push message.
- **The queue belongs to a hub, not to an address.** `GET /me` returns `hubId`, which stays the same when the hub gets another address. After a change of the address the queue waits until the new one has said who it is. If that is another hub, or one too old to say it, the queue is deleted.

## Notifications of a computer

A computer sends its notifications with `notifications.mirrorBatch` over the node link, and one by one with `notifications.mirror` to a hub that does not know batches. The hub treats them like those of a phone: the same block rules, the same check for repeats, the same list and push. The capability `notifications` is off until it is named in `TSYN_NODE_CAPABILITIES`, which the switch in the desktop app does.

| System  | How they are read                                                                                                                                                    |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Linux   | The node becomes a monitor of the session bus and reads the calls `org.freedesktop.Notifications.Notify` and `org.gtk.Notifications.AddNotification`                   |
| Windows | The node starts the desktop app as `tsynapse read-notifications` and reads its output. It asks `UserNotificationListener` every 5 seconds and says only what is new |
| macOS   | Not possible. No app may read the notifications of another one, and the app says so                                                                                  |

- **On Windows only a program in the session of the user can read them.** A node that the [install command](../setup.md) set up runs outside of it. The desktop app beside it then reads them and sends them by itself with `POST /devices/{deviceId}/notifications/batch`, the call of the phones, while everything else stays with that node. The hub sees by the address in the tailnet that they come from this computer, and the installed node takes them from nobody. The switch in the app decides, whatever the node allows. The queue and all rules below are the same, only the file for what waits is in the folder `tsynapse-app`. When the app itself is the node of the computer, it first takes over what an earlier version left in `tsynapse-node`. On Linux the installed node reads them when it has the capability.
- **The node reads for as long as it runs**, also while the hub is away. Notifications wait for up to 14 days and up to 16 MiB, with the time at which they were shown. When there are more, the oldest one leaves of the app that takes the most room. One app has 200 at once and one more every 2 seconds; above that it loses its own oldest, so a program in a loop does not write to the disk all day.
- **They survive a restart.** What the hub has not taken 5 seconds after it was shown goes to `notifications.jsonl` in `tsynapse-node` in the cache folder of the user, and the rest of the queue when the node stops. While the link works, nothing is written. The file goes away with the last notification in it, when the capability is switched off, when the node links to another hub, and with `tsyn uninstall`. If the disk refuses, the queue stays in memory and the log says so once. A crash loses at most the last seconds.
- **Every start of the node begins a new queue** with its own id. What the file still holds keeps the id and the number it was written with, so a notification that was sent just before a crash is not stored twice, and no number is used for two of them.
- **A computer that starts with a wrong clock** deletes nothing for an hour when its queue comes from the future.
- **A batch holds up to 100 notifications and 256 KiB.** When the hub does not answer within 30 seconds, or cannot read a batch, the next one is half as large, down to a single notification; then only that one is dropped or moves to the end. After a success the batches grow again, up to the size that failed before, and past it only after eight more. A computer sends 5,000 at once and then 5 every second, and the hub answers `unavailable` above 10,000. To an older hub it sends 30 at once and one more every 2 seconds, as before.
- **When reading stops**, for example because the bus restarts or Windows withdraws its consent, the node says why, tries again after 1 second and then up to every minute. What was shown in the meantime is not sent, also not what Windows still has in its list.
- **Never sent:** notifications of tsynapse, tsync and ntfy, also those that a linked phone or a browser shows; transient ones; progress and volume bars; empty ones; and those above 16 MiB, pictures included. On Linux also those with an open file in them and those that go to another program than the one that shows notifications.
- **What a program itself calls unimportant** is in the list and rings nowhere, often a new song or a network that is connected again. On Linux that is a notification of low urgency, or of the priority `low` from a GNOME app. One that asks for no sound rings all the same, because its program plays one of its own. Windows does not say how important a notification is.
- **A notification that changes** is compared with what it showed before. It is not sent when it says the same within 10 minutes, or when it holds a percentage and only its numbers change. The first step of a download is therefore sent, and so is its end. Windows does not say what changed: there a notification counts as changed when an older one of the same app goes away at the same time. The hub also takes two with the same text within 30 seconds for one, like for phones.
- **The hub stops echoes.** It remembers the pushes of the last day in memory. A notification is a duplicate when the title and the text of a push make up at least half of it, or when it comes from the page of the ntfy server.
- **A page in a browser** is shown with its site in `conversation`, so a rule for text can block one site. Nothing else is taken out of a text.
- **Aliases of apps** join copies of an Android app and do not apply here.

## What is pushed

`notifications/announcer.go` decides which of the stored notifications ring on the other devices. The list has all of them.

- **Fresh ones** are pushed one by one, 3 at once and one more every 15 seconds for each device they come from. Fresh means that the device had to keep it for 30 seconds at most. A single one that comes without others may be up to 10 minutes old.
- **What had to wait** longer, and the fresh ones above that limit, are gathered until nothing came for 5 seconds, or for 30 while the device still has more, but at most for a minute. Up to 3 are then pushed one by one. More become one message with the number for each app. What follows within 10 minutes is counted on in the same message. It names up to 3 apps and who wrote there. The first message rings once if something in it is newer than 10 minutes, and everything after it is quiet.
- **One message on several devices** rings once. `notifications/occurrences.go` joins what has the same title and text within 2 minutes, whatever phone or copy of the app shows it. For two apps that never showed the same before it is 10 seconds. A number in brackets in the title, such as "(3 messages)", and signs that nobody sees do not count. A device that shows the same words again with the same app shows another message.
- **Copies of an app need no setup.** The hub remembers in `notification_sharers` which devices show what an app shows, also with another package name, for 7 days after the last time. `TSYN_APP_ALIASES` still joins apps by hand, for the block rules and the names as well, and is applied first.
- **A device that shows the message itself gets no copy,** also when it made no sound there, was dismissed at once or is blocked from there. When other devices usually show the same, the first one waits 3 seconds, so that they can say so. Such a device that says nothing in that time, because it sleeps, gets its copy without a sound. When its own notification comes later, `core.Push.WithdrawFrom` takes the copy away from that device alone. This holds for fresh ones, for a burst and for a summary.
- **After a restart** the hub reads the notifications of the last day before it takes new ones, so it knows what it has told.
- **The list has all of them.** A copy names the first one in `copyOf`, and each names the others in `alsoOn`. The app shows one row with all devices and deletes all of them together, and `tsyn news` shows one message.
- **What the owner had dismissed** on the device it came from is not pushed.
- **A copy is useful for 4 hours.** A phone that was off for longer finds the older ones in the list.

## A summary by an agent

When the owner turned on `sumUpNotifications`, an agent on one of their computers sums up what came while a device was away. `notifications/summed.go` joins it to the message, `notifications/summarizing.go` asks for it, and `notifications/summary` holds the rules for texts, which touch neither the database nor the network.

- **The plain message comes at once.** The summary takes the place of its text later, with the same key and without a sound. When nobody answers within a minute, the plain text stays. When the message was read or swiped away in the meantime, `OnlyIfUnread` in `core.Message` keeps the summary from bringing it back.
- **When:** the device has nothing more to send, something is older than 10 minutes, and at least 10 texts may be sent. At most 4 summaries begin in 24 hours, for all devices together. `notification_summaries` counts them before a text leaves, so a failed one counts, too.
- **Who:** `accounts.WithRoom` asks the connected computers for their limits and names the accounts that have used at most 80 percent of each limit, the emptiest first. A limit for a single model does not count. An account without limits, for example with an API key, is not used, because each question would cost money. When one agent fails, the next one is asked, up to three.
- **What:** the newest texts that were not dismissed, at most 150 and 16 KB, one JSON object in each line with the app, the sender, the chat, the text and the time. [What is never sent](../security.md#notifications-that-an-agent-sums-up) is decided on the hub.
- **The answer** is cut to three sentences and 400 characters. The line below it says which agent read how many of them, and what came since.
- **Apps:** `GET /notification-summary-apps` lists the apps that sent something and why one is left out. `PATCH` changes one. The app shows both in its settings, below the switch. The category of an Android app comes from the page of Google Play that the hub reads for its name and icon.

On the computer this is `agent.aside`: one text, one answer, one at a time and 45 seconds at most. It is no session. It is in no list, and nothing of it is stored.

- **Claude Code** runs with the model `haiku`, low effort and its own system prompt. The node reads the `init` event and takes no answer from a process that has a tool.
- **Codex** needs 0.179.0. The thread is started with `isolatedDynamicTools` and no environment, and the node sends the text only after Codex has confirmed that. It takes the smallest model that the account offers, by the names nano, mini and luna, or the usual one.

## An agent that reads them

When the owner turned on `agentsReadNotifications`, an agent can answer a question such as "what did Ann write about Friday?". It has the tool `read_notifications` for that, over the same MCP server as the other tools for [devices](devices.md#the-devices-of-the-owner-for-agents). `devicetools/reading.go` answers it, and `notifications/reading.go` finds the notifications.

- **It is one switch for the whole hub, off at first.** While it is off no session has the tool. The hub looks at the switch at each use as well, and the tool comes and goes in sessions that run. It is turned on from a device that may trust computers, usually a phone, so an agent cannot do it from its computer.
- **Not in every session.** One that only reads has no tools of the hub. One in `auto` does not get this one, because it runs commands without asking, and a text of a stranger could ask for one. A plan that waits for its yes may read.
- **What an agent asks for:** a device, a part of the name of an app, words, and a time from and until. Without a time these are the last 24 hours. It gets 10, or up to 20 when it asks for more, the newest first, and the time to go on from. One answer looks through at most 1,000.
- **What it gets:** one JSON object in each line with the device, the app, the sender, the chat, the text and the time in the time zone of the owner. A text has at most 1,000 characters, and long numbers and links are taken out as in a summary. A message that several devices showed comes once.
- **What it never gets** is decided by [the rules of the summaries](../security.md#notifications-that-an-agent-reads), with the same list of apps, and a text that looks like a password or a key as a whole or in one line is left out, too. The answer says how many were left out. Words are searched in what the agent may see, and the number does not depend on them, so nobody can guess a code by searching for it.
- **An older node** does not know the tool and offers none.

## Whether a device still sends

Each batch also says how the device is: `state` (`ok`, `no-access` or `reader-failed`), how many of its queue will never come (`leftOut`), and since when the oldest one waits. A device whose state or count changed sends an empty batch, and at least one every 12 hours. An older hub ignores these fields.

- **`GET /notification-senders`** lists the devices that ever sent one, with their state. The hub counts what was left out over all queues of a device, and starts again at zero when 14 days pass without another one. An app that gets a 404 shows nothing.
- **One push** goes out when a device has not been able to read its notifications for 15 minutes, and then none until it works again. The settings for alerts apply. A device that never sent one is not missed, and neither is a computer where the owner switched the capability off.
- **A device that says nothing at all** gets no push, because the hub cannot tell a phone without the app from one that sleeps. After 26 hours online without a word, the apps say since when nothing was heard.
- **On the phone itself** a card on Devices and Notifications names the most important thing that is missing, with the button that repairs it. The cross hides that one until it was solved and comes back.

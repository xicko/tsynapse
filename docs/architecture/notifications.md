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

- **The node reads for as long as it runs**, also while the hub is away. Notifications wait for up to 14 days and up to 16 MiB, with the time at which they were shown. When there are more, the oldest one leaves of the app that takes the most room. One app has 200 at once and one more every 2 seconds; above that it loses its own oldest, so a program in a loop does not write to the disk all day.
- **They survive a restart.** What the hub has not taken 5 seconds after it was shown goes to `notifications.jsonl` in `tsynapse-node` in the cache folder of the user, and the rest of the queue when the node stops. While the link works, nothing is written. The file goes away with the last notification in it, when the capability is switched off, when the node links to another hub, and with `tsyn uninstall`. If the disk refuses, the queue stays in memory and the log says so once. A crash loses at most the last seconds.
- **Every start of the node begins a new queue** with its own id. What the file still holds keeps the id and the number it was written with, so a notification that was sent just before a crash is not stored twice, and no number is used for two of them.
- **A computer that starts with a wrong clock** deletes nothing for an hour when its queue comes from the future.
- **A batch holds up to 100 notifications and 256 KiB.** When the hub does not answer within 30 seconds, or cannot read a batch, the next one is half as large, down to a single notification; then only that one is dropped or moves to the end. After a success the batches grow again, up to the size that failed before, and past it only after eight more. A computer sends 5,000 at once and then 5 every second, and the hub answers `unavailable` above 10,000. To an older hub it sends 30 at once and one more every 2 seconds, as before.
- **When reading stops**, for example because the bus restarts or Windows withdraws its consent, the node says why, tries again after 1 second and then up to every minute. What was shown in the meantime is not sent, also not what Windows still has in its list.
- **Never sent:** notifications of tsynapse, tsync and ntfy, also those that a linked phone or a browser shows; transient ones; progress and volume bars; empty ones; and those above 16 MiB, pictures included. On Linux also those with an open file in them and those that go to another program than the one that shows notifications.
- **A notification that changes** is compared with what it showed before. It is not sent when it says the same within 10 minutes, or when it holds a percentage and only its numbers change. The first step of a download is therefore sent, and so is its end. Windows does not say what changed: there a notification counts as changed when an older one of the same app goes away at the same time. The hub also takes two with the same text within 30 seconds for one, like for phones.
- **The hub stops echoes.** It remembers the pushes of the last day in memory. A notification is a duplicate when the title and the text of a push make up at least half of it, or when it comes from the page of the ntfy server.
- **A page in a browser** is shown with its site in `conversation`, so a rule for text can block one site. Nothing else is taken out of a text.
- **Aliases of apps** join copies of an Android app and do not apply here.

## Whether a device still sends

Each batch also says how the device is: `state` (`ok`, `no-access` or `reader-failed`), how many of its queue will never come (`leftOut`), and since when the oldest one waits. A device whose state or count changed sends an empty batch, and at least one every 12 hours. An older hub ignores these fields.

- **`GET /notification-senders`** lists the devices that ever sent one, with their state. The hub counts what was left out over all queues of a device, and starts again at zero when 14 days pass without another one. An app that gets a 404 shows nothing.
- **One push** goes out when a device has not been able to read its notifications for 15 minutes, and then none until it works again. The settings for alerts apply. A device that never sent one is not missed, and neither is a computer where the owner switched the capability off.
- **A device that says nothing at all** gets no push, because the hub cannot tell a phone without the app from one that sleeps. After 26 hours online without a word, the apps say since when nothing was heard.
- **On the phone itself** a card on Devices and Notifications names the most important thing that is missing, with the button that repairs it. The cross hides that one until it was solved and comes back.

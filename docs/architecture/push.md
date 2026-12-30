# Push messages

How a message of the hub reaches phones and computers, and how it is removed again. The reasons are in [push.md](../decisions/push.md) of the decisions.

## Sending

A feature calls `core.Push.Send` and does not wait. `push` sends the message to every Android device with a token, to every iPhone that is connected through Bark, and to one ntfy topic. Computers [fetch messages themselves](#what-computers-show).

- **A message has a key** that identifies its subject, such as `note:<id>`. A newer message with the same key replaces it: in the hub, during delivery and on the screen.
- **A message expires.** After that it is not delivered any more.
- **A message is localized for each device.** The sender writes `wording.Say("New file from %s", name)`, and the text contains all languages of the hub. The language is selected when the message is sent to a device, and when a computer reads its list. ntfy has no device and gets English. Names and text from people, agents or commands are inserted with `wording.AsIs` or as a value, and are never translated.
- **The queue is in memory,** and a failed message is retried with increasing delays until it expires. Only messages that are left when the hub stops are stored until the next start, without the notifications of other devices. A slow device or server does not block others.
- **Mirrored notifications have the lowest priority.**
- **With "Quiet at a computer", phones stay silent while somebody works at a computer** that shows the same message. This is on by default. Requests of agents, one-time codes, jobs, alerts and problems always ring.
- **With "Ring where I am", other phones stay silent** while one phone that is in use shows the same message. This is off by default. If no phone reports that it is in use, all of them ring. Urgent messages ring everywhere.
- **A message about something that is already on the screen is not shown.** This applies to its list and to its own page, never to the page of another session, device or chat. The hub, the app, Android and the desktop app are tested with [the same examples](../../server/internal/push/testdata/pages.json).
- **Messages written by a person wait a week** for a phone or a computer that is away. Most other messages expire after a day, because they are outdated by then.
- **Each chat is a separate group.** `chatWith` names the chat, without it the message is for everyone. A press opens that chat. "Reply" answers there, and its field shows the recipient.
- **After a restart of the phone or an update of the app, the shown messages are restored,** silently and with their original time. Android removes all notifications in these cases without telling the app. The app first asks the hub which ones were read elsewhere in the meantime, and waits at most 10 seconds. Without the hub it restores all of them.
- **Before the first unlock, one generic notification says that something is waiting,** without a number, a name or an app. It needs Android 9. The messages themselves stay at Google until then: for messages after the restart the hub only sends this hint, to Android phones that are offline. It rings once, and only for a message with a sound. It disappears when the real messages arrive.
- **A problem and a security event fit on a lock screen:** the title says what happened in at most 50 characters, the text says what to do in at most 140. The page in the app has the details.
- **Message texts are never logged,** also not after an error. (`TestSecretsAndMessagesNeverReachTheLog`)

## Requirements of the services

**Google (FCM)**

- When more than 100 messages are pending for a phone, Google discards all of them. So the hub counts the pending messages. The app is told when messages were discarded, and fetches them from the hub. If that fails, it retries as soon as a network or Tailscale is available. It also sends a renewed token to the hub then.
- A message may have 4 KB. The hub truncates title and body together to about 3 KB.
- For messages with a collapse key, Google allows a burst of 20 and then one every 3 minutes per phone.
- The Android app receives data messages and creates the notification itself. A message without a text only wakes it, for example to download a file.
- **Each message for the Android app is authenticated,** and the app shows no text without a valid seal. The app creates a random key of 32 bytes and sends it to the hub together with its push token. The seal is an HMAC-SHA256 over all fields. If it is invalid, the app shows nothing, asks the hub for unread messages and sends the key again, so that a hub with a restored backup works again.
- A message about [copied text](clipboard.md#arriving-on-android) has normal priority, is sent at most once a second, and expires after 10 minutes. At most 10 of them are pending at Google.

**Android**

- It rejects new notifications above 50, so the app shows at most 40.
- The app has one channel for each kind of message, so the owner can silence a kind or let it bypass Do Not Disturb.
- When the summary of a group is removed, Android removes all of its notifications, too.

**Bark** is used for iPhones because there is no tsynapse app in the App Store. The owner opens the hub in Safari on the iPhone and pastes the address that Bark shows under **Settings > Messages > Push messages**.

- Removing a message needs a silent push, which Apple throttles, and Background App Refresh for Bark. So a message can stay.
- An iPhone that is no longer registered at Bark is reported in **Needs attention**.

**ntfy** cannot exclude the device that caused a message. ntfy.sh allows 250 messages a day, so it only gets some of the mirrored notifications, unless `TSYN_NTFY_MIRRORED` changes this.

The [settings](../settings.md) list the configuration of each service. Without any service, messages are only stored for computers, and `POST /broadcasts` returns 503.

## Special messages

- **Agents at work** is one ongoing, silent notification with the state of all agents. The hub always sends the complete state with normal priority, so it wakes no phone, and it expires after 20 minutes without an update. On Android 16 it is a Live Update.
- **Ring to find a phone** uses a repeating notification on the alarm channel, so it also rings in silent mode. It ends after 2 minutes, and a phone that was offline does not ring later.
- **`tsyn tell <command>`** reports the end of a command. Its last line of output and the arguments are omitted if they look like a secret. The name of the program is always sent. Without a configured hub the command does not start, so that nobody finds out about it an hour later. (`TestASecretInTheCommandIsNotTold`)
- **That the hub is offline** is reported by [another computer](operation.md#when-the-hub-itself-is-away), without a seal and without a text. The app only accepts it if it contains exactly the field `hubAway`, and then checks the hub itself.
- **A page for one computer** waits there as a message and opens with one click.

## What computers show

Computers have no push service. `tsyn news` reads the lists of the hub instead: notes, files, notifications, jobs, agents and their requests. **Messages without a list are announced:** the feature marks such a message with `OnlyPushed`, and the hub keeps it in `GET /announcements` until it expires. So a computer that was off for a day does not show that a device was offline for an hour. A test detects messages that do not reach computers. Computers show all messages silently. They use the language that the app reported for this computer, and refresh it at most once a minute.

**It only sends requests after an event.** For notifications, the longest list, the hub only returns new or changed entries.

**A one-time code does not wait for the others.** Its event says that there is a code, and the computer then asks at once instead of after up to 5 seconds. The code is the title of the message, and a button copies it. Ten minutes after the code came to the phone, the message goes, and a copied code leaves the clipboard. An older code is shown like any other notification.

**After an interruption** a computer continues where it stopped. It stores IDs and states, but no text. Messages of the last week are shown, messages of jobs only for 12 hours, and many from one source are combined into one. Messages that were read on another device are excluded, and so are agents that continue automatically after a restart.

## Removing messages

A message that was read, answered or deleted on one device is removed from the others.

- **A feature removes outdated messages** with `core.Push.Withdraw`. Phones and computers report what was opened or dismissed there. A message that disappears without a user action does not count as read.
- **What is opened inside the app counts as well:** a chat, a session, a mirrored notification, a file and the page of a job (`reading/`). Opening the last line of a mirrored chat also reads the lines above it in the same message. A file that the device sent itself stays new for the others.
- **A request of an agent** is only removed when it is answered, expires or is withdrawn.
- **A message to one device is reported as delivered** as soon as it is shown there, even if nobody opens it. If the hub is offline, this is reported later.
- **Many removals on phones take time:** after some in a row the hub collects them, because Google only allows one every few minutes.
- **Computers fetch** the list of withdrawn messages, which is kept for 7 days, so this also works after sleep and without Firebase.

What each operating system allows is described in the [README of the desktop app](../../apps/desktop/README.md#removing-messages).

## Widgets and bubbles

Both are native, because they have to update while no JavaScript runs.

- **The widgets,** only on Android, show devices, agents that work or wait, their requests, and saved commands that can be started with a press. The header shows the time of the data. Requests cannot be approved in a widget, and commands of agents are not shown.
- **The agents of a widget** come from `GET /agents-at-work`, which counts like the notification of the agents at work. That notification also updates the widget, so the hub sends it to a phone that has turned it off but shows the widget.
- **Each devices widget has its own choice of devices,** made in its settings on the home screen. That page is native and reads the list that the widget already has, so it opens without the hub. Without a choice, or when no chosen device is left, the widget shows all.
- **A device is shown with its [character](devices.md#characters),** and so is the message that it is online or offline. The hub only sends the name of the character. The app has the picture.
- **A bubble** shows a session on top of other apps. Android disables bubbles by default, and nothing becomes a bubble automatically. A collapsed bubble is a notification without a socket or a timer. An expanded one is a small window without React Native, which polls the hub while it is visible.
- **An answer is sent once,** from a bubble as from a notification: its text and key are stored before the first attempt. If an answer from a notification fails, the notification offers to send it again. If the notification is gone, the app puts the text into the message field with the same key, so that the hub accepts it only once. If that field is not empty, the answer waits.

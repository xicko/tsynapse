# Push messages

How a message of the hub reaches phones and computers, and how it is removed again. The reasons are in [push.md](../decisions/push.md) of the decisions.

## Sending

A feature calls `core.Push.Send` and does not wait. `push` sends the message to every Android device with a token, to every iPhone that is connected through Bark, and to one ntfy topic. Computers [fetch messages themselves](#what-computers-show).

- **A message has a key** that names its subject, such as `note:<id>`. A newer one with the same key takes its place: in the hub, on its way and on the screen.
- **A message has an end.** After that nobody gets it any more.
- **A message is said once and read in the language of its device.** The sender writes `wording.Say("New file from %s", name)`, and the text holds itself in every language of the hub. The language is picked when the message leaves for a device, and when a computer reads its list. ntfy has no device and gets English. Names and what people, agents or commands wrote go in with `wording.AsIs` or as a value, and stay as they are.
- **It waits in memory,** and is tried again with growing pauses until its end. Only what is left when the hub stops is stored until the next start, without mirrored notifications. A slow device or server holds up no other one.
- **Mirrored notifications give way** to everything else.
- **With "Quiet at a computer", phones stay quiet while somebody works at a computer** that shows the same. It is on at first. A request of an agent, a job, an alert and a problem always ring.
- **With "Ring where I am", the other phones stay quiet** while one phone that is in use shows the same. It is off at first and asks for nothing: when no phone says that it is in use, all of them ring. Urgent messages ring everywhere.
- **What is on the screen makes no message.** That is its list or its own page, never the page of another session, device or chat. The hub, the app, Android and the desktop app test this with [the same examples](../../server/internal/push/testdata/pages.json).
- **What somebody wrote waits a week** for a phone or a computer that is away. Most other messages end after a day, because they are old by then.
- **A chat is a group of its own.** A message says with `chatWith` whose chat it is, and without it, it is to everyone. A press opens that chat. "Reply" goes back there, and its field says to whom.
- **After a restart of the phone or an update of the app, what was shown comes back,** without a sound and with its old time. Android takes all messages away then and says nothing. The app first asks the hub what was read elsewhere meanwhile, and waits 10 seconds at most. Without the hub it shows what it has.
- **Before the first unlock one line says that something waits,** without a number, a name or an app. It needs Android 9. The messages themselves stay at Google until then: for what arrives after the restart the hub sends only that word, to Android phones that are offline. It rings once, and only for a message with a sound. The line goes when the real messages are back.
- **A problem and a security event fit on a lock screen:** the title says what happened in at most 50 letters, the text says what to do in at most 140. Their pages in the app have the rest.
- **A text is never logged,** also not when it was refused.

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

- **Agents at work** is one lasting, silent notification with the state of all agents. The hub sends the whole state with a normal priority, so it wakes no phone, and it ends by itself after 20 minutes without news. On Android 16 it asks to be a Live Update.
- **A phone that somebody looks for** rings through a repeating notification on the channel for alarms, so it rings while the phone is silent. It ends after 2 minutes, and a phone that was offline does not ring later.
- **`tsyn tell <command>`** reports the end of a command. Its last line and its arguments are left out when they look like a secret. The name of the program stays. Without a hub in the settings the command does not start, so nobody finds that out an hour later.
- **That the hub is away** comes from [another computer](operation.md#when-the-hub-itself-is-away), without a seal and without a text. The app takes it only when it is exactly the field `hubAway`, and then looks for the hub itself.
- **A page for one computer** waits there as a message and opens with one press.

## What computers show

Computers have no push service. `tsyn news` reads the lists of the hub instead: notes, files, notifications, jobs, agents and their requests. **Messages without a list are announced:** the feature marks such a message with `OnlyPushed`, and the hub keeps it in `GET /announcements` until it expires. So a computer that was off for a day does not show that a device was offline for an hour. A test detects messages that do not reach computers. Computers show all messages silently. They use the language that the app reported for this computer, and refresh it at most once a minute.

**It asks only after an event.** For the notifications, the longest list, the hub sends only what is new or changed.

**After a break** a computer goes on where it stopped. It keeps ids and states, no text. What came in the last week is told, a message of a job only within 12 hours, and many from one source become one message. What somebody read on another device is not told, and neither is an agent that goes on by itself after a restart.

## Removing messages

A message that was read, answered or deleted on one device is removed from the others.

- **A feature names what is over** with `core.Push.Withdraw`. A phone and a computer name what was opened or closed there. A message that vanishes by itself from an empty room was not read.
- **A request of an agent** leaves only when it is answered, runs out or is withdrawn.
- **A message to one device says that it arrived** as soon as it is shown there, also when nobody opens it. While the hub is away, the phone or the computer says it later.
- **On phones it is slow when it is much:** after some messages in a row the hub gathers what to take back, because Google allows only one every few minutes.
- **Computers ask** for what was withdrawn and remember it for 7 days, so this also works after sleep and without Firebase.

What each operating system allows is described in the [README of the desktop app](../../apps/desktop/README.md#taking-messages-away).

## Widgets and bubbles

Both are native, because they have to update while no JavaScript runs.

- **The widgets,** only on Android, show devices, waiting requests of agents, and saved commands that can be started with a press. They refresh when a push message arrives, with the battery report, and every 15 seconds in the first two minutes of a command. The header shows the time of the data. Requests cannot be approved in a widget, and commands of agents are not shown. A device is shown with its character, and so is the message that it is online or offline. The hub only sends the name of the character. The app has the picture.
- **A bubble** shows a session on top of other apps. Android disables bubbles by default, and nothing becomes a bubble automatically. A collapsed bubble is a notification without a socket or a timer. An expanded one is a small window without React Native, which polls the hub while it is visible.
- **An answer is sent once,** from a bubble as from a notification: its text and key are stored before the first attempt. If an answer from a notification fails, the notification offers to send it again. If the notification is gone, the app puts the text into the message field with the same key, so that the hub accepts it only once. If that field is not empty, the answer waits.

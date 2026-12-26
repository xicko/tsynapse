# Messages to phones and computers

How a message of the hub reaches phones and computers, and how it goes away again. The reasons are in [push.md](../decisions/push.md) of the decisions.

## How a message goes out

A feature calls `core.Push.Send` and goes on. `push` sends the message to every Android device with a token, to every iPhone that is connected through Bark, and to one ntfy topic. Computers [read it themselves](#what-computers-show).

- **The Android app gets data and draws the message itself.** The data has the title, the body, `category`, `key`, `channel` and the ids of what changed, such as `fileId` or `deviceId`. The app opens the screen for that category. Google keeps up to 100 of these for a phone that is offline.
- **The app sends its token again once a day,** so a hub that went back to older data finds the phone without anybody opening the app.
- **A message can only wake the app.** With `nudge` in the data it has no text, and nothing is shown. The app looks for the files that wait for it. Several of them are one, and it has a high priority, because Android otherwise keeps it until the phone is used.
- **An app says what it can show** when it registers its token: `accepts` is `data` or `notification`. Without it the hub sends a notification that the system draws, as it does for iOS. Google keeps only the newest of those for a phone that is offline.
- **Room at Google:** when more than 100 messages wait for a phone, Google throws all of them away. So the hub leaves at most 50 mirrored notifications there for each phone, 70 with the quiet ones. Any further one is sent with a life of 0 seconds: it arrives now or never.
- **What Google threw away is asked for again.** Google tells the app when it did, also after a month without a connection. The app then reads `GET /devices/{deviceId}/unread-messages`: what this phone got and should still show, because it is not over and was neither read nor taken back. The hub keeps these messages in memory until they end, and answers with at most 40, requests of agents first. A request rings, of the others one does. When the hub started after the last message that arrived, or is an older version, the app says that some messages are missing. When the hub does not answer, the app asks up to 6 times within about 5 minutes and says it only after the last attempt. The sentence goes away when the app asks again later and gets everything.
- **After a restart of the phone or an update of the app, what was shown comes back.** Android takes all messages of the app away then, and says nothing about it. So the app keeps each message that it shows in its own database, until it is opened, swiped away, taken back or over, for at most 7 days and 200 of them. Then it shows them again without a sound, with their old time, their bundle and their buttons. Before that it asks the hub for up to 10 seconds who it is and reads `GET /withdrawn-messages`, so what was read elsewhere meanwhile stays away. Without the hub it shows what it has, and what is over leaves with the next message that takes something back. A phone that the hub no longer lets in, or that uses another hub, forgets them all. A phone that rings because somebody looks for it does not ring again.
- **Before the first unlock after a restart one line says that something waits.** It is always "Something waits on tsynapse. Unlock to see it", without a number, a name or an app. The phone shows it for messages that it keeps from before the restart. For what arrives since then the hub sends a signal of its own to an Android phone that is offline: `waiting` is `aloud`, `quietly` or `nothing`, and Google may deliver it before the unlock (`direct_boot_ok`). The messages themselves stay at Google until the phone is unlocked. The line rings once after a restart, and only for `aloud`. It leaves when the real messages are back. The hub notices only a phone whose Tailscale is off, looks a second time after 3 minutes, and repeats the same word after 15 minutes at the earliest. An unlocked phone ignores the signal. It needs Android 9.
- **Copies of one app of one device are a bundle on the phone**, such as "pixel: WhatsApp", from the second message on. Everything else stays outside of it. The hub names the bundle in the message. Android wants a summary for each bundle, which the app draws without a sound. It takes the summary away only when no message is left, because Android then takes all messages of the bundle away, too. A press on the summary opens the list of notifications. The app then takes the messages of the bundle away itself and names each of them to the hub as read. On an iPhone, Bark stacks the copies under the same name.
- **On the phone** at most 40 messages are shown, because Android refuses new ones above 50. The summaries of the bundles count among them. The oldest mirrored ones make room. A mirrored one that was on its way for more than 10 minutes makes no sound, and what has an end, such as a request of an agent, disappears then.
- **What is on the screen makes no message.** The app tells the native part which page is in front and unlocked. A note that arrives while the notes are open counts as read, so it leaves the other devices, too. A request of an agent is left out only where it can be answered. The desktop app does the same with the address of its window.
- **Phones stay quiet while somebody works at a computer.** `tsyn news` looks every 30 seconds when the keyboard or mouse was last used, and while that is less than 2 minutes ago it says so every minute with `PUT /devices/{deviceId}/activity`. The hub remembers it for two and a half minutes, in memory only. During that time everything that the computer shows, too, reaches the phones without a sound: mirrored notifications, notes, files, agents that finished and commands that ended. The feature marks such a message with `OnComputers`. A request of an agent, a job, a device alert, a broadcast and a problem always ring, and so does what comes from that computer itself, such as a note that was written there. Its own notifications are the exception, because it shows them already (`AlreadyShownOn`), also when several are summed up. The setting `quietWhileInUse` switches it off.
- **Android channels:** the app chooses one by the category of the message: `approvals`, `agents`, `at-work`, `notes`, `files`, `jobs`, `devices`, `mirrored`, `problems`, `ring`, and `default` for a category that it does not know. What the hub sends as `quiet`, and a mirrored message that is late, goes to `quiet` without a sound. The app creates them, so the owner can silence one kind or let one through Do Not Disturb. Android uses the default channel from the app's manifest when a channel is missing.
- **Each target has its own line.** A slow device or server does not hold up another. A line has two parts: a message that gives way, such as a mirrored notification, goes after all others. At most 128 of them wait, and a newer one pushes the oldest out. 256 other messages always have room beside them.
- **A message has a key** that names its subject, such as `catch-up:<device id>`. A newer message with the same key replaces the one that waits in the hub, the one that waits at Google and the one on the screen. Without a key it replaces nothing.

## What the services demand

**Google (FCM)**

- When more than 100 messages wait for a phone, Google throws all of them away. So the hub counts what may wait there. The app hears that something was thrown away and asks the hub for it. Without an answer it asks again as soon as a network or Tailscale is back. A token that Google renewed goes to the hub then, too.
- A message may have 4 KB. The hub cuts title and body together to about 3 KB.
- With a key for replacing, Google allows 20 messages and then one every 3 minutes for each phone.
- The Android app gets data and draws the message itself. A message without a text only wakes it, for example to fetch a file.

**Android**

- It refuses new notifications above 50, so the app shows at most 40.
- The app has one channel for each kind of message, so the owner can silence one kind or let one through Do Not Disturb.
- When the summary of a bundle goes, Android takes all of its messages away, too.

**Bark** is the way to an iPhone as long as tsynapse is no app of the App Store. The owner opens the hub in Safari there and pastes the address that Bark shows under **Settings > Push Messages**.

- Taking a message back needs a silent push, which Apple holds back when they are many, and Background App Refresh for Bark. So a message can stay.
- An iPhone that Bark does not know any more is a problem in **Needs attention**.

**ntfy** cannot leave out the device that caused a message. ntfy.sh takes 250 messages a day, so it gets only some of the mirrored notifications, unless `TSYN_NTFY_MIRRORED` says otherwise.

The [settings](../settings.md) name what each service needs. Without any of them messages are only kept for computers, and `POST /broadcasts` answers 503.

## Special messages

- **Agents at work** is one lasting, silent notification with the state of all agents. The hub sends the whole state with a normal priority, so it wakes no phone, and it ends by itself after 20 minutes without news. On Android 16 it asks to be a Live Update.
- **A phone that somebody looks for** rings through a repeating notification on the channel for alarms, so it rings while the phone is silent. It ends after 2 minutes, and a phone that was offline does not ring later.
- **`tsyn tell <command>`** reports the end of a command. Its last line and its text are left out when they look like a secret. Without a hub in the settings the command does not start, so nobody finds that out an hour later.
- **A page for one computer** waits there as a message and opens with one press.

## What computers show

A computer has no push service. `tsyn news` reads the lists of the hub instead: notes, files, notifications, jobs, agents and their requests. **What no list has is announced:** the feature marks such a message with `OnlyPushed`, and the hub keeps it in `GET /announcements` until its end. So a computer that was off for a day does not hear of a device that was away for an hour. Computers show every message without a sound.

## Taking messages back

What was read, answered or deleted on one device leaves the others.

- **A feature names what is over** with `core.Push.Withdraw`. A phone and a computer name what was opened or closed there. A message that vanishes by itself from an empty room was not read.
- **A request of an agent** leaves only when it is answered, runs out or is withdrawn.
- **Computers ask** for what was withdrawn and remember it for 7 days, so this also works after sleep and without Firebase.

What each system lets the desktop app do is in [its README](../../apps/desktop/README.md#taking-messages-away).

## Widgets and bubbles

Both are native, because they have to change while no JavaScript runs.

- **The widgets** show devices, and requests of agents that wait. They read the hub when a push arrives and with the battery report. The time in the header is the time of the data. Nothing can be approved from them, and no command is shown.
- **A bubble** floats a session over other apps. Android draws it and allows an app none at first. Nothing becomes a bubble by itself. A closed one is a notification with a dot and has no socket and no timer. An open one is a small window without React Native, which reads the hub while it is on the screen.
- **An answer goes out once,** from a bubble as from a notification: its text and key are stored before the first attempt.

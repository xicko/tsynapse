# Messages to phones and computers

How a message of the hub reaches the phones and computers, what it looks like there, and how it goes away again.

## How a message goes out

A feature calls `core.Push.Send` and goes on. The message waits in memory, and `push` sends it to every device with an FCM token, to every iPhone that is connected through Bark, and to one ntfy topic.

- **The Android app gets data and draws the message itself.** The data has the title, the body, `category`, `key`, `channel` and the ids of what changed, such as `fileId` or `deviceId`. The app opens the screen for that category. Google keeps up to 100 of these for a phone that is offline.
- **The app sends its token again once a day,** so a hub that went back to older data finds the phone without anybody opening the app.
- **A message can only wake the app.** With `nudge` in the data it has no text, and nothing is shown. The app looks for the files that wait for it. Several of them are one, and it has a high priority, because Android otherwise keeps it until the phone is used.
- **An app says what it can show** when it registers its token: `accepts` is `data` or `notification`. Without it the hub sends a notification that the system draws, as it does for iOS. Google keeps only the newest of those for a phone that is offline.
- **Room at Google:** when more than 100 messages wait for a phone, Google throws all of them away. So the hub leaves at most 50 mirrored notifications there for each phone, 70 with the quiet ones. Any further one is sent with a life of 0 seconds: it arrives now or never.
- **What Google threw away is asked for again.** Google tells the app when it did, also after a month without a connection. The app then reads `GET /devices/{deviceId}/unread-messages`: what this phone got and should still show, because it is not over and was neither read nor taken back. The hub keeps these messages in memory until they end, and answers with at most 40, requests of agents first. A request rings, of the others one does. When the hub started after the last message that arrived, or is an older version, the app says that some messages are missing. When the hub does not answer, the app asks up to 6 times within about 5 minutes and says it only after the last attempt. The sentence goes away when the app asks again later and gets everything.
- **After a restart of the phone or an update of the app, what was shown comes back.** Android takes all messages of the app away then, and says nothing about it. So the app keeps each message that it shows in its own database, until it is opened, swiped away, taken back or over, for at most 7 days and 200 of them. Then it shows them again without a sound, with their old time, their bundle and their buttons. Before that it asks the hub for up to 10 seconds who it is and reads `GET /withdrawn-messages`, so what was read elsewhere meanwhile stays away. Without the hub it shows what it has, and what is over leaves with the next message that takes something back. A phone that the hub no longer lets in, or that uses another hub, forgets them all. A phone that rings because somebody looks for it does not ring again.
- **Copies of one app of one device are a bundle on the phone**, such as "pixel: WhatsApp", from the second message on. Everything else stays outside of it. The hub names the bundle in the message. Android wants a summary for each bundle, which the app draws without a sound. It takes the summary away only when no message is left, because Android then takes all messages of the bundle away, too. A press on the summary opens the list of notifications. The app then takes the messages of the bundle away itself and names each of them to the hub as read. On an iPhone, Bark stacks the copies under the same name.
- **On the phone** at most 40 messages are shown, because Android refuses new ones above 50. The summaries of the bundles count among them. The oldest mirrored ones make room. A mirrored one that was on its way for more than 10 minutes makes no sound, and what has an end, such as a request of an agent, disappears then.
- **What is on the screen makes no message.** The app tells the native part which page is in front and unlocked. A note that arrives while the notes are open counts as read, so it leaves the other devices, too. A request of an agent is left out only where it can be answered. The desktop app does the same with the address of its window.
- **Phones stay quiet while somebody works at a computer.** `tsyn news` looks every 30 seconds when the keyboard or mouse was last used, and while that is less than 2 minutes ago it says so every minute with `PUT /devices/{deviceId}/activity`. The hub remembers it for two and a half minutes, in memory only. During that time everything that the computer shows, too, reaches the phones without a sound: mirrored notifications, notes, files, agents that finished and commands that ended. The feature marks such a message with `OnComputers`. A request of an agent, a job, a device alert, a broadcast and a problem always ring, and so does what comes from that computer itself, such as a note that was written there. Its own notifications are the exception, because it shows them already (`AlreadyShownOn`), also when several are summed up. The setting `quietWhileInUse` switches it off.
- **Android channels:** the app chooses one by the category of the message: `approvals`, `agents`, `at-work`, `notes`, `files`, `jobs`, `devices`, `mirrored`, `problems`, `ring`, and `default` for a category that it does not know. What the hub sends as `quiet`, and a mirrored message that is late, goes to `quiet` without a sound. The app creates them, so the owner can silence one kind or let one through Do Not Disturb. Android uses the default channel from the app's manifest when a channel is missing.
- **Each target has its own line.** A slow device or server does not hold up another. A line has two parts: a message that gives way, such as a mirrored notification, goes after all others. At most 128 of them wait, and a newer one pushes the oldest out. 256 other messages always have room beside them.
- **A message has a key** that names its subject, such as `catch-up:<device id>`. A newer message with the same key replaces the one that waits in the hub, the one that waits at Google and the one on the screen. Without a key it replaces nothing.

  | Subject                                | Key                     | Useful for |
  | -------------------------------------- | ----------------------- | ---------- |
  | a request of an agent                  | `approval:<id>`         | until it ends |
  | the end or the silence of an agent     | `session:<id>`          | 24 hours |
  | what agents did by themselves          | `morning`               | 12 hours |
  | a health change                        | `job:<id>`              | 24 hours |
  | a reminder or a day count              | `job:<id>`              | 12 hours |
  | a device that came or went             | `device:<id>`, `devices` for several at once | 1 hour |
  | a security event                       | `security:<kind>:<device ids>`, for an unknown login with its address, `security` for several at once | 3 days |
  | a note                                 | `note:<id>`             | 24 hours |
  | new files of a device                  | `files:<device id>`     | 24 hours |
  | files that a device has not taken      | `expiring:<device id>`  | until they are deleted, a day |
  | files that no device took in time      | `undelivered:<device id>` | 7 days |
  | a mirrored notification                | `notification:<id>`     | 4 hours |
  | a problem of the hub                   | `problem:<kind>:<subject>`, `problems` for several at once | 3 days |
  | a computer that asks for permission    | `question:<device id>`  | 24 hours |
  | who allowed a computer something       | `trust:<capability>:<device id>` | 24 hours |
  | a summary of late notifications        | `catch-up:<device id>`  | 24 hours |
  | a phone that somebody looks for        | `ring:<device id>`      | 2 minutes |

- **A message has an end.** The hub drops it when it is over, and tells FCM how many seconds are left. Without `ExpiresAt` it is 24 hours, and never later than `EndsAt`, the time when the message has to leave the screen.
- **The token is read again before every attempt.** A renewed token gets the messages that were waiting for the old one. A device that deleted its token or left the tailnet gets none of them. When FCM answers `UNREGISTERED`, the hub deletes the token.
- **Retries:** after a 429, a 5xx or a broken connection the whole line waits, first 10 seconds and then twice as long each time, up to 5 minutes. A longer `Retry-After` counts, up to an hour, and FCM gets a minute after a 429 without one. So one message tests a server that is away, and an outage costs none. A new message that does not give way is tried at once, unless the server named a time. A message that causes four errors of its own (500) goes to the end of the line. What is refused, over or without room is logged without its text.
- **The run of a job says where its message went.** A message with a `Reference` is followed: `push` tells `jobs` for each device that it waits, that the service took it, or that it was dropped, because it was refused or over, a newer one took its place, or it was read elsewhere first. The run keeps it in `deliveries`, also over a restart, and the page of the job says "Sent to 2 devices · Waits for Pixel". Nobody can say whether a phone that is off has shown it. What still waits after 24 hours, such as after a crash, counts as dropped.
- **Files ring once.** The first one of a device is told at once. What follows is counted until nothing came for 5 seconds, at most for a minute, and told without a sound in the same message, such as "200 new files from pixel". After 10 minutes without a file the next one rings again.
- **On shutdown** the hub takes messages for one more second, because features send what they gathered, and then sends what is queued, for at most 10 seconds in all. What could not be delivered by then is written to `push_kept` and tried again after the start, with the end it had. Mirrored notifications are not, because the list has them. While the hub runs, messages wait in memory only.
- **ntfy** cannot leave out the device that caused a message, because a topic does not say who listens. It gets the key as `sequence_id`, so its apps replace the older message too. ntfy.sh takes 250 messages a day, so of the mirrored notifications 20 at once and one more every 10 minutes go there. `TSYN_NTFY_MIRRORED` changes that to `all` or `none`.
- **Bark is the way to an iPhone** as long as tsynapse is no app of the App Store. The owner opens the hub in Safari on the iPhone and pastes the address that [Bark](https://github.com/Finb/Bark) shows under **Settings > Push Messages**. Tailscale says which device that is. The hub splits the address into the server and the key, also with a path before the key and with the text of an example behind it.
  - An urgent message is `timeSensitive`, a usual one `active` and a quiet one `passive`. Nothing is `critical`, because that rings in silent mode.
  - The key of a message, shortened as for ntfy, is its `id`, so a newer one replaces it and an answer deletes it. A delete is a silent push for each message. Apple holds those back when they are many, and Bark needs Background App Refresh for them, so a message can stay.
  - After a restart the hub no longer knows what an iPhone shows. It then deletes there what is taken back without knowing, but not copies of notifications that the iPhone does not get.
  - Copies of the notifications of other devices are off for each iPhone, with a switch.
  - The Bark server answers 400 for a key that it does not know, and 500 with the reason of Apple. An iPhone that is no longer known keeps its address, shows it on that page, and is a problem in **Needs attention**. A message that Apple finds too large is not tried again.
- Title and body together are cut to about 3 KB, because FCM refuses messages over 4 KB. For Bark, `<`, `>` and `&` count six bytes each, as its server writes them.

| Setting                            | What                                                 |
| ---------------------------------- | ---------------------------------------------------- |
| `TSYN_FCM_CREDENTIALS_FILE`        | the service account key file of the Firebase project |
| `TSYN_CREDENTIALS_DIR`             | the folder where the hub looks for that key file itself. The image sets it |
| `TSYN_NTFY_URL`, `TSYN_NTFY_TOPIC` | the ntfy server and topic, both or neither           |
| `TSYN_NTFY_TOKEN`                  | an ntfy access token, when the topic needs one       |
| `TSYN_NTFY_MIRRORED`               | mirrored notifications for ntfy: `some`, `all`, `none` |

With none of these set and no iPhone connected through Bark, messages are only kept for computers, and `POST /broadcasts` answers 503.

### Agents at work

One lasting, silent notification on Android tells how many agents work, which one waits for the owner, for what and since when, and how many of their tasks are done. It is there only while an agent works.

- **The hub sends the whole state** with `core.Push.ShowWork`, as a data message without a text. The phone writes the text and draws it (`atwork` in the native module). The number of agents is in `atWork`, and 0 takes the notification away.
- **It wakes no phone.** The message has a normal priority, so a phone that sleeps gets it later. Nothing is asked by the phone, and there is no socket.
- **It goes when something visible changed**, 5 seconds later: 3 at once and then one every 2 minutes. When only the number of done tasks changed, there are 2 minutes between two of them. The end always goes. Without a change the state is repeated every 9 minutes (`agents/at_work.go`).
- **After a sleep several can arrive at once.** Android drops changes of a notification that come many in a second, and could drop the last one. So the phone draws at most one in 0.3 seconds.
- **It has no collapse key.** Google allows 20 messages with such a key and then one every 3 minutes for each phone, and taking messages back needs those. It is useful for 20 minutes only, so few of them wait at Google.
- **It never outlives the hub.** Each message says how long it holds, 20 minutes from the time it was sent, and Android then takes the notification away, also when the app does not run. A computer that is away for 5 minutes no longer counts, and neither does an agent that waits for a usage limit. A question to nobody in particular never does, because its answer comes within seconds and is told anyway. After a restart the hub sends the state once, also when nobody works.
- **It is no message like the others.** It rings nowhere, goes to no computer, iPhone or ntfy topic, is not kept for later, and nobody takes it back. A request still rings on its own channel.
- **A phone says whether it shows it** with `showsWork` when it registers its token. It says no when the channel `at-work` or all notifications are off, and then the hub sends nothing. An app that does not know it gets nothing.
- **Hide, or a swipe, puts it away** until work starts again after nobody worked. The hub names the start in `begun`. After a restart it does not know the start and says `goesOn`, and what was put away stays away. Before Android 14 a lasting notification cannot be swiped away, so all have the button.
- **On Android 16 and newer it asks to be a Live Update**, with "3/7" or "Waits" in the status bar, and the bar has a part for each task, up to ten. The first release of Android 16 does not know that request and shows it like any lasting notification. Before Android 16 there is a usual bar, but not while an agent waits, because Android then leaves out the text that says which one.

### A phone that somebody looks for

`POST /devices/{deviceId}/ring` lets an Android phone ring at alarm volume, or with `silently` lets the light of its camera blink. It is one more urgent message, to one device.

- **Android rings, not the app.** The notification has the channel `ring` with the usual alarm sound, counts as an alarm and repeats its sound until it is gone. So it rings while the phone is silent and while Do Not Disturb lets alarms through, and no service has to keep running. The volume is the one that the owner set for alarms.
- **It ends** with "Stop" on the phone, also on the locked screen, when somebody opens the list of notifications there, with `DELETE /devices/{deviceId}/ring`, or after 2 minutes. A phone that was offline for that long does not ring later.
- **For the light a worker of WorkManager** (`BlinkWorker`) turns the lamp on and off as long as the notification is there. A phone without a lamp shows only the notification, without a sound.
- **An app that does not know it** shows a usual urgent message with the same text. A device without the Android app gets a 409.

### Commands that end

`tsyn tell <command>` (`node/tell`) runs a command and reports its end with `POST /finished-commands`. The hub writes the message, so all of them read the same and carry the name of the computer.

- **The command runs in a terminal of its own** (`node/running`) when `tsyn` runs in one. So colours, progress and questions work, and the last line can still be read. In a pipe or a script it gets pipes. On Windows it keeps the terminal of `tsyn`, and the message then has no last line.
- **Nothing is sent** when the command was interrupted or did not start. Without a hub in the settings it does not start at all, so nobody finds that out an hour later.
- **A hub that does not answer** is asked again for 2 minutes with the same `Idempotency-Key`. A second message with it replaces the first.
- **What looks like a secret** (`secrecy`) stays on the computer: the last line is left out, and of the command only its name is told.

### What computers show

A computer has no push service. `tsyn news` reads the lists of the hub instead, so it shows notes, files, mirrored notifications, jobs, agents and their requests from where they are.

**What no list has is announced.** A feature marks such a message with `OnlyPushed`: a device that came or went, a problem of the hub, a broadcast, a computer that asks for permission, an agent that is silent, the morning, files that nobody takes, a command that ended. `push` keeps it in `push_announced` until its end, publishes `message.announced`, and lists it in `GET /announcements`, without what the asking device caused itself. A newer message with the same key replaces it. So a computer that was off for a day does not hear of a device that was away for an hour. The settings and the muted problems count before a message is sent, so they count for computers, too. Computers show every message without a sound.

**Requests of agents, and the first 10 other messages, stand alone.** Of what is left, each kind makes one message that quotes the first 5 and opens their page, such as "7 more notes".

**A page is offered on one computer.** The share sheet of the phone and the menu of a note send a link with `POST /devices/{deviceId}/opened-pages`. The hub announces it for that computer only (`only_device`), with the address as the text, and neither phones nor ntfy get it. A press on the message opens the address in the browser there. A computer that is off finds the message for a day. The hub notes in `push_computers`, at most once a day, which computer read its announcements, and `GET /message-computers` lists those of the last 90 days. So a server without the desktop app is not offered.

### Taking messages back

What was read, answered or deleted on one device leaves the others.

- **A feature names what is over** with `core.Push.Withdraw`: a request that was answered, a note that was deleted, a problem that is gone. A phone names what was opened or swiped away with `POST /devices/{deviceId}/read-messages`. A request of an agent only leaves when it is answered, runs out or is withdrawn, and the hub refuses to take it back because somebody read it.
- **Phones** get the keys in a data message without a text. The hub remembers for 7 days, in memory, which phone got which key, and gathers withdrawals, so a phone hears of up to 60 keys at once.
- **Computers** ask. The hub keeps each key with a new id in `push_withdrawn` for 7 days, publishes `message.withdrawn`, and lists them in `GET /withdrawn-messages`. A computer that slept reads on from the last id it knows. This also works on a hub without Firebase.
- **One message can show several items.** A chat is one message on a phone and one for each line on a computer. The feature names the items in `Shows`. When the phone message is read, the computers hear of every item, and when the last item is read or deleted, the phone message leaves, too. The hub knows this in memory only, so after a restart the lines of an older chat leave one by one.
- **Computers tell, too.** The desktop app passes a click and a closed message to `tsyn news` as a line on its input, and that names the items to the hub with the same route. A closed message counts only while somebody used the computer in the last 2 minutes, because a message that vanishes from an empty room was not read. The same goes for a message that is left out because its page is in front. If the hub is away, the program tries again every 30 seconds.
- **Pages tell, too.** An agent session that rests and was read to its end takes its message back everywhere. The page of notes names the new notes that it shows, in a browser only while somebody uses the page.
- **A deleted or expired file** leaves with its message. A message about several files stays until the last of them is gone, and one about more than 500 stays until it is read.
- **A withdrawal without its message does nothing.** `tsyn news` remembers what was withdrawn for as long as the hub does, so a note that was read while the computer was off is not shown when it is back.
- **A notification that was dismissed on its phone** leaves the computers with `dismissedAt` in the list, so this works with an older hub, too.

What each system lets the desktop app do is in [its README](../../apps/desktop/README.md#taking-messages-away).

## Home screen widgets

The Android app has two: the other devices with their state and battery, and the requests of agents that wait for an answer. They are native, in `widgets/` of `modules/tsynapse-native`, because they have to change while no JavaScript runs.

- **They read the hub** when a push arrives, with the battery report every 15 minutes, when the app goes to the background, after a tap on their button, and when a request expires. A list is read only if its widget is on the home screen.
- **A battery that is held at a limit** has a plug beside its level, one that charges a flash.
- **The time in the header is the time of the data.** When the hub cannot be reached, the last list stays and a line says so.
- **Only what they show is stored:** no command of an agent and no reason. The tool and the time that is left are shown, so nobody reads a command over a shoulder.
- **A tap opens the device or the request** the same way as a tap on a push, with the same checks of the ids.
- **The layout follows the exact size.** Rows that do not fit become "4 more", and the smallest size keeps the header.

## Bubbles of agent sessions

On Android 11 and newer a session can float over other apps, with **Open as bubble** in its menu. Android draws the bubble and its window. The app needs no permission to draw over others and no service of its own. The code is in `bubble/` of `modules/tsynapse-native`.

- **Nothing becomes a bubble by itself.** At most 4 sessions are bubbles, and a fifth takes the place of the one that was not used for the longest time. A bubble that the owner drags away is closed: its shortcut goes, and later messages are ordinary notifications again.
- **When Android does not allow bubbles,** the app says so and opens the right page of its settings. Android allows an app none at first. When the owner comes back with the permission, the bubble opens. With root the app sets it at the press.
- **A closed bubble is a notification** with an icon and a dot. There is no socket, no timer and no JavaScript. It changes when a push message about the session arrives, which then replaces the ordinary notification and keeps its channel. When the message was read or answered elsewhere, the dot goes. A request that expires leaves with one job of WorkManager.
- **When the owner allows only chosen conversations,** Android ties the permission to the channel `agents`. A request then also comes as an ordinary notification on `approvals`, so it rings as the owner set it.
- **An open bubble is a small native window** (`BubbleActivity`) made of the views of Android, without React Native. It shows the last 12 messages, the requests that wait and a field for an answer. What the agent did in between is only in the app.
- **It reads the hub while it is on the screen:** the session every 3 seconds while the agent works and every 15 seconds otherwise, events only when there are new ones, and requests only while the session waits. A push message makes it read at once. When it closes, every read is cancelled.
- **An answer goes out once.** The text gets an `Idempotency-Key`, and both are stored before the first attempt. What is typed is written to the disk in the background, in the same order, so typing never waits for it. The key stays until the text changes, so "Send" after a lost connection cannot say it twice. The sending does not end with the bubble. What is typed is stored on the phone for up to 30 days.
- **Without a bubble** the notification about the end of a session has a field for an answer, from Android 12 on. It works in the same way.
- **When a session is deleted or archived,** its bubble and its shortcut go: at once on the phone that did it, and on another one with the message that takes the notification back, when the bubble is opened, or when the app comes to the front, at most every 10 minutes.

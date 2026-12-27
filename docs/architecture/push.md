# Messages to phones and computers

How a message of the hub reaches phones and computers, and how it goes away again. The reasons are in [push.md](../decisions/push.md) of the decisions.

## How a message goes out

A feature calls `core.Push.Send` and goes on. `push` sends the message to every Android device with a token, to every iPhone that is connected through Bark, and to one ntfy topic. Computers [read it themselves](#what-computers-show).

- **A message has a key** that names its subject, such as `note:<id>`. A newer one with the same key takes its place: in the hub, on its way and on the screen.
- **A message has an end.** After that nobody gets it any more.
- **A message is said once and read in the language of its device.** The sender writes `wording.Say("New file from %s", name)`, and the text holds itself in every language of the hub. The language is picked when the message leaves for a device, and when a computer reads its list. ntfy has no device and gets English. Names and what people, agents or commands wrote go in with `wording.AsIs` or as a value, and stay as they are.
- **It waits in memory.** Only what is left when the hub stops is stored until the next start. A slow device or server holds up no other one.
- **Mirrored notifications give way** to everything else.
- **Phones stay quiet while somebody works at a computer** that shows the same. A request of an agent, a job, an alert and a problem always ring.
- **With "Ring where I am", the other phones stay quiet** while one phone that is in use shows the same. It is off at first and asks for nothing: when no phone says that it is in use, all of them ring. Urgent messages ring everywhere.
- **What is on the screen makes no message.** That is its list or its own page, never the page of another session, device or chat. The hub, the app, Android and the desktop app test this with [the same examples](../../server/internal/push/testdata/pages.json).
- **A chat is a group of its own.** A message says with `chatWith` whose chat it is, and without it, it is to everyone. A press opens that chat. "Reply" goes back there, and its field says to whom.
- **After a restart of the phone or an update of the app, what was shown comes back,** without a sound and with its old time. Android takes all messages away then and says nothing. The app first asks the hub what was read elsewhere meanwhile, and waits 10 seconds at most. Without the hub it shows what it has.
- **Before the first unlock one line says that something waits,** without a number, a name or an app. It needs Android 9. The messages themselves stay at Google until then: for what arrives after the restart the hub sends only that word, to Android phones that are offline. It rings once, and only for a message with a sound. The line goes when the real messages are back.
- **A problem and a security event fit on a lock screen:** the title says what happened in at most 50 letters, the text says what to do in at most 140. Their pages in the app have the rest.
- **A text is never logged,** also not when it was refused.

## What the services demand

**Google (FCM)**

- When more than 100 messages wait for a phone, Google throws all of them away. So the hub counts what may wait there. The app hears that something was thrown away and asks the hub for it. Without an answer it asks again as soon as a network or Tailscale is back. A token that Google renewed goes to the hub then, too.
- A message may have 4 KB. The hub cuts title and body together to about 3 KB.
- With a key for replacing, Google allows 20 messages and then one every 3 minutes for each phone.
- The Android app gets data and draws the message itself. A message without a text only wakes it, for example to fetch a file.
- **Each message for the Android app has a seal,** and the app shows no text without it. It makes a key of 32 random bytes and gives it to the hub together with its push address. The seal is an HMAC-SHA256 over all fields. When it does not fit, the app shows nothing, asks the hub what is unread and gives it the key again, so a hub with an older backup does not stay unheard.
- One about a [copied text](clipboard.md#arriving-on-android) goes out with a normal priority, at most once a second, and lives for 10 minutes. At most 10 of them wait at Google.

**Android**

- It refuses new notifications above 50, so the app shows at most 40.
- The app has one channel for each kind of message, so the owner can silence one kind or let one through Do Not Disturb.
- When the summary of a bundle goes, Android takes all of its messages away, too.

**Bark** is the way to an iPhone as long as tsynapse is no app of the App Store. The owner opens the hub in Safari there and pastes the address that Bark shows under **Settings > Messages > Push messages**.

- Taking a message back needs a silent push, which Apple holds back when they are many, and Background App Refresh for Bark. So a message can stay.
- An iPhone that Bark does not know any more is a problem in **Needs attention**.

**ntfy** cannot leave out the device that caused a message. ntfy.sh takes 250 messages a day, so it gets only some of the mirrored notifications, unless `TSYN_NTFY_MIRRORED` says otherwise.

The [settings](../settings.md) name what each service needs. Without any of them messages are only kept for computers, and `POST /broadcasts` answers 503.

## Special messages

- **Agents at work** is one lasting, silent notification with the state of all agents. The hub sends the whole state with a normal priority, so it wakes no phone, and it ends by itself after 20 minutes without news. On Android 16 it asks to be a Live Update.
- **A phone that somebody looks for** rings through a repeating notification on the channel for alarms, so it rings while the phone is silent. It ends after 2 minutes, and a phone that was offline does not ring later.
- **`tsyn tell <command>`** reports the end of a command. Its last line and its text are left out when they look like a secret. Without a hub in the settings the command does not start, so nobody finds that out an hour later.
- **That the hub is away** comes from [another computer](operation.md#when-the-hub-itself-is-away), without a seal and without a text. The app takes it only when it is exactly the field `hubAway`, and then looks for the hub itself.
- **A page for one computer** waits there as a message and opens with one press.

## What computers show

A computer has no push service. `tsyn news` reads the lists of the hub instead: notes, files, notifications, jobs, agents and their requests. **What no list has is announced:** the feature marks such a message with `OnlyPushed`, and the hub keeps it in `GET /announcements` until its end. So a computer that was off for a day does not hear of a device that was away for an hour. A test finds a message without a way to a computer. Computers show every message without a sound. It writes in the language that the app told the hub for this computer, and asks for it once a minute at most.

**It asks only after an event, and only for what is new.** Along with the question for the notifications goes `known`, which stands for what it has of the page. The hub answers with the order of the page and with what is new or changed. The names of the devices are asked for again after one of them changed.

**After a break** a computer goes on where it stopped. It keeps the last id of each list and the last state of each agent and health check, no text. What came in the last week is told, and many from one source become one message. An agent that ended in the meantime counts too, also one that began while the computer was off, or that rested before and rests again after another task. One that somebody read on another device does not, and neither does one that goes on by itself after a restart.

## Taking messages back

What was read, answered or deleted on one device leaves the others.

- **A feature names what is over** with `core.Push.Withdraw`. A phone and a computer name what was opened or closed there. A message that vanishes by itself from an empty room was not read.
- **A request of an agent** leaves only when it is answered, runs out or is withdrawn.
- **A message to one device says that it arrived** as soon as it is shown there, also when nobody opens it. While the hub is away, the phone or the computer says it later.
- **Computers ask** for what was withdrawn and remember it for 7 days, so this also works after sleep and without Firebase.

What each system lets the desktop app do is in [its README](../../apps/desktop/README.md#taking-messages-away).

## Widgets and bubbles

Both are native, because they have to change while no JavaScript runs.

- **The widgets** show devices, requests of agents that wait, and saved commands that a press runs. They read the hub when a push arrives, with the battery report, and every 15 seconds in the first two minutes of a command. The time in the header is the time of the data. Nothing can be approved from them, and no command of an agent is shown. A device stands there beside its animal, and so does the message that one is online or offline. The hub sends only the name of the animal. Its picture is the one that the app has already.
- **A bubble** floats a session over other apps. Android draws it and allows an app none at first. Nothing becomes a bubble by itself. A closed one is a notification with a dot and has no socket and no timer. An open one is a small window without React Native, which reads the hub while it is on the screen.
- **An answer goes out once,** from a bubble as from a notification: its text and key are stored before the first attempt. When one from a notification was not sent, the notification offers to send it again. Once that is gone, the app puts the text into the message field, with its key, so that the hub takes it only once. An answer that was tried already waits until that field is empty.

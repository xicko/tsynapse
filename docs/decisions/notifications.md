# Notifications of devices

What would lose a message, send it twice, or show a private text to somebody else when somebody changed it by mistake. How it all works is in [notifications.md](../architecture/notifications.md) of the architecture.

## From a device to the hub

| Decision | Why |
| --- | --- |
| A phone deletes the notifications that wait for the hub when it gets a new address, unless the hub named it or the owner says that it is the same hub | Text for one hub must not reach another |
| A phone does not mirror tsynapse, ntfy and the older app tsync, and the hub refuses a notification that repeats one of its own pushes | Two phones would send each other the same message forever. A browser or a linked phone shows our pushes too, and only the hub knows them all |
| A repeated notification is known by its number in the queue of the device, and each start of a node has a new queue id. For older apps a fingerprint and the time on the device decide | A time of arrival drops real ones when a phone sends hours of them at once. A counter on the disk could use a number twice after a crash, and the hub would throw a new one away |
| The batch route takes fields that it does not know | A phone would delete a notification when an older hub refuses a new field with 422 |
| The id of a mirrored notification is made from the time at which it was shown | Older apps compare ids to sort the list |
| Notifications of a computer go to a file only when the hub is away for more than 5 seconds or the node stops | While the link works, no private text reaches the disk |
| The node reads the session bus over its own small connection, about 150 lines | The monitor of godbus (5.2) can crash the node when it closes while a message arrives, and accepts open files that nobody closes |
| On Windows the desktop app reads the notifications every 5 seconds, and the switch turns on only after it saw one | The event for a new one fails in an app without a package. Some computers say yes and then show an empty list forever |
| The desktop app hands nothing to an installed node on Windows, and sends its notifications over REST | A pipe or a port into the node would be a door for every program of the user |
| The route for the one-time codes of an iPhone throws away what holds no code | The automation on the iPhone sees every message |

## Answers from another device

| Decision | Why |
| --- | --- |
| An answer waits in the memory of the hub for 20 seconds, and the phone fetches it after a nudge | A queue in the database would send a private text hours later, into a chat that has continued. In the nudge it would go through Google |
| The hub writes down the key of an answer before the phone gets it, and knows it for a day, without the text and without a fingerprint of it | The app offers to send it again when the connection broke, and a restart may not send it twice. "Yes" is easy to guess from a fingerprint |
| Before the phone sends an answer, it compares the name of the chat with the one that was answered | Some apps show all chats in one notification, so the entry can belong to somebody else a second later |
| A button counts as harmless only when its app marks it so for Android. The app asks before any other one | The title is in the language of the phone and says nothing for sure |

## Summaries

| Decision | Why |
| --- | --- |
| Only an account with a usage limit sums up notifications, never one with an API key | Each summary would cost money |
| Codex is asked only in a thread that confirms `isolatedDynamicTools` (from 0.179.0 on) | Without it Codex offers a shell and starts the MCP servers of the owner, also in a read-only sandbox. Older versions ignore the field |
| An app that Google Play does not list, or that was not looked up yet, is left out until the owner allows it | A bank is known by its category and publisher there. The name alone misses one |

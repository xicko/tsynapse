# Push messages

What would lose a message, wake the phone for nothing, or tell somebody else what it says when somebody changed it by mistake. How it all works is in [push.md](../architecture/push.md) of the architecture.

## Who may send, and what others learn

| Decision | Why |
| --- | --- |
| The app takes only messages with a seal that the hub made with a key of this phone | Google does not say who sent a message. Whoever had the key of Firebase could show a request of an agent. A signature would need Ed25519, which Android has only since version 13 |
| The push token is replaced when the address of the hub changes | The old hub still knows the old one and could keep sending |
| Push messages wait in memory. Only when the hub stops, what could not be delivered is stored until the next start, without mirrored notifications | A table for every message would keep private text for longer |
| The computer that tells the phones that the hub is away gets access to Google for an hour, not the key. Its message has no text, and the phone looks for the hub before it says anything | The key is good for years. Whoever has the access can then write nothing on a phone |
| A link that is sent to a computer waits in a message there and opens with a press | Otherwise every device of the tailnet, and every program on one, could put a page in front of the owner |

## What Google and Android do

| Decision | Why |
| --- | --- |
| The Android app gets data messages and draws them itself | Google keeps only the newest notification for a phone that is offline, so a request of an agent disappeared behind a chat message |
| Of mirrored notifications only 50 may wait at Google. What is above goes as "now or never" | Above 100 Google throws everything away, also requests and alarms |
| What was answered or deleted is taken away with one quiet message that names the newest 60, at most 10 at once and then one every 4 minutes | Google slows down more than 20 at once for a phone that sleeps, and more than 60 do not fit into a message |
| The state of the agents at work goes with a normal priority | Google holds back an app that wakes the phone and shows nothing new |
| The summary of a bundle does not leave automatically after a press | Android takes all messages of the bundle away without their delete intents, and the other devices would keep them (seen in Android 16) |
| What works before the first unlock runs in a separate process and says only that something waits | The rest of the app needs storage that is still locked, and would stop at every start. A real message would have to be stored where it can be read without the PIN |
| The agent is not marked as a bot in the shortcut of its bubble | Android then shows no bubble, and says nothing about it (seen in Android 17) |
| ntfy gets only some of the mirrored notifications, and nothing is deleted there | ntfy.sh allows 250 messages a day and counts each deletion. A lively chat used that up, and the requests of agents were silent |

## Computers and words

| Decision | Why |
| --- | --- |
| A message that is opened or swiped away leaves the other devices, but a request of an agent stays until it is answered. One that vanishes on a computer by itself counts as unread | A swipe on the wrong phone must not hide a request that an agent waits for. macOS and Linux do not say why a message disappeared |
| `tsyn news` unpacks 16 MB at most | A small packed answer can be a huge one unpacked |
| The desktop app takes messages away with the old notification center of macOS and its own toast on Windows | `notify-rust` (4.19) can close a message only on Linux. On a Mac it also asks twice a second whether a message is still there, as long as one waits (mac-notification-sys#100), so `center.rs` sends them itself and asks every 10 seconds. The new center of macOS wants a signature that stays the same, and the app is signed ad hoc |
| The hub fills values into a translated text with `fmt`, not with `x/text/message` | That one groups digits, so port 5555 became 5,555 |
| An English answer of the hub or a node is translated when it leaves, only for a caller that sends `Accept-Language`, and only in fields with `translate:"yes"` | Nodes of other versions send only English, and it is stored for months. What a person, an agent or a command wrote must stay as it is |

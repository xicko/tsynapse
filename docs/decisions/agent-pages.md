# The pages of agents

What would lose words, send something away or let a text act when somebody changed it by mistake.

## What an agent writes

| Decision | Why |
| --- | --- |
| A picture in an answer is a link, and every link asks with its full address before it opens. Only `localhost` opens at once, when its text names no other address | A picture is a request to a server that the text chose, and tells it that somebody read the answer. The text of a link can name any other address |
| The answer is read by a Markdown parser of our own, about 1,200 lines | It takes half a text several times a second. `marked` and `markdown-it` read the whole text each time, do not say which part can still change, and would need HTML, references and entities turned off. Ours has tests with hostile text |
| A page of an agent is shown with `react-native-webview`, not in an Expo DOM component | A DOM component runs a page of the app. Here the headers of the hub are the lock, so the view has to load an address of the hub |
| A text that a page offers begins with a line that names the page | It can then not begin with `/` or `!`, which are commands for an agent |
| What is shared to an agent is a draft, never a sent message | Another app wrote the text, and an agent acts on it |

## The page

| Decision | Why |
| --- | --- |
| No name of a session is written by a model | It would cost tokens of the owner's subscription for every session |
| While an agent works, the app tells at most every 10 seconds how far it was read | Each message to the hub makes the lists of all other devices load again |
| In a browser, a file that was not uploaded before the page was closed is lost | Copies in IndexedDB would leave pictures on a shared computer |
| A hidden side counts as a page that is not in front, and is not in an `Activity` of React | `Activity` ends the effects of what it hides, and Tamagui (1.127) forgets the theme with them. The page broke when it was shown again |

## Spoken messages

| Decision | Why |
| --- | --- |
| Speech is recognized only on the phone (`requiresOnDeviceRecognition`), from Android 13 on | The usual recognizer may send the sound away. Before Android 13 one on the phone takes no file |
| The text comes from the recorded file. The live words are only shown | A live session cannot be finished: on Android 17 it ended within 35 ms with an error, and the last words never settled |
| Two sessions of the recognizer never overlap, and one counts events only from its own `audiostart` on | `expo-speech-recognition` (58.2) has one session, and its events do not say which one they belong to. A late event would end the recognition of the file |
| A recognition that ends sooner than the sound could be read counts as failed | Some recognizers stop at the first pause, and the library does not tell this from the end. The rest would be lost silently |
| The recording is AAC in ADTS, and ends with 500 ms more and 10 silent frames | An MP4 cannot be read after the app was killed. Without silence at the end the recognizer lost the last word |
| The config plugins of `expo-audio` and `expo-speech-recognition` are not used, and `MODIFY_AUDIO_SETTINGS` is blocked | They would add playback in the background with its services and permissions |
| An answer is read aloud with `TextToSpeech` in our own module, and with `speechSynthesis` in a browser, not with `expo-speech` | It (58.0) does not say whether a voice needs a server or is installed. When it does not find the wanted voice, it speaks with the one that is set, or with the first of the browser. That can be a voice of a server, or an English one for a Mongolian text |
| A screen reader does not announce the live words | TalkBack would speak them into the open microphone, and they would become part of the message |

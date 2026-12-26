# One clipboard

A text that is shared on one device can be taken on every other one. It is off until somebody turns on **Share what I copy** on the page **Copied**, which is the setting `clipboardShared`.

## On the hub and in a terminal

- **The hub keeps the texts in memory only** (`clipboard`), for one day, and for each login at most 200 of them and 4 MiB. The oldest give way. No table, log, event or push message has them. A restart of the hub empties the list, and so does turning the setting off, within a minute at the latest.
- **`POST /clips`** takes a text of up to 100 KB. It refuses one that looks like a secret with the problem `urn:tsynapse:clip-held` and the kind, unless the request says `sensitive`. A sensitive text is forgotten after 10 minutes, no search finds it, and an app hides it and marks it as sensitive when it puts it into a clipboard.
- **`GET /clips/latest`** is what a device reads after the event `clipboard.updated`. The event has no data, because a clipboard belongs to one person.
- **The same text from anybody within a minute is an echo.** The hub answers with the clip that it has and tells nobody. So two devices that both watch their clipboard cannot send a text around for ever. Later it is a new copy, and the older entry goes.
- **`tsyn copy` and `tsyn paste`** do the same in a terminal, also on a computer without a screen. They find the hub like `tsyn send`.

## What looks like a secret

This is decided in `secrecy`, before a text leaves the device. Its words and patterns are in `rules.json`, and `cases.json` says what each text has to be taken for. The rule for one-time codes is the one that keeps such messages out of summaries. A text is held when it is a short number alone, has the shape of a known key, is one word that mixes three of small letters, capitals, digits and signs, looks scrambled, or is a short message that names a password or a code. Addresses, paths, ids and commits are free.

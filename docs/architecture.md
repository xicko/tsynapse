# Architecture

```mermaid
flowchart LR
  phone[Mobile app] -->|REST and events| hub
  desktop[Desktop app] -->|REST and events| hub
  desktop -.->|runs as a sidecar| node1
  node1[tsyn node, laptop] -->|link| hub[tsyn hub]
  node2[tsyn node, server] -->|link| hub
  hub --> postgres[(Postgres)]
  hub -->|who is calling, which devices exist| tailscaled
  hub -->|push| fcm[FCM and ntfy]
```

There is one server program, `tsyn`, with two long-running modes.

- **`tsyn hub`** runs once per tailnet. It owns the database, the API and the event stream.
- **`tsyn node`** runs on every computer that should do something: report its battery, send wake-on-LAN packets, drive ADB, open a terminal or run a coding agent. It dials the hub, so a computer never opens a port.

Phones are not nodes. The mobile app talks to the hub like any other client.

## How a request travels

1. `httpx` names the request, checks the `Host` and `Origin` headers, and asks Tailscale who is calling. There are no accounts, passwords or tokens. See [security.md](security.md).
2. Huma validates the input against the types in the feature's `api.go`. The same types produce `packages/api/openapi.json`, so the document cannot disagree with the code.
3. The feature's service does the work through its own queries, then publishes an event.
4. Clients that hear the event read the changed resource again over REST. See [realtime.md](realtime.md).

## Server packages

| Package | Job |
| --- | --- |
| `hub` | builds every feature, wires them together, runs them |
| `core` | the small interfaces features share, plus paging, errors and `coretest` fakes |
| `httpx` | router, guards, logging |
| `identity` | the caller, from Tailscale |
| `database` | the pool and migrations; `databasetest.New(t)` gives a test its own database |
| `events` | the event catalogue and the socket that delivers it |
| `nodelink` | the protocol between hub and node: calls, streams, cancellation |
| `node` | the node process; one folder per capability under `node/` |
| `settings`, `devices`, `nodes`, … | one feature each |

**Features do not import each other.** When one needs another, the interface lives in `core` and `hub` connects them. That keeps a feature small enough to read in one sitting and lets several people change different features at once.

`settings` is the smallest complete feature. Copy its shape.

## The node link

One WebSocket carries every call in both directions, as JSON frames with an id.

- A **call** is a request and one response.
- A **stream** is a call that also exchanges data frames until either side ends it. Terminals use this.
- Closing a call cancels the handler's context on the other side.
- A reader that falls 256 frames behind loses the stream. A slow reader never blocks the link.

The methods and their types are in `nodelink/methods.go`. A node announces what it can do in `node.hello`, and the hub only sends work to nodes with the matching capability.

## Files

File contents live on the hub's disk under `TSYN_FILES_DIR`; Postgres holds the details. Uploads are resumable: create one, append chunks at the offset the hub reports, and the hub checks the SHA-256 before the file appears.

- **One id, one path.** Content is written to `TSYN_FILES_DIR/<id>` from the first byte and never moves. The row decides whether it is an upload or a file, so completing one is a single update.
- **The row is the truth about progress.** A chunk is flushed to disk before its offset and the state of the hash are saved. After a crash, whatever lies past the saved offset is cut off and sent again.
- **A chunk that breaks off is kept.** The hub saves the bytes that arrived, also when it stops or when nothing arrives for 30 seconds.
- **One chunk at a time.** A second append waits for the first, then hears the right offset. It waits at most 45 seconds, and at most 8 appends wait per upload. The newest goes first, because an older one often belongs to a connection that is already gone.
- **A download ends** when the client takes less than 64 KiB in 30 seconds or when the hub stops. The client asks for the rest with a range.
- **Space is promised when an upload starts.** The hub counts what unfinished uploads still need and keeps 1 GiB free. After an hour without progress an upload loses the promise but keeps its content, and goes on if there is still room.
- **Cleanup** runs at start, then every minute for expired files and every hour for content without a row and rows without content. `TSYN_FILES_DIR/.tsynapse` names the database the directory belongs to. If it does not match, for example because a disk is not mounted, the hub logs an error, removes neither, and answers 503 to new uploads and chunks.
- **After a disk change**, move `.tsynapse` together with the content. If the content is lost for good, delete the files in the app. The hub takes over an empty directory once no file or upload is left.

## Apps

`apps/mobile` is an Expo app. Its web export is also the desktop interface: `apps/desktop` is a Tauri shell that shows it, adds what a browser cannot do, and runs `tsyn node` beside it. The hub can serve the same export through `TSYN_WEB_DIR`.

## Settings

Every setting is an environment variable that starts with `TSYN_`, read once at start by `config`. A wrong value stops the program with a message that names the variable.

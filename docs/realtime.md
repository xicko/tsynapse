# Realtime

One WebSocket at `GET /api/v1/events` pushes changes to clients. It is a layer over the REST API, never a replacement.

## Rules

1. **Optional.** The app works fully with the socket down. An event only updates or invalidates a query that already has a REST source.
2. **Server to client only.** A client changes something over REST, the hub stores it, then the hub publishes. The hub never relays a client's payload.
3. **Published after the write commits.** Never before.
4. **Signals for anything sensitive.** Notification bodies, note text, shell output and agent output are not in event payloads. The event contains IDs and the client fetches.
5. **Every event is in the catalogue.** No undocumented events.
6. **A stream is not an event.** The output of a terminal, the text that an agent is still writing, the screen of a phone and the camera of a computer have separate sockets, `/terminals/{terminalId}/stream`, `/agent-sessions/{sessionId}/live`, `/screens/{screenId}/stream` and `/camera-views/{viewId}/stream`. Only a client with the page open gets them.

## Envelope

```json
{
  "id": "0197…",
  "type": "device.updated",
  "at": "2026-12-22T09:00:00Z",
  "data": { "deviceId": "n123" }
}
```

A client that falls behind is disconnected, and refetches when it reconnects. The first message is always `ready`. Its `hubId` is the one of `GET /me`, so a client can tell whether the same hub answers at another address.

A client may ask for a heartbeat every 5 to 30 seconds with `GET /api/v1/events?heartbeat=5`, to notice sooner that a connection is dead. `heartbeatSeconds` in `ready` is what it gets. A hub that does not send it uses 30.

## What an event costs

Working agents cause dozens of events a minute, and every open window gets all of them. So an event costs as little as it can:

- **A value that is not sensitive goes into the event** when it changes often and nothing else does. The client writes it into its cache.
- **A session that changed is fetched alone,** because agents cause most of the events. The client updates it in the cached lists, and only fetches a list again when the event changes what the list counts. The other events fetch their lists again.
- **Bursts of the most frequent events are merged** (`crowds` in `event-queries.ts`). The first one is handled at once, the ones within the next 2 seconds together.
- **A page that nobody sees fetches nothing.** The web and desktop app only mark queries as stale, and fetch them when the page is visible again. The phone apps close the socket in the background.

`apps/mobile/src/events/requests-of-events.test.tsx` counts the requests that an event causes on the main pages and fails above the limits.

## Catalogue

The data of each event is in `packages/api/src/events.ts`, and the queries that the app refetches are in `apps/mobile/src/events/event-queries.ts`. This table only contains what is not there.

| Type | Published when |
| --- | --- |
| `ready` | the socket opens. It contains `release`, `hubId` and `heartbeatSeconds`. The client refetches active queries, because events before it were not delivered. A page of the hub that is older than `release` reloads itself or offers it |
| `heartbeat` | every 30 seconds on each socket, or as often as its client asked. The client does nothing. It shows that the hub responds |
| `device.updated` | something about one device changes: its settings, battery level, location, network card or details, it goes online or offline, is woken or turned off, or somebody starts or stops using it |
| `devices.synced` | the tailnet sync adds or removes a device, several devices change their location, a place gets a name or becomes home, a node reports other networks, or the list becomes older than 2 minutes or is up to date again |
| `node.updated` | a node connects, disconnects or offers other capabilities than before, its update continues, its approvals change, it is removed, or somebody changes whether it updates automatically |
| `presence.updated` | the owner came home or left, the state became unknown, or the owner carries another phone now |
| `notification.created` | notifications of one device, which the others show, are stored. One event stands for a whole batch and names the last shown. The client requests the first page again, and only gets what is new or changed |
| `notification.deleted` | such a notification is deleted from the list |
| `notification.dismissed` | notifications were opened or removed on that device |
| `note.created` | a message is stored. `recipientId` only when it is for one device |
| `note.deleted` | a message is deleted |
| `note.delivered` | messages for one device arrived there. `noteId` is the newest of them |
| `job.updated` | a job changes, or a run wakes its computer, begins to wait or finishes |
| `settings.updated` | settings change, also which computer watches the hub, the skills and MCP servers of agents, the rules for handing a session to another agent at a usage limit, and the apps of a summary |
| `file.created` | an upload completes and its hash matches, or "Save to Files" created a copy |
| `file.updated` | a device received a file that was sent to it, or says why it cannot |
| `file.deleted` | a file is deleted or expires |
| `file.group.updated` | a group of files for every device is announced although some of its files did not arrive within 10 minutes |
| `file.group.deleted` | a group of files is deleted |
| `file.arrived` | a device has a file in its folder, also one that was sent directly to it; `deviceId` is that device |
| `file.arrivals.cleared` | somebody clears that list |
| `agent.session.updated` | an agent session changes its state, name, position in the list, settings, tasks, model or open requests, or a device read further. If only the context usage, the tokens and the last sequence changed, they are in `numbers`, and the client uses them without a request. Otherwise it fetches that session and puts it into its lists |
| `agent.session.deleted` | an agent session is deleted, by hand or because of its age |
| `agent.event.created` | an agent session records output. One event can stand for several entries, and `sequence` is the last. The client fetches everything after its own last one |
| `agent.helper.updated` | a subagent starts, does something or ends. One event can stand for many changes. The client fetches the subagents that changed after the last `revision` it has |
| `agent.approval.updated` | an approval is requested or decided |
| `agent.accounts.updated` | a computer reported the limits of its agent accounts |
| `agent.limits.updated` | somebody changes how much CPU and memory agents may use |
| `agent.project.updated` | a project gets another name, place in the list, manager or more sessions, or is joined with another one |
| `agent.clones.updated` | a computer begins or ends a clone of a project |
| `agent.todos.updated` | an agent leaves something for the owner or removes it, or it is answered, done, postponed or due again |
| `agent.artifacts.updated` | an agent made a page, a picture or a document, one is reviewed or gets a star, or its session gets another name or is archived |
| `test-phones.updated` | a phone is given to agents for tests or taken from them, or a session begins or ends its use |
| `mock-location.updated` | the mock location of a phone starts, changes, ends or fails, or the phone answers |
| `app-trial.updated` | a phone reports how the new app runs, or somebody releases it to all phones |
| `tags.updated` | an NFC tag is made, changed, deleted or tapped |
| `rules.updated` | a rule is made, changed or deleted, or it ran or was skipped. It has no data, because a rule belongs to one person |
| `backups.updated` | a backup starts or ends, a computer copied one, or when and how backups are made changes |
| `folders.updated` | a synced folder is made, changed or removed, or a computer reports its state |
| `explorer.job.updated` | a job with files on a device begins, moves on or ends, at most once a second. It names the device and the job, never a file |
| `problem.updated` | the hub finds a problem, one changes or is over, or a kind is muted |
| `security.updated` | a security event is recorded or happens again, or somebody chooses how to handle a kind |
| `terminals.updated` | a terminal opens, ends or is closed, or its computer goes offline or online. It has no data, because a terminal belongs to one person |
| `clipboard.updated` | text or a picture is added to the shared clipboard, deleted, pinned or expired. It has no data, because a clipboard belongs to one person |
| `consents.updated` | a computer asks a phone for its yes, or the phone answers. It has no data, because a request belongs to one person |
| `message.announced` | a message was sent that only phones would get, such as a device alert or a problem. `tsyn news` reads it and shows it on its computer |
| `message.withdrawn` | a message was read, answered or deleted somewhere. `tsyn news` removes it from the screen of its computer |

A run of a job that starts has no event, except when it wakes or waits for its computer, and a prompt for an agent, which reports each step. While a run that the app knows is not finished, the app polls every 2 seconds in the first minute and every 30 seconds after that, because a prompt can wait for hours. A run that waits for its computer is not polled.

## Adding an event

Add the constant in `server/internal/events/types.go`, the type and its data in `packages/api/src/events.ts`, publish it after the write, add its queries to `event-queries.ts`, and add a row above, all in one change. Check also whether `tsyn news` needs it (`node/news`). When it can come often, add it to the test that counts requests.

# Realtime

One WebSocket at `GET /api/v1/events` pushes changes to clients. It is a layer over the REST API, never a replacement.

## Rules

1. **Optional.** The app works fully with the socket down. An event only updates or invalidates a query that already has a REST source.
2. **Server to client only.** A client changes something over REST, the hub stores it, then the hub publishes. The hub never relays a client's payload.
3. **Published after the write commits.** Never before.
4. **Signals for anything sensitive.** Notification bodies, note text, shell output and agent output are not in event payloads. The event carries ids and the client fetches.
5. **Every event is in the catalogue.** No undocumented events.
6. **A stream is not an event.** The output of a terminal and the text that an agent is still writing have sockets of their own, `/terminals/{terminalId}/stream` and `/agent-sessions/{sessionId}/live`. Only a client with the page open gets them.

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
- **One thing changed, so one thing is fetched.** The client updates it in the cached lists. It fetches a list again only when the event changes what the list counts.
- **Bursts of events are merged.** The first one is handled at once, the ones within the next 2 seconds together.
- **A page that nobody sees fetches nothing.** The web and desktop app only mark queries as stale, and fetch them when the page is visible again. The phone apps close the socket in the background.

`apps/mobile/src/events/requests-of-events.test.tsx` counts the requests that an event causes on the main pages and fails above the limits.

## Catalogue

| Type                     | Data                         | Published when                                                                                        | Client does                                                         |
| ------------------------ | ---------------------------- | ----------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ready`                  | `release`, `hubId`, `heartbeatSeconds` | the socket opens                                                                                      | refetches active queries, since events before it were not delivered. A page of the hub that is older than `release` loads itself again or offers it |
| `heartbeat`              | none                         | every 30 seconds on each socket, or as often as its client asked                                                                       | nothing. It shows that the hub responds, so the socket stays open        |
| `device.updated`         | `deviceId`                   | a device's config, battery level, online state or location changes, somebody begins or stops using it, or whether it still sends its notifications changes       | refetches that device and the list, and the ADB connections when the phone that it controls connected or disconnected |
| `devices.synced`         | none                         | the tailnet sync adds or removes a device, several devices change their location, a place gets a name or becomes home, a node reports other networks, or the list becomes older than 2 minutes or is up to date again | refetches the list and open devices                                 |
| `node.updated`           | `nodeId`                     | a node connects, disconnects or changes its capabilities                                     | refetches nodes, devices, ADB connections and the agents that nodes offer |
| `presence.updated`       | none                         | the owner came home or left, the state became unknown, or the owner carries another phone now | refetches whether the owner is at home |
| `notification.created`   | `notificationId`, `deviceId` | mirrored notifications are stored; one message stands for a whole batch and names the last shown      | requests the first page again, and gets only what is new or changed |
| `notification.deleted` | `notificationId` | a mirrored notification is deleted from the list | removes it from the cache |
| `notification.dismissed` | `deviceId` | notifications were opened or removed on that device | requests the lists again in the same way, and refetches the open notification |
| `note.created`           | `noteId`, `deviceId`, `recipientId` | a message is stored. `recipientId` only when it is for one device | refetches the first page of the room, or of that chat |
| `note.deleted`           | `noteId`, for a chat also `deviceId`, `recipientId` | a message is deleted | removes it from the cache |
| `note.delivered`         | `noteId`, `deviceId`, `recipientId` | messages for one device arrived there. `noteId` is the newest of them | refetches the first page of that chat |
| `job.updated`            | `jobId`                      | a job changes or a run finishes                                                                       | refetches that job, its runs, the list and the tags                 |
| `settings.updated`       | none                         | settings change                                                                                       | refetches settings                                                  |
| `file.created`           | `fileId`                     | an upload completes and its hash matches                                                              | refetches files                                                     |
| `file.updated`           | `fileId`                     | a computer received a file that was sent to it, or says why it cannot                                     | refetches files and that file                                       |
| `file.deleted`           | `fileId`                     | a file is deleted or expires                                                                          | removes it from the cache                                           |
| `file.group.updated` | `groupId` | a group of files for every device is announced although some of its files did not arrive within 10 minutes | refetches files and that group |
| `file.group.deleted` | `groupId` | a group of files is deleted | removes it from the cache, and refetches files and their disk usage |
| `file.arrived`           | `deviceId`                   | a computer has a file in its folder, also one that was sent directly to it; `deviceId` is that computer   | refetches the list of files that were sent to computers             |
| `file.arrivals.cleared`  | none                         | somebody clears that list                                                                             | refetches it                                                        |
| `agent.session.updated`  | `sessionId`, sometimes `numbers` | an agent session changes its state, name, position in the list, settings, tasks, model or pending items, or a device read further. `numbers` contains the context usage, the tokens, `lastSequence` and `updatedAt`. It is present only when nothing else changed | writes the numbers into its cache, without a request. Without `numbers` it fetches that session and puts it into its lists |
| `agent.session.deleted`  | `sessionId`                  | an agent session is deleted, by hand or because of its age                                            | removes it from the lists                                           |
| `agent.event.created`    | `sessionId`, `sequence`      | an agent session records output; one message can stand for several events, and `sequence` is the last | fetches events after its last sequence                              |
| `agent.helper.updated`   | `sessionId`, `revision`      | a subagent begins, does something or ends; one message can stand for many changes  | fetches the subagents that changed after the last revision it has    |
| `agent.approval.updated` | `approvalId`, `sessionId`    | an approval is requested or decided                                                                   | refetches approvals                                                 |
| `agent.accounts.updated` | none                         | a computer reported the limits of its agent accounts                                                       | refetches the accounts                                              |
| `agent.limits.updated`   | none                         | somebody changes how much CPU and memory agents may use                                                | refetches the limits and the current usage                           |
| `agent.project.updated` | `projectId` | a project gets another name, place in the list, manager or more sessions, or is joined with another one | refetches the projects and the open session |
| `agent.todos.updated` | `sessionId` | an agent leaves something for the owner or removes it, or it is answered, done, postponed or due again | refetches these entries and the projects |
| `agent.artifacts.updated` | `sessionId` | an agent made a page, a picture or a document, one is reviewed or gets a star, or its session gets another name or is archived | refetches the lists of them |
| `test-phones.updated`    | none                         | a phone is given to agents for tests or taken from them, or a session begins or ends its use           | refetches the list of phones for tests                              |
| `app-trial.updated` | none | a phone reports how the new app runs, or somebody releases it to all phones | refetches the trial of the new app |
| `tags.updated`           | none                         | an NFC tag is made, changed, deleted or tapped                                                         | refetches the list of tags                                          |
| `rules.updated`          | none                         | a rule is made, changed or deleted, or it ran or was skipped. It has no data, because a rule belongs to one person | refetches the user's own rules |
| `backups.updated`        | none                         | a backup starts or ends, a computer copied one, or when and how backups are made changes              | refetches the state of the backups                                  |
| `folders.updated`        | none                         | a synced folder is made, changed or removed, or a computer reports its state           | refetches the folders                                               |
| `problem.updated`        | none                         | the hub finds a problem, one changes or is over, or a kind is muted                                   | refetches the problems                                              |
| `security.updated`       | none                         | a security event is recorded or happens again, or somebody chooses how to handle a kind                 | refetches the security events, the choices and what each computer can detect |
| `terminals.updated`      | none                         | a terminal opens, ends or is closed, or its computer goes offline or online. It has no data, because a terminal belongs to one person | refetches the user's own terminals                             |
| `clipboard.updated`      | none                         | a text is added to the shared clipboard, deleted or expired. It has no data, because a clipboard belongs to one person | refetches the clipboard history                               |
| `message.announced`      | none                         | a message that only phones would get was sent, such as a device alert or a problem                     | nothing. `tsyn news` reads it and shows it on its computer |
| `message.withdrawn`      | none                         | a message was read, answered or deleted somewhere                                                      | nothing. `tsyn news` reads which ones and removes them from the screen of its computer |

A run of a job that starts has no event, except a prompt for an agent, which reports each step. While a run that the app knows is not finished, the app polls every 2 seconds in the first minute and every 30 seconds after that, because a prompt can wait for hours.

## Adding an event

Add the constant in `server/internal/events/types.go`, the type and its data in `packages/api/src/events.ts`, publish it after the write, add its queries to `event-queries.ts`, and add a row above, all in one change. Look also whether `tsyn news` wants to hear it (`node/news`). When it can come often, add it to the test that counts requests.

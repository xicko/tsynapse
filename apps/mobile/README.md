# Mobile app

The Expo app for Android and iOS. Its web export is served by the hub and shown by the desktop app.

```bash
pnpm --filter @tsynapse/mobile start    # Metro, for a development build or the browser
pnpm --filter @tsynapse/mobile test
pnpm --filter @tsynapse/mobile build    # the web export in dist/, then a check of it
```

To see the export on a real hub, build it and run the hub with `TSYN_WEB_DIR` set to the full path of `apps/mobile/dist`.

## Where things are

| Path | What |
|---|---|
| `src/app/` | routes only. Each file re-exports a screen |
| `src/features/<name>/` | screens, queries, query keys and sheets of one feature |
| `src/hub/` | the hub address, the check of it, and the session: API client, query cache and socket |
| `src/events/` | the events socket and the map from events to queries |
| `src/queries/` | screens and helpers for loading, empty, error, offline and paged data |
| `src/testing/` | the fake hub, network and app state |
| `packages/ui` | theme, fonts, shared components and toasts |

## Adding a screen

`src/features/nodes` is the example to copy.

1. **Keys** go in `keys.ts`. Every query and `src/events/event-queries.ts` use them, so an event finds the query it refreshes. The compiler and `event-queries.test.ts` fail when an event has no entry.
2. **Queries** take `api` from `useHub()` and go through `unwrap`, with the `signal` passed on. Lists with a cursor use `pagedQueryOptions`.
3. **Lists** use `QueryList`, anything else `QueryView`. They show loading, empty, error, offline and stale data.
4. **Changes** use a mutation. Show the pending value from the mutation instead of writing it into the cache, as `settings-queries.ts` does, so a failure needs no undo. Mark it as busy until the hub answers.
5. **Forms** keep what was typed after a failure and show `fieldErrors(error)` under each `TextField`. A toast is hidden behind an open sheet, so inside a sheet the error goes in the sheet.
6. **Sheets** are added to `src/sheets/app-sheets.tsx`. Ask before anything destructive with `confirm()`: `Alert.alert` does nothing on the web.

## Waiting for the hub

A read fails after 20 seconds and a change after 60. The app cannot know whether a change without an answer was made, so `failureMessage` says that. A call that needs another limit, such as a long command or an upload, passes `fetch: hubFetchWithin(milliseconds)`. The contents of a file are only limited until they start to arrive.

## Testing a screen

```tsx
const hub = installFakeHub();

test('refetches when a computer changes', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  renderWithHub(hub, <NodesScreen />);
  await screen.findByText('Connected');
  await hub.connect();
  hub.answer('get', '/nodes', { items: [{ ...desktop, connected: false }] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
});
```

Answers are typed from the API contract. `hub.connect()` also waits for the refetch that follows a new socket. `hub.fail` sends a problem, `hub.reachable = false` cuts the connection, `hub.requests` lists what was sent, and a route without an answer replies 501 as the hub does.

A screen that navigates needs the routes around it: `openApp(hub, '/devices')` starts the whole app there with a saved hub, and uses fake timers.

`paintedText(background)` lists every text of the rendered tree with its contrast, including fills and opacity around it, as `device-card.test.tsx` shows.

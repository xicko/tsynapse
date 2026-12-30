import type { AgentSearchHit } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';
import { openSearch } from '../testing/open-part';
import { sheetToClose } from '@/testing/sheet-to-close';
import { catchUpSize, earlierSize } from '../sessions/timeline';
import type { TimelineRow } from '../sessions/timeline-rows';

const agents = installFakeAgents();
const { hub } = agents;

const field = () => screen.getByRole('searchbox', { name: 'Search agents' });
const typeSearch = (text: string) => fireEvent.changeText(field(), text);

function answerWith(...items: readonly AgentSearchHit[]) {
  hub.answer('get', '/agent-search', { items });
}

function searches(): readonly (string | undefined)[] {
  return hub.requests
    .filter(({ path }) => path === '/agent-search')
    .map(({ query }) => query['search']);
}

function sequences(): readonly number[] {
  const { data } = screen.getByTestId('timeline').props as { data: readonly TimelineRow[] };
  return data.flatMap((row) => row.events.map(({ sequence }) => sequence));
}

function range(first: number, last: number): readonly number[] {
  return Array.from({ length: last - first + 1 }, (_, index) => first + index);
}

test('asks the hub once typing pauses and shows what was said around the words', async () => {
  const session = agents.session({ title: 'title found' });
  agents.session({ title: 'title other' });
  answerWith({
    session,
    excerpt: {
      sequence: 7,
      kind: 'message',
      before: '…because the ',
      match: 'cart',
      after: ' is empty',
    },
  });
  await agents.open('/agents');
  await screen.findByText('title other');
  await openSearch();
  typeSearch('ca');
  typeSearch(' cart ');
  const found = await screen.findByTestId('agents-list');
  expect(await within(found).findByText('…because the cart is empty')).toBeOnTheScreen();
  expect(searches()).toEqual(['cart']);
  expect(within(found).getByText('cart')).toBeOnTheScreen();
  expect(screen.queryByText('title other')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Clear the search' }));
  expect(await screen.findByText('title other')).toBeOnTheScreen();
});

test('a session found by its name shows where it works as always', async () => {
  const session = agents.session({ title: 'title found', prompt: 'Fix the cart' });
  answerWith({ session });
  await agents.open('/agents?q=found');
  const found = await screen.findByTestId('agents-list');
  expect(await within(found).findByText(/Claude Code/)).toBeOnTheScreen();
});

test('says when nothing was found', async () => {
  answerWith();
  await agents.open('/agents');
  await openSearch();
  typeSearch('nowhere');
  expect(await screen.findByText('No agent found')).toBeOnTheScreen();
});

test('an older hub is told apart from a search without a result', async () => {
  hub.fail('get', '/agent-search', 404, { detail: 'no route for GET /api/v1/agent-search' });
  await agents.open('/agents');
  await openSearch();
  typeSearch('cart');
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});

test('a hit opens the session at what was said, and leads on in both directions', async () => {
  const session = agents.session();
  agents.writeMany(session, 3_000);
  answerWith({
    session,
    excerpt: { sequence: 1_000, kind: 'message', before: '', match: 'event', after: ' 1000' },
  });
  const app = await agents.open('/agents?q=event');
  await screen.findByTestId('agents-list');
  fireEvent.press(await screen.findByRole('button', { name: /^Work on the shop/ }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  await screen.findByText('event 1000');
  expect(sequences()).toEqual(range(1_000, 999 + catchUpSize));

  fireEvent.press(screen.getByRole('button', { name: 'Show earlier' }));
  await waitFor(() => expect(sequences()[0]).toBe(1_000 - earlierSize));

  fireEvent.press(screen.getByRole('button', { name: /new|Latest/ }));
  await waitFor(() => expect(sequences().at(-1)).toBe(3_000));
  expect(screen.queryByRole('button', { name: /new|Latest/ })).toBeNull();
});

test('a hit in the first prompt opens the session at its start', async () => {
  const session = agents.session();
  agents.writeMany(session, 200);
  await agents.open(`/agents/${session.id}?at=0`);
  expect(await screen.findByText('event 1')).toBeOnTheScreen();
  expect(screen.getByText('The start of the session')).toBeOnTheScreen();
  expect(sequences()[0]).toBe(1);
});

test('a place that fits on the screen counts as the end', async () => {
  const session = agents.session();
  agents.writeMany(session, 100);
  await agents.open(`/agents/${session.id}?at=99`);
  await screen.findByText('event 99');
  expect(screen.getByRole('button', { name: 'Latest' })).toBeOnTheScreen();
  const timeline = screen.getByTestId('timeline');
  fireEvent(timeline, 'layout', { nativeEvent: { layout: { height: 600 } } });
  fireEvent(timeline, 'contentSizeChange', 390, 300);
  expect(screen.queryByRole('button', { name: 'Latest' })).toBeNull();
});

const button = (name: string) => screen.getByRole('button', { name });

function chosen(): readonly unknown[] {
  return hub.requests.filter(({ path }) => path === '/agent-search').map(({ query }) => query);
}

test('a filter narrows the search, stands in the address and is taken away above the list', async () => {
  const session = agents.session({ title: 'title found', nodeId: 'laptop' });
  agents.session({ title: 'title other' });
  answerWith({ session });
  const app = await agents.open('/agents');
  await screen.findByText('title other');
  fireEvent.press(button('Filter'));
  fireEvent.press(await screen.findByRole('radio', { name: 'Codex' }));
  fireEvent.press(screen.getByRole('radio', { name: 'laptop' }));
  fireEvent.press(button('Apply'));
  await sheetToClose('Apply');
  expect(await screen.findByText('title found')).toBeOnTheScreen();
  expect(screen.queryByText('title other')).toBeNull();
  expect(chosen().at(-1)).toEqual({ provider: 'codex', nodeId: 'laptop' });
  await waitFor(() =>
    expect(app.getSearchParams()).toMatchObject({ agent: 'codex', computer: 'laptop' }),
  );

  await openSearch();
  typeSearch('cart');
  await waitFor(() =>
    expect(chosen().at(-1)).toEqual({ search: 'cart', provider: 'codex', nodeId: 'laptop' }),
  );
  fireEvent.press(button('Remove filter Codex'));
  await waitFor(() => expect(chosen().at(-1)).toEqual({ search: 'cart', nodeId: 'laptop' }));
  fireEvent.press(button('Remove filter laptop'));
  await waitFor(() => expect(chosen().at(-1)).toEqual({ search: 'cart' }));
  await waitFor(() => expect(app.getSearchParams()['computer']).toBeUndefined());
});

test('an address opens the search with its project and its time', async () => {
  const session = agents.session({ title: 'title found' });
  const project = agents.project(session, [], { name: 'garden' });
  answerWith({ session });
  await agents.open(`/agents?q=cart&inProject=${project.id}&time=2026-12-01/2026-12-03`);
  expect(await screen.findByText('title found')).toBeOnTheScreen();
  expect(chosen()).toEqual([
    {
      search: 'cart',
      projectId: project.id,
      since: new Date('2026-12-01T00:00').toISOString(),
      until: new Date(new Date('2026-12-04T00:00').getTime() - 1).toISOString(),
    },
  ]);
  expect(await screen.findByRole('button', { name: 'Remove filter garden' })).toBeOnTheScreen();
  expect(screen.getAllByRole('button', { name: /^Remove filter/ })).toHaveLength(2);
});

test('says when the filter leaves nothing, and keeps the way back', async () => {
  answerWith();
  await agents.open('/agents?agent=codex');
  expect(await screen.findByText('Nothing here fits the search and the filter.')).toBeOnTheScreen();
  expect(button('Remove filter Codex')).toBeOnTheScreen();
});

test('a hub that does not know the filter is told apart from one that finds nothing', async () => {
  hub.fail('get', '/agent-search', 422, { detail: 'validation failed' });
  await agents.open('/agents?q=cart&agent=codex');
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});

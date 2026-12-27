import { useInfiniteQuery } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { RefreshControl, ScrollView } from 'react-native';
import { Text } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { changeNetwork } from '@/testing/fake-network';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { pagedQueryOptions } from './pages';
import { QueryList } from './query-list';

const hub = installFakeHub();

const note = (id: string) => ({
  id,
  body: `note ${id}`,
  deviceId: 'device-1',
  deviceName: 'desk',
  createdAt: '2026-01-02T03:04:05Z',
});

function NotesList() {
  const { api } = useHub();
  const query = useInfiniteQuery(
    pagedQueryOptions({
      queryKey: ['notes', 'list'],
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/notes', { params: { query: { cursor } }, signal })),
    }),
  );
  return (
    <QueryList
      query={query}
      loading="Loading notes…"
      failed="Could not load notes"
      shape={<Text testID="shape">.</Text>}
      shapes={3}
      empty={{ title: 'No notes yet', message: 'Write one.' }}
      keyOf={({ id }) => id}
      renderItem={({ body }) => <Text>{body}</Text>}
    />
  );
}

const twoPages = ({ query }: FakeRequest) =>
  query['cursor'] === 'next'
    ? { items: [note('c')] }
    : { items: [note('a'), note('b')], nextCursor: 'next' };

const list = () => screen.getByTestId('query-list');

test('loads the next page at the end of the list and then stops', async () => {
  hub.answer('get', '/notes', twoPages);
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  fireEvent(list(), 'endReached');
  fireEvent(list(), 'endReached');
  expect(await screen.findByText('note c')).toBeOnTheScreen();
  fireEvent(list(), 'endReached');
  expect(hub.requests.map(({ query }) => query['cursor'])).toEqual([undefined, 'next']);
});

test('draws rows until the first page is there, and none over the notes', async () => {
  const shapes = () => screen.queryAllByTestId('shape', { includeHiddenElements: true });
  const gate = createGate();
  hub.answer('get', '/notes', async () => {
    await gate.pass();
    return { items: [note('a')] };
  });
  renderWithHub(hub, <NotesList />);
  expect(shapes()).toHaveLength(3);
  gate.open();
  await screen.findByText('note a');
  expect(shapes()).toHaveLength(0);
});

test('one trip to the end loads one page, however often the end is reported', async () => {
  const pages = Array.from({ length: 5 }, createGate);
  hub.answer('get', '/notes', async ({ query }) => {
    const page = Number(query['cursor'] ?? 0);
    await pages[page]?.pass();
    return { items: [note(String(page))], nextCursor: String(page + 1) };
  });
  pages[0]?.open();
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note 0');
  fireEvent(list(), 'endReached');
  await waitFor(() => expect(pages[1]?.wasReached()).toBe(true));
  fireEvent(list(), 'endReached');
  pages[1]?.open();
  await screen.findByText('note 1');
  await hub.untilQuiet();
  expect(hub.countOf('get', '/notes')).toBe(2);
  fireEvent(list(), 'endReached');
  await waitFor(() => expect(pages[2]?.wasReached()).toBe(true));
});

test('a next page that fails keeps the list and waits for the button', async () => {
  hub.answer('get', '/notes', twoPages);
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  hub.fail('get', '/notes', 500);
  fireEvent(list(), 'endReached');
  const button = await screen.findByText('Load more');
  expect(screen.getByText('note a')).toBeOnTheScreen();
  const before = hub.requests.length;
  fireEvent(list(), 'endReached');
  expect(hub.requests).toHaveLength(before);
  hub.answer('get', '/notes', twoPages);
  fireEvent.press(button);
  expect(await screen.findByText('note c')).toBeOnTheScreen();
});

test('an unreachable hub is retried, then explained with a way to try again', async () => {
  jest.useFakeTimers();
  hub.reachable = false;
  renderWithHub(hub, <NotesList />);
  await act(() => jest.advanceTimersByTimeAsync(10_000));
  expect(screen.getByText('The hub cannot be reached')).toBeOnTheScreen();
  expect(hub.countOf('get', '/notes')).toBe(3);
  jest.useRealTimers();
  hub.reachable = true;
  hub.answer('get', '/notes', { items: [note('a')] });
  fireEvent.press(screen.getByText('Retry'));
  expect(await screen.findByText('note a')).toBeOnTheScreen();
});

test('what a page says instead of its data scrolls when large letters make it too high', async () => {
  hub.fail('get', '/notes', 500);
  renderWithHub(hub, <NotesList />);
  await screen.findByRole('button', { name: 'Retry' });
  const page = screen.UNSAFE_getByType(ScrollView);
  expect(within(page).getByRole('button', { name: 'Retry' })).toBeOnTheScreen();
  expect(page.props).toMatchObject({ keyboardShouldPersistTaps: 'handled' });
});

test('a device without a network says so and loads once it is back', async () => {
  changeNetwork('NONE');
  hub.reachable = false;
  renderWithHub(hub, <NotesList />);
  expect(await screen.findByText('You are offline')).toBeOnTheScreen();
  hub.reachable = true;
  hub.answer('get', '/notes', { items: [note('a')] });
  changeNetwork('WIFI');
  expect(await screen.findByText('note a')).toBeOnTheScreen();
});

test('a list on screen says at once that the device went offline', async () => {
  hub.answer('get', '/notes', { items: [note('a')] });
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  changeNetwork('NONE');
  expect(screen.getByText('This device is offline. Showing saved data.')).toBeOnTheScreen();
  expect(screen.getByText('note a')).toBeOnTheScreen();
  changeNetwork('WIFI');
  await waitFor(() => expect(screen.queryByText(/offline/)).not.toBeOnTheScreen());
});

test('pulling down shows the spinner until the answer comes, an event does not', async () => {
  hub.answer('get', '/notes', { items: [note('a')] });
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  await hub.connect();
  const control = () => screen.UNSAFE_getByType(RefreshControl);

  const event = createGate();
  hub.answer('get', '/notes', async () => {
    await event.pass();
    return { items: [note('b')] };
  });
  hub.publish({ type: 'note.created', data: { noteId: 'b' } });
  await waitFor(() => expect(event.wasReached()).toBe(true));
  expect(control().props.refreshing).toBe(false);
  event.open();
  await screen.findByText('note b');

  const pull = createGate();
  hub.answer('get', '/notes', async () => {
    await pull.pass();
    return { items: [] };
  });
  fireEvent(control(), 'refresh');
  expect(control().props.refreshing).toBe(true);
  pull.open();
  expect(await screen.findByText('No notes yet')).toBeOnTheScreen();
  await waitFor(() => expect(control().props.refreshing).toBe(false));
});

test('an event while the next page loads costs neither the update nor the page', async () => {
  hub.answer('get', '/notes', twoPages);
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  await hub.connect();
  const nextPage = createGate();
  hub.answer('get', '/notes', async (request) => {
    if (request.query['cursor']) await nextPage.pass();
    return twoPages(request);
  });
  fireEvent(list(), 'endReached');
  await waitFor(() => expect(nextPage.wasReached()).toBe(true));
  hub.answer('get', '/notes', ({ query }) =>
    query['cursor'] ? { items: [note('c')] } : { items: [note('new')], nextCursor: 'next' },
  );
  hub.publish({ type: 'note.created', data: { noteId: 'new' } });
  nextPage.open();
  expect(await screen.findByText('note new')).toBeOnTheScreen();
  expect(screen.getByText('note c')).toBeOnTheScreen();
});

test('reaching the end during a refresh loads the next page after it', async () => {
  hub.answer('get', '/notes', twoPages);
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  await hub.connect();
  const refresh = createGate();
  hub.answer('get', '/notes', async (request) => {
    if (!request.query['cursor']) await refresh.pass();
    return twoPages(request);
  });
  hub.publish({ type: 'note.created', data: { noteId: 'a' } });
  await waitFor(() => expect(refresh.wasReached()).toBe(true));
  fireEvent(list(), 'endReached');
  refresh.open();
  expect(await screen.findByText('note c')).toBeOnTheScreen();
});

test('a deleted note leaves the list before the refetch answers', async () => {
  hub.answer('get', '/notes', { items: [note('a'), note('b')] });
  renderWithHub(hub, <NotesList />);
  await screen.findByText('note a');
  await hub.connect();
  hub.answer('get', '/notes', () => new Promise<never>(() => undefined));
  hub.publish({ type: 'note.deleted', data: { noteId: 'a' } });
  await waitFor(() => expect(screen.queryByText('note a')).not.toBeOnTheScreen());
  expect(screen.getByText('note b')).toBeOnTheScreen();
});

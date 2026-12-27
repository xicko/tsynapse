import type { Note } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { FlatList } from 'react-native';
import { Text } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { FeedList } from './feed-list';
import type { Page } from './pages';
import { feedOptions, useFeed } from './use-feed';

const hub = installFakeHub();
const pageSize = 3;
let stored: string[] = [];

const note = (id: string): Note => ({
  id,
  body: `note ${id}`,
  deviceId: 'device-1',
  deviceName: 'desk',
  createdAt: '2026-01-02T03:04:05Z',
});

function pageOf({ query }: FakeRequest) {
  const { cursor } = query;
  const rest = stored.filter((id) => cursor === undefined || id < cursor);
  const ids = rest.slice(0, pageSize);
  return {
    items: ids.map(note),
    ...(rest.length > pageSize ? { nextCursor: ids.at(-1) } : {}),
  };
}

type FeedProps = {
  readonly itemsComeLate?: boolean;
  readonly rowsOf?: (items: readonly Note[]) => readonly Note[];
  readonly isHeading?: (row: Note) => boolean;
};

function Feed({ itemsComeLate = false, rowsOf = (items) => items, isHeading }: FeedProps) {
  const { api } = useHub();
  const feed = useFeed(
    feedOptions({
      itemsComeLate,
      queryKey: ['notes', 'list'],
      fetchPage: (cursor, signal): Promise<Page<Note>> =>
        unwrap(api.GET('/notes', { params: { query: { cursor } }, signal })),
    }),
  );
  return (
    <FeedList
      feed={feed}
      loading="Loading notes…"
      failed="Could not load notes"
      empty={{ title: 'No notes yet', message: 'Write one.' }}
      countNew={(waiting, late) => (late > 0 ? `${waiting} new, ${late} older` : `${waiting} new`)}
      gap={2}
      rowsOf={rowsOf}
      isHeading={isHeading}
      keyOf={({ id }) => id}
      renderRow={({ id }) => <Text testID="row">{id}</Text>}
    />
  );
}

const list = () => screen.getByTestId('feed-list');
const shown = () =>
  screen
    .queryAllByTestId('row')
    .map(({ props }) => String(props['children']))
    .join('');
const requests = () => hub.countOf('get', '/notes');
const settle = () => act(() => jest.advanceTimersByTimeAsync(80));
const scrollTo = async (y: number) => {
  fireEvent.scroll(list(), {
    nativeEvent: {
      contentOffset: { x: 0, y },
      contentSize: { width: 390, height: 2_000 },
      layoutMeasurement: { width: 390, height: 700 },
    },
  });
  await settle();
};
const reachEnd = () => fireEvent(list(), 'endReached');
const announce = (id: string) => hub.publish({ type: 'note.created', data: { noteId: id } });

beforeEach(() => {
  jest.useFakeTimers();
  stored = Array.from('ihgfedcba');
  hub.answer('get', '/notes', pageOf);
});

afterEach(() => jest.useRealTimers());

async function open(feed = <Feed />) {
  renderWithHub(hub, feed);
  await waitFor(() => expect(shown()).toBe('ihg'));
  await hub.connect();
}

async function openTwoPages(feed = <Feed />) {
  await open(feed);
  await scrollTo(400);
  reachEnd();
  await waitFor(() => expect(shown()).toBe('ihgfed'));
}

test('reads one older page for each trip to the end, until there are no more', async () => {
  await open();
  const before = requests();
  reachEnd();
  reachEnd();
  await waitFor(() => expect(shown()).toBe('ihgfed'));
  expect(requests()).toBe(before + 1);
  reachEnd();
  await waitFor(() => expect(shown()).toBe('ihgfedcba'));
  reachEnd();
  await settle();
  expect(requests()).toBe(before + 2);
});

test('reads on by itself when an older page adds no row', async () => {
  const unfolded = (items: readonly Note[]) => items.filter(({ id }) => !'hgfed'.includes(id));
  renderWithHub(hub, <Feed rowsOf={unfolded} />);
  await waitFor(() => expect(shown()).toBe('i'));
  const before = requests();
  reachEnd();
  await waitFor(() => expect(shown()).toBe('icba'));
  await settle();
  expect(requests()).toBe(before + 2);
});

test('shows something new at the top at once when nobody is reading further down', async () => {
  await open();
  stored = ['j', ...stored];
  announce('j');
  await waitFor(() => expect(shown()).toBe('jih'));
  expect(screen.queryByRole('button', { name: '1 new' })).toBeNull();
});

test('keeps the reading position when new items arrive and offers them', async () => {
  const scroll = jest.spyOn(FlatList.prototype, 'scrollToOffset');
  await openTwoPages();
  const before = requests();
  stored = ['k', 'j', ...stored];
  announce('k');
  const jump = await screen.findByRole('button', { name: '2 new' });
  expect(shown()).toBe('ihgfed');
  expect(requests()).toBe(before + 1);
  fireEvent.press(jump);
  expect(shown()).toBe('kjihgfed');
  expect(scroll).toHaveBeenCalledWith({ offset: 0, animated: false });
  expect(screen.queryByRole('button', { name: /new$/ })).toBeNull();
  scroll.mockRestore();
});

test('scrolling back to the start shows what was waiting', async () => {
  await openTwoPages();
  stored = ['j', ...stored];
  announce('j');
  await screen.findByRole('button', { name: '1 new' });
  await scrollTo(0);
  expect(shown()).toBe('jihgfed');
});

test('reads on until it meets the known items when many arrived at once', async () => {
  await openTwoPages();
  const before = requests();
  stored = [...Array.from('mlkj'), ...stored];
  announce('m');
  fireEvent.press(await screen.findByRole('button', { name: '4 new' }));
  await waitFor(() => expect(shown()).toBe('mlkjihgfed'));
  expect(requests()).toBe(before + 2);
});

test('late items wait like new ones, so the rows on the screen stay where they are', async () => {
  stored = Array.from('zxvtrpnlj');
  renderWithHub(hub, <Feed itemsComeLate />);
  await waitFor(() => expect(shown()).toBe('zxv'));
  await hub.connect();
  await scrollTo(400);
  reachEnd();
  await waitFor(() => expect(shown()).toBe('zxvtrp'));

  stored = Array.from('~zyxvutrqpnlj');
  announce('~');
  const jump = await screen.findByRole('button', { name: '2 new, 1 older' });
  expect(shown()).toBe('zxvtrp');
  reachEnd();
  await waitFor(() => expect(shown()).toBe('zxvtrpnlj'));

  fireEvent.press(jump);
  await waitFor(() => expect(shown()).toBe('~zy'));
  reachEnd();
  await waitFor(() => expect(shown()).toBe('~zyxvu'));
  reachEnd();
  await waitFor(() => expect(shown()).toBe('~zyxvutrq'));
});

test('late items take their place at once when nobody is reading further down', async () => {
  await open(<Feed itemsComeLate />);
  stored = Array.from('ihgfedcba').filter((id) => id !== 'h');
  announce('i');
  await waitFor(() => expect(shown()).toBe('igf'));
  stored = Array.from('ihgfedcba');
  announce('i');
  await waitFor(() => expect(shown()).toBe('ihg'));
  expect(screen.queryByRole('button', { name: /older$/ })).toBeNull();
});

test('an item that was deleted while it marked the position does not move the list', async () => {
  await openTwoPages();
  stored = ['j', ...stored.filter((id) => id !== 'i')];
  announce('j');
  await screen.findByRole('button', { name: '1 new' });
  expect(shown()).toBe('hgfed');
});

test('an older page that arrives after a refresh is not lost and leaves no hole', async () => {
  await open();
  const older = createGate();
  hub.answer('get', '/notes', async (request) => {
    if (request.query['cursor'] === 'g') await older.pass();
    return pageOf(request);
  });
  reachEnd();
  await waitFor(() => expect(older.wasReached()).toBe(true));
  stored = ['k', 'j', ...stored];
  announce('k');
  await waitFor(() => expect(shown()).toBe('kji'));
  older.open();
  await waitFor(() => expect(shown()).toBe('kjihgf'));
});

test('a failed older page waits for a press instead of asking again and again', async () => {
  await open();
  hub.answer('get', '/notes', pageOf);
  hub.respond('get', '/notes', () => new Response('{}', { status: 400 }));
  const before = requests();
  reachEnd();
  const retry = await screen.findByRole('button', { name: 'Load more' });
  expect(shown()).toBe('ihg');
  reachEnd();
  await settle();
  expect(requests()).toBe(before + 1);
  hub.answer('get', '/notes', pageOf);
  fireEvent.press(retry);
  await waitFor(() => expect(shown()).toBe('ihgfed'));
});

test('a failed refresh keeps the rows that are on the screen', async () => {
  await open();
  hub.respond('get', '/notes', () => new Response('{}', { status: 400 }));
  announce('j');
  await settle();
  expect(shown()).toBe('ihg');
});

test('clips rows the same way with and without a heading, because Android loses rows when that changes', async () => {
  stored = [];
  renderWithHub(hub, <Feed isHeading={({ id }) => id === 'a'} />);
  expect(await screen.findByText('No notes yet')).toBeOnTheScreen();
  const drawn = () => screen.UNSAFE_getByType(FlatList).props;
  expect(drawn()).toHaveProperty('removeClippedSubviews', false);
  await hub.connect();
  stored = ['a'];
  announce('a');
  await waitFor(() => expect(shown()).toBe('a'));
  expect(drawn()).toHaveProperty('stickyHeaderIndices', [0]);
  expect(drawn()).toHaveProperty('removeClippedSubviews', false);
});

test('says so when there is nothing', async () => {
  stored = [];
  renderWithHub(hub, <Feed />);
  expect(await screen.findByText('No notes yet')).toBeOnTheScreen();
});

test('says why the first page could not be read and reads it again on request', async () => {
  hub.fail('get', '/notes', 422, { detail: 'the cursor is broken' });
  renderWithHub(hub, <Feed />);
  expect(await screen.findByText(/the cursor is broken/)).toBeOnTheScreen();
  hub.answer('get', '/notes', pageOf);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await waitFor(() => expect(shown()).toBe('ihg'));
});

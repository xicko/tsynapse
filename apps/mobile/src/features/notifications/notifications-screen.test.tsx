import type { Notification, NotificationSender } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { setStringAsync } from 'expo-clipboard';
import { Image, StyleSheet, type StyleProp, type TextStyle } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json, problem, type FakeRequest } from '@/testing/fake-hub';
import { paintedText } from '@/testing/painted-text';
import { undoRemoval, untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';
import { useThemeStore } from '@/theme/theme-store';

import { NotificationsScreen } from './notifications-screen';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn() }));

const copy = jest.mocked(setStringAsync);
const asSecret = { android: { isSensitive: true }, ios: { localOnly: true } };
const hub = installFakeHub();
let stored: Notification[] = [];

const mirrored = (id: string, part: Partial<Notification> = {}): Notification => ({
  id,
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  appName: 'Example Chat',
  title: `Title ${id}`,
  body: `Body ${id}`,
  postedAt: '2026-01-02T03:04:05Z',
  ...part,
});

const soon = () => new Date(Date.now() + 60_000).toISOString();
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const row = (name: string) => screen.getByRole('button', { name: new RegExp(name) });
const lastQuery = () =>
  hub.requests.filter(({ method, path }) => method === 'GET' && path === '/notifications').at(-1)
    ?.query;
const matching = ({ query }: FakeRequest) => ({
  items: stored.filter(
    ({ title, appId }) =>
      String(title).includes(query['search'] ?? '') && (query['appId'] ?? appId) === appId,
  ),
});

beforeEach(() => {
  copy.mockReset().mockResolvedValue(true);
  jest.useFakeTimers();
  stored = [mirrored('2'), mirrored('1', { appId: 'com.example.mail', appName: 'Example Mail' })];
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'My phone' }),
      createDevice({ id: 'desk', displayName: 'Desk', os: 'windows' }),
      createDevice({ id: 'tablet', displayName: 'Tablet', os: 'ios' }),
    ],
  });
  hub.answer('get', '/notifications', matching);
  hub.respond('get', '/notifications/{notificationId}', ({ path }) => {
    const found = stored.find(({ id }) => path.endsWith(`/${id}`));
    return found ? json(200, found) : problem(404);
  });
});

afterEach(() => jest.useRealTimers());

async function open() {
  renderWithHub(hub, <NotificationsScreen />);
  await screen.findByText('Title 2');
  await waitFor(() => expect(screen.queryAllByText(/ · My phone$/).length).toBeGreaterThan(0));
}

async function openFilters() {
  fireEvent.press(button('Filter'));
  await screen.findByRole('button', { name: 'Apply' });
}

const searchFor = (text: string) =>
  fireEvent.changeText(screen.getByLabelText('Search notifications'), text);

async function openRow(title: string) {
  fireEvent.press(row(title));
  await screen.findByRole('button', { name: 'Copy text' });
}

test('says what is missing when nothing was ever mirrored', async () => {
  stored = [];
  renderWithHub(hub, <NotificationsScreen />);
  expect(await screen.findByText('No notifications yet')).toBeOnTheScreen();
  expect(screen.queryByLabelText('Search notifications')).toBeNull();
  expect(screen.queryByRole('button', { name: 'Filter' })).toBeNull();
  fireEvent.press(button('Connect another device'));
  expect(await screen.findByText(/^Turn on Tailscale on the phone/)).toBeOnTheScreen();
});

test('shows a notification as soon as the hub has stored it', async () => {
  await open();
  await hub.connect();
  stored = [mirrored('3'), ...stored];
  hub.publish({ type: 'notification.created', data: { notificationId: '3', deviceId: 'phone' } });
  expect(await screen.findByText('Title 3')).toBeOnTheScreen();
});

test('asks only for what is new or changed, and shows the rest as it was', async () => {
  hub.answer('get', '/notifications', { items: stored, known: 'both' });
  await open();
  await hub.connect();
  hub.answer('get', '/notifications', { items: [mirrored('3')], order: ['3', '2'], known: 'new' });
  hub.publish({ type: 'notification.created', data: { notificationId: '3', deviceId: 'phone' } });
  expect(await screen.findByText('Title 3')).toBeOnTheScreen();
  expect(lastQuery()).toMatchObject({ known: 'both', limit: '50' });
  expect(screen.getByText('Title 2')).toBeOnTheScreen();
  expect(screen.queryByText('Title 1')).toBeNull();
});

test('asks for the whole page when the answer names something that is not there', async () => {
  hub.answer('get', '/notifications', { items: stored, known: 'both' });
  await open();
  await hub.connect();
  hub.answer('get', '/notifications', ({ query }) =>
    query['known'] === undefined
      ? { items: [mirrored('5'), mirrored('4')], known: 'whole' }
      : { items: [mirrored('5')], order: ['5', '4'], known: 'whole' },
  );
  hub.publish({ type: 'notification.created', data: { notificationId: '5', deviceId: 'phone' } });
  expect(await screen.findByText('Title 4')).toBeOnTheScreen();
  expect(screen.getByText('Title 5')).toBeOnTheScreen();
});

describe('a device that stopped sending', () => {
  const quiet: NotificationSender = {
    deviceId: 'tablet',
    state: 'no-access',
    stateSince: '2026-01-02T03:04:05Z',
    waiting: 0,
    leftOut: 0,
    lastHeardAt: '2026-01-02T03:04:05Z',
  };

  test('is named below the list, where it pushes nothing, and one that works is not', async () => {
    hub.answer('get', '/notification-senders', {
      items: [quiet, { ...quiet, deviceId: 'phone', state: 'ok', lastHeardAt: soon() }],
    });
    await open();
    const line = await screen.findByRole('button', {
      name: /^Tablet, Notification access is off since/,
    });
    const buttons = screen.getAllByRole('button');
    expect(buttons.indexOf(line)).toBeGreaterThan(
      buttons.indexOf(screen.getByRole('button', { name: 'Filter' })) + 1,
    );
    expect(screen.queryByRole('button', { name: /^My phone: / })).toBeNull();
  });

  test('is named when Android hides its codes, but not on the phone itself', async () => {
    hub.answer('get', '/devices', {
      items: [
        createDevice({ id: 'phone', displayName: 'My phone', current: true }),
        createDevice({ id: 'tablet', displayName: 'Tablet' }),
      ],
    });
    const works = { ...quiet, state: 'ok' as const, lastHeardAt: soon(), codesHidden: true };
    hub.answer('get', '/notification-senders', {
      items: [works, { ...works, deviceId: 'phone' }],
    });
    await open();
    expect(
      await screen.findByRole('button', { name: 'Tablet, Android hides its one-time codes' }),
    ).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: /^My phone, / })).toBeNull();
  });

  test('is followed through its events', async () => {
    let sender: NotificationSender = { ...quiet, state: 'ok', lastHeardAt: soon() };
    hub.answer('get', '/notification-senders', () => ({ items: [sender] }));
    await open();
    await hub.connect();
    sender = { ...sender, leftOut: 40, leftOutSince: '2026-01-02T03:04:05Z' };
    hub.publish({ type: 'device.updated', data: { deviceId: 'tablet' } });
    expect(
      await screen.findByRole('button', { name: /^Tablet, 40 were left out since/ }),
    ).toBeOnTheScreen();
  });

  test('is not mentioned by a hub that does not know', async () => {
    hub.fail('get', '/notification-senders', 404);
    await open();
    await waitFor(() => expect(hub.countOf('get', '/notification-senders')).toBe(1));
    expect(screen.queryByRole('button', { name: /^(Tablet|My phone): / })).toBeNull();
  });
});

test('reads older notifications at the end of the list with the same filter', async () => {
  const pageSize = 2;
  stored = ['5', '4', '3', '2', '1'].map((id) => mirrored(id, { title: `Train ${id}` }));
  hub.answer('get', '/notifications', (request) => {
    const { cursor } = request.query;
    const rest = matching(request).items.filter(({ id }) => cursor === undefined || id < cursor);
    const items = rest.slice(0, pageSize);
    return { items, ...(rest.length > pageSize ? { nextCursor: items.at(-1)?.id } : {}) };
  });
  const titles = () => screen.queryAllByText(/^Train /).map(({ props }) => String(props.children));
  const reachEnd = () => fireEvent(screen.getByTestId('feed-list'), 'endReached');
  renderWithHub(hub, <NotificationsScreen />);
  await screen.findByText('Train 5');
  searchFor('Train');
  await waitFor(() => expect(lastQuery()).toEqual({ search: 'Train', limit: '50' }));
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(titles()).toEqual(['Train 5', 'Train 4']);
  reachEnd();
  await waitFor(() => expect(titles()).toHaveLength(4));
  expect(lastQuery()).toEqual({ search: 'Train', limit: '50', cursor: '4' });
  reachEnd();
  await waitFor(() =>
    expect(titles()).toEqual(['Train 5', 'Train 4', 'Train 3', 'Train 2', 'Train 1']),
  );
  expect(lastQuery()).toEqual({ search: 'Train', limit: '50', cursor: '2' });
  const before = hub.countOf('get', '/notifications');
  reachEnd();
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(hub.countOf('get', '/notifications')).toBe(before);
});

test('names an app without a name by its id and a device that is gone', async () => {
  stored = [mirrored('1', { appName: undefined, title: '', deviceId: 'gone' })];
  renderWithHub(hub, <NotificationsScreen />);
  expect(await screen.findByText('com.example.chat · Removed device')).toBeOnTheScreen();
  expect(screen.getByText('com.example.chat')).toBeOnTheScreen();
});

test('copies a one-time code without opening the notification', async () => {
  stored = [
    mirrored('2', { title: 'Bank', body: 'Your code is 482913. Never share it.', code: '482913' }),
  ];
  renderWithHub(hub, <NotificationsScreen />);
  fireEvent.press(await screen.findByRole('button', { name: 'Copy 482 913' }));
  expect(await screen.findByRole('button', { name: 'Copied' })).toBeOnTheScreen();
  expect(copy).toHaveBeenCalledWith('482913', asSecret);
  expect(screen.queryByRole('button', { name: 'Copy text' })).toBeNull();
});

test('hides the copied text of a message only when it holds a one-time code', async () => {
  stored = [
    mirrored('2', { title: 'Bank', body: 'Your code is 482913. Never share it.', code: '482913' }),
    mirrored('1', { appId: 'com.example.mail' }),
  ];
  renderWithHub(hub, <NotificationsScreen />);
  await screen.findByText('Bank');
  await openRow('Bank');
  fireEvent.press(button('Copy text'));
  await waitFor(() =>
    expect(copy).toHaveBeenLastCalledWith('Bank\nYour code is 482913. Never share it.', asSecret),
  );
  await openRow('Title 1');
  fireEvent.press(button('Copy text'));
  await waitFor(() => expect(copy).toHaveBeenLastCalledWith('Title 1\nBody 1'));
});

test('unfolds a chat in place and folds it again', async () => {
  stored = ['3', '2', '1'].map((id) => mirrored(id, { title: 'Weekend' }));
  renderWithHub(hub, <NotificationsScreen />);
  expect(await screen.findByText('Body 3')).toBeOnTheScreen();
  expect(screen.queryByText('Body 2')).toBeNull();
  fireEvent.press(button('2 more'));
  expect(screen.getByText('Body 1')).toBeOnTheScreen();
  fireEvent.press(button('Show less'));
  expect(screen.queryByText('Body 1')).toBeNull();
  expect(screen.getByText('Body 3')).toBeOnTheScreen();
});

test('does not name the device when only one is shown', async () => {
  await open();
  await openFilters();
  fireEvent.press(screen.getByRole('checkbox', { name: 'My phone' }));
  fireEvent.press(button('Apply'));
  expect(await screen.findByText('Example Chat')).toBeOnTheScreen();
  expect(screen.queryByText(/ · My phone$/)).toBeNull();
  await sheetToClose('Apply');
});

test('shows letters when the icon of an app does not load', async () => {
  stored = [mirrored('2', { iconUrl: 'https://icons.example.com/chat.png' })];
  await open();
  expect(screen.queryByText('EC', { includeHiddenElements: true })).toBeNull();
  fireEvent(screen.UNSAFE_getByType(Image), 'error');
  expect(screen.getByText('EC', { includeHiddenElements: true })).toBeOnTheScreen();
});

test('asks the hub for exactly what was chosen, and only after Apply', async () => {
  await open();
  await openFilters();
  const before = hub.countOf('get', '/notifications');
  fireEvent.press(screen.getByRole('radio', { name: 'Android' }));
  expect(screen.queryByRole('checkbox', { name: 'Desk' })).toBeNull();
  fireEvent.press(screen.getByRole('checkbox', { name: 'My phone' }));
  expect(screen.getByRole('checkbox', { name: 'My phone' })).toBeChecked();
  expect(hub.countOf('get', '/notifications')).toBe(before);
  fireEvent.press(button('Apply'));
  await waitFor(() =>
    expect(lastQuery()).toEqual({ platform: 'android', deviceId: 'phone', limit: '50' }),
  );
  await sheetToClose('Apply');
});

test('shows quieter what was opened on its device, and hides it on request', async () => {
  stored = [mirrored('2', { dismissedAt: '2026-01-02T03:05:05Z' }), mirrored('1')];
  await open();
  const styleOf = (title: string) =>
    StyleSheet.flatten(screen.getByText(title).props['style'] as StyleProp<TextStyle>);
  expect(styleOf('Title 2')).not.toEqual(styleOf('Title 1'));
  await openRow('Title 2');
  expect(screen.getByText(/^Opened or removed there /)).toBeOnTheScreen();
  await sheetToClose('Close');

  await openFilters();
  fireEvent.press(screen.getByRole('switch', { name: 'Only what is still open' }));
  fireEvent.press(button('Apply'));
  await waitFor(() => expect(lastQuery()).toEqual({ open: 'true', limit: '50' }));
  await sheetToClose('Apply');
  fireEvent.press(button('Remove filter Still open'));
  expect(screen.queryByRole('button', { name: 'Remove filter Still open' })).toBeNull();
});

describe('search', () => {
  test('asks once when typing pauses and keeps the list until the answer is there', async () => {
    await open();
    const before = hub.countOf('get', '/notifications');
    for (const typed of ['T', 'Ti', ' Title 1 ']) searchFor(typed);
    await act(() => jest.advanceTimersByTimeAsync(250));
    expect(hub.countOf('get', '/notifications')).toBe(before);
    expect(screen.getByText('Title 2')).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText('Title 2')).not.toBeOnTheScreen());
    expect(screen.getByText('Title 1')).toBeOnTheScreen();
    expect(hub.countOf('get', '/notifications')).toBe(before + 1);
    expect(lastQuery()).toEqual({ search: 'Title 1', limit: '50' });
  });

  test('that finds nothing says so and is cleared with one press', async () => {
    await open();
    searchFor('zebra');
    expect(await screen.findByText('Nothing matches')).toBeOnTheScreen();
    fireEvent.press(button('Clear the search'));
    expect(await screen.findByText('Title 2')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Clear the search' })).toBeNull();
  });

  test('stays when the filters are reset', async () => {
    await open();
    searchFor('Title 1');
    await openFilters();
    fireEvent.press(screen.getByRole('radio', { name: 'Android' }));
    fireEvent.press(button('Reset'));
    fireEvent.press(button('Apply'));
    await sheetToClose('Apply');
    await waitFor(() => expect(lastQuery()).toEqual({ search: 'Title 1', limit: '50' }));
  });
});

test('closing the filters without Apply changes nothing', async () => {
  await open();
  await openFilters();
  fireEvent.press(screen.getByRole('radio', { name: 'Android' }));
  fireEvent.press(button('Close'));
  await sheetToClose('Apply');
  expect(lastQuery()).toEqual({ limit: '50' });
});

describe('put away with a swipe', () => {
  const swipe = (title: string, label = 'Delete') => {
    const swiped = row(title);
    expect(swiped.props['accessibilityActions']).toContainEqual({ name: 'delete', label });
    fireEvent(swiped, 'accessibilityAction', { nativeEvent: { actionName: 'delete' } });
  };
  const deletions = () => hub.countOf('delete', '/notifications/{notificationId}');
  const accept = () =>
    hub.respond('delete', '/notifications/{notificationId}', ({ path }) => {
      stored = stored.filter(({ id }) => !path.endsWith(`/${id}`));
      return new Response(null, { status: 204 });
    });

  test('hides it at once and deletes it after the time to undo', async () => {
    accept();
    await open();
    swipe('Title 1');
    expect(screen.queryByText('Title 1')).toBeNull();
    expect(await screen.findByText('Notification deleted')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(4_500));
    expect(deletions()).toBe(0);
    await waitFor(() => expect(deletions()).toBe(1));
    expect(row('Title 2')).toBeOnTheScreen();
    expect(screen.queryByText('Title 1')).toBeNull();
  });

  test('undo brings it back and nothing is sent', async () => {
    await open();
    swipe('Title 1');
    fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
    expect(row('Title 1')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(10_000));
    expect(deletions()).toBe(0);
  });

  test('takes a folded chat as a whole', async () => {
    stored = ['4', '3', '2'].map((id) => mirrored(id, { title: 'Weekend' }));
    accept();
    hub.answer('post', '/notification-deletions', () => {
      stored = [];
      return undefined;
    });
    renderWithHub(hub, <NotificationsScreen />);
    await screen.findByText('Weekend');
    swipe('Weekend', 'Delete 3');
    expect(await screen.findByText('3 notifications deleted')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    await waitFor(() => expect(stored).toEqual([]));
    expect(hub.countOf('post', '/notification-deletions')).toBe(1);
    expect(deletions()).toBe(0);
  });

  test('comes back with the reason when the hub refuses', async () => {
    hub.fail('delete', '/notifications/{notificationId}', 500, { detail: 'the database is away' });
    await open();
    swipe('Title 1');
    await act(() => jest.advanceTimersByTimeAsync(6_000));
    expect(await screen.findByText('Notification not deleted')).toBeOnTheScreen();
    expect(screen.getByText('the database is away')).toBeOnTheScreen();
    expect(row('Title 1')).toBeOnTheScreen();
  });

  test('is not forgotten when the page goes away first', async () => {
    accept();
    await open();
    swipe('Title 1');
    screen.unmount();
    await act(() => jest.advanceTimersByTimeAsync(100));
    expect(deletions()).toBe(1);
  });
});

test('the actions of a row copy its text and narrow the list to its app', async () => {
  await open();
  const choose = (actionName: string) =>
    fireEvent(row('Title 1'), 'accessibilityAction', { nativeEvent: { actionName } });
  choose('copy');
  expect(copy).toHaveBeenCalledWith(expect.stringContaining('Title 1'));
  choose('only');
  expect(
    await screen.findByRole('button', { name: 'Remove filter App: Example Mail' }),
  ).toBeOnTheScreen();
  choose('block');
  expect(await screen.findByTestId('notification-rule-sheet')).toBeOnTheScreen();
});

test('narrows the list to the app of a notification', async () => {
  await open();
  await openRow('Title 1');
  fireEvent.press(button('Only this app'));
  expect(
    await screen.findByRole('button', { name: 'Remove filter App: Example Mail' }),
  ).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Title 2')).not.toBeOnTheScreen());
  expect(lastQuery()).toEqual({ appId: 'com.example.mail', limit: '50' });
  await sheetToClose('Copy text');
});

test('deletes a notification once from its sheet and does not wait for a refresh to hide it', async () => {
  await open();
  await openRow('Title 1');
  hub.respond('delete', '/notifications/{notificationId}', () => {
    hub.answer('get', '/notifications', () => new Promise<never>(() => undefined));
    return new Response(null, { status: 204 });
  });
  const remove = button('Delete');
  fireEvent.press(remove);
  fireEvent.press(remove);
  expect(await screen.findByText('Notification deleted')).toBeOnTheScreen();
  await sheetToClose('Copy text');
  expect(screen.queryByRole('button', { name: /Title 1/ })).toBeNull();
  await untilRemoved();
  expect(screen.queryByRole('button', { name: /Title 1/ })).toBeNull();
  expect(row('Title 2')).toBeOnTheScreen();
  expect(hub.countOf('delete', '/notifications/{notificationId}')).toBe(1);
});

test('a notification that another device deleted first counts as deleted', async () => {
  await open();
  await openRow('Title 1');
  stored = stored.slice(0, 1);
  hub.fail('delete', '/notifications/{notificationId}', 404, { detail: 'not found' });
  fireEvent.press(button('Delete'));
  await sheetToClose('Copy text');
  await untilRemoved();
  expect(screen.queryByRole('button', { name: /Title 1/ })).toBeNull();
  expect(screen.queryByText('Notification not deleted')).toBeNull();
});

test('a notification that was deleted from its sheet can be brought back', async () => {
  await open();
  await openRow('Title 1');
  fireEvent.press(button('Delete'));
  await sheetToClose('Copy text');
  await undoRemoval();
  expect(row('Title 1')).toBeOnTheScreen();
  expect(hub.countOf('delete', '/notifications/{notificationId}')).toBe(0);
});

test('makes a rule from a notification with its app and a few words of its title', async () => {
  const backup = { title: 'Backup finished: 214 files', body: 'From the desk of Ada' };
  stored = [mirrored('2'), mirrored('1', backup)];
  await open();
  await openRow('Backup finished: 214 files');
  fireEvent.press(button('Make a rule'));
  expect(await screen.findByDisplayValue('Backup finished')).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'A message comes' })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'Example Chat' })).toBeChecked();
  expect(screen.queryByDisplayValue(/Ada|214/)).toBeNull();
});

test.each(['light', 'dark'] as const)('every text is readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  stored = [mirrored('2'), mirrored('1', { body: 'Your code is 482913', code: '482913' })];
  await open();
  await waitFor(() =>
    expect(screen.queryByLabelText('Loading notifications…')).not.toBeOnTheScreen(),
  );
  const texts = paintedText(tamaguiConfig.themes[theme].background.val);
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['Title 2', 'Example Chat · My phone', 'Copy 482 913']),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
  expect(within(row('Title 2')).getByText('Body 2')).toBeOnTheScreen();
  await openRow('Title 2');
  const inSheet = paintedText(tamaguiConfig.themes[theme].background.val, 'notification-sheet');
  expect(inSheet.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['Copy text', 'Block this app', 'Delete']),
  );
  expect(inSheet.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});

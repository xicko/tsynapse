import type { BackupKeeper, BackupState, Node } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { renderWithHub } from '@/testing/render-with-hub';

import { BackupsRow } from './backups-row';
import { BackupsScreen } from './backups-screen';

jest.mock('expo-local-authentication', () => ({
  ...jest.requireActual<object>('expo-local-authentication'),
  getEnrolledLevelAsync: () => Promise.resolve(0),
}));

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const hub = installFakeHub();
const trustPath = '/nodes/{nodeId}/trust/{capability}';
const now = new Date(2026, 11, 23, 9, 30);
const hoursAgo = (hours: number) => new Date(now.getTime() - hours * 3_600_000).toISOString();

const computer = (id: string, change: Partial<Node> = {}): Node => ({
  id,
  name: `${id}.example.ts.net`,
  displayName: id,
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: ['battery'],
  withheldCapabilities: [],
  offersCopies: true,
  trust: { mayAllow: true, given: [] },
  connected: true,
  connectedAt: hoursAgo(20),
  ...change,
});

const keeper = (change: Partial<BackupKeeper> = {}): BackupKeeper => ({
  nodeId: 'desk',
  name: 'desk',
  connected: true,
  ...change,
});

let state: BackupState;
let nodes: Node[];

const copies = (change: Partial<BackupState['copies']>) => {
  state = { ...state, copies: { ...state.copies, ...change } };
};

beforeEach(() => {
  jest.useFakeTimers({ now });
  sure.mockReset().mockResolvedValue(true);
  nodes = [computer('desk')];
  state = {
    enabled: true,
    hour: 4,
    timeZone: 'UTC',
    kept: 7,
    running: false,
    last: { name: 'tsynapse-a.tar', createdAt: hoursAgo(5.5), sizeBytes: 1_000 },
    lostFiles: 0,
    damagedFiles: 0,
    copies: { asked: false, late: false, keepers: [] },
  };
  hub.answer('get', '/nodes', () => ({ items: nodes }));
  hub.answer('get', '/backup-state', () => state);
  hub.answer('patch', '/backup-settings', ({ body }: FakeRequest) => {
    copies({ asked: (body as { copiesAsked?: boolean }).copiesAsked ?? state.copies.asked });
    return state;
  });
  hub.answer('put', trustPath, () => {
    copies({ asked: true, keepers: [keeper()] });
    nodes = nodes.map((node) => (node.id === 'desk' ? { ...node, offersCopies: false } : node));
    return undefined;
  });
  hub.answer('delete', trustPath, () => {
    copies({ keepers: [] });
    nodes = [computer('desk')];
    return undefined;
  });
});

afterEach(() => {
  jest.useRealTimers();
});

const show = () => renderWithHub(hub, <BackupsRow />);
const button = (name: string | RegExp) => screen.findByRole('button', { name });

async function openPage() {
  renderWithHub(hub, <BackupsScreen />);
  await screen.findByRole('heading', { name: 'Copies on other computers' });
}

test('the one computer that can keep copies is allowed from the question', async () => {
  show();
  expect(await screen.findByText('Shall desk keep a copy of each backup?')).toBeOnTheScreen();
  fireEvent.press(await button('Allow desk to keep copies of the backups'));
  await waitFor(() => expect(screen.queryByText(/^Shall/)).not.toBeOnTheScreen());
  expect(sure.mock.calls[0]?.[0].message).toMatch(/everything on the hub, not encrypted/);
});

test('a no is remembered on the hub', async () => {
  show();
  fireEvent.press(await button('No, thanks'));
  await waitFor(() => expect(screen.queryByText(/^Shall/)).not.toBeOnTheScreen());
  expect(state.copies.asked).toBe(true);
  expect(hub.countOf('put', trustPath)).toBe(0);
});

test('with more computers the question leads to the page', async () => {
  nodes = [computer('desk'), computer('laptop'), computer('away', { connected: false })];
  const push = jest.spyOn(router, 'push').mockImplementation(() => undefined);
  show();
  fireEvent.press(await button('Choose a computer'));
  expect(push).toHaveBeenCalledWith('/hub/backups');
  screen.unmount();
  await openPage();
  expect(await button('Allow laptop to keep copies of the backups')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Allow away/ })).toBeNull();
  fireEvent.press(await button('Allow desk to keep copies of the backups'));
  expect(await button('Stop copies of the backups from desk')).toBeOnTheScreen();
});

test('computers that did not load are not said to be none', async () => {
  hub.fail('get', '/nodes', 500);
  await openApp(hub, '/hub/backups');
  expect(await screen.findByText(/^Did not load: .*computers/)).toBeOnTheScreen();
  expect(screen.queryByText('No computer is connected that can keep copies.')).toBeNull();
});

test.each([
  ['nobody can keep copies', () => (nodes = [])],
  [
    'this device may not allow it',
    () => (nodes = [computer('desk', { trust: { mayAllow: false, given: [] } })]),
  ],
  ['somebody answered before', () => copies({ asked: true })],
])('no question is asked when %s', async (_, prepare) => {
  prepare();
  show();
  expect(await screen.findByText('Today, 04:00, checked')).toBeOnTheScreen();
  await waitFor(() => expect(hub.countOf('get', '/backup-state')).toBe(1));
  expect(screen.queryByText(/^Shall/)).toBeNull();
});

test('the last copy names the computer and what is wrong with it', async () => {
  copies({ asked: true, keepers: [keeper({ copiedAt: hoursAgo(5.2) })] });
  await openPage();
  expect(await screen.findByText('Today, 04:18 on desk')).toBeOnTheScreen();
  expect(screen.queryByText(/There was no copy/)).toBeNull();
});

test.each([
  [undefined, 'There was no copy for more than 7 days. Turn on desk.'],
  ['the disk is full', 'There was no copy for more than 7 days. desk: the disk is full'],
])('seven days without a copy are said with the reason %s', async (problem, text) => {
  copies({
    asked: true,
    late: true,
    keepers: [
      keeper({ connected: false, copiedAt: hoursAgo(200), ...(problem ? { problem } : {}) }),
    ],
  });
  show();
  expect(await screen.findByText(text)).toBeOnTheScreen();
});

test('a computer stops keeping copies from the page', async () => {
  copies({ asked: true, keepers: [keeper({ copiedAt: hoursAgo(5.2) })] });
  nodes = [computer('desk', { offersCopies: false })];
  await openPage();
  expect(screen.getByText('Last copy: Today, 04:18')).toBeOnTheScreen();
  fireEvent.press(await button('Stop copies of the backups from desk'));
  expect(await button('Allow desk to keep copies of the backups')).toBeOnTheScreen();
  expect(screen.queryByText(/^Shall/)).toBeNull();
});

test('a computer that the setting of the hub allows has no button', async () => {
  copies({ asked: true, keepers: [keeper({ fromSetting: true, connected: false })] });
  nodes = [];
  await openPage();
  expect(screen.getByText('No copy yet. Not connected now')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Stop/ })).toBeNull();
});

test('a computer without a connection to the hub is no choice', async () => {
  nodes = [];
  await openPage();
  expect(await screen.findByText(/^No computer is connected that can keep/)).toBeOnTheScreen();
});

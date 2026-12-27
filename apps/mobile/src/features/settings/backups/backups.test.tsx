import type { BackupState } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, json, type FakeRequest } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { BackupsRow } from './backups-row';
import { BackupsScreen } from './backups-screen';

const hub = installFakeHub();
const now = new Date(2026, 11, 23, 9, 30);
const hoursAgo = (hours: number) => new Date(now.getTime() - hours * 3_600_000).toISOString();

const withoutBackup: BackupState = {
  enabled: true,
  hour: 4,
  timeZone: 'Asia/Tokyo',
  kept: 7,
  running: false,
  nextAt: hoursAgo(-0.1),
  lostFiles: 0,
  damagedFiles: 0,
  copies: { asked: false, late: false, keepers: [] },
};
let state: BackupState;

const zone = (timeZone: string) =>
  jest.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions').mockReturnValue({
    ...new Intl.DateTimeFormat().resolvedOptions(),
    timeZone,
  });
const radio = (name: string) => screen.getByRole('radio', { name });
const button = (name: string) => screen.getByRole('button', { name });
const bodies = () =>
  hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

beforeEach(() => {
  zone('Asia/Tokyo');
  jest.useFakeTimers({ now });
  state = {
    ...withoutBackup,
    last: { name: 'tsynapse-a.tar', createdAt: hoursAgo(5.5), sizeBytes: 1_000 },
    nextAt: hoursAgo(-18.5),
  };
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/backup-state', () => state);
  hub.answer('patch', '/backup-settings', ({ body }: FakeRequest) => {
    state = { ...state, ...(body as Partial<BackupState>) };
    return state;
  });
});

afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
});

async function openPage() {
  renderWithHub(hub, <BackupsScreen />);
  await screen.findByRole('switch', { name: 'Back up every day' });
}

test('one row says when the last good backup was made', async () => {
  renderWithHub(hub, <BackupsRow />);
  expect(screen.getByText('Reading…')).toBeOnTheScreen();
  expect(await screen.findByText('Today, 04:00, checked')).toBeOnTheScreen();
});

test('one row says that no computer has a new copy', async () => {
  const keepers = [{ nodeId: 'desk', name: 'desk', connected: false }];
  state = { ...state, copies: { asked: true, late: true, keepers } };
  renderWithHub(hub, <BackupsRow />);
  expect(await screen.findByText(/^There was no copy for more than 7 days/)).toBeOnTheScreen();
});

test.each<[string, Partial<BackupState>, RegExp]>([
  [
    'the reason of a failure',
    { problem: { at: hoursAgo(1), reason: 'the disk is full' } },
    /^the disk is full$/,
  ],
  [
    'an old backup',
    { last: { name: 'a', createdAt: hoursAgo(37), sizeBytes: 1 } },
    /more than 36 hours/,
  ],
  ['files without content', { lostFiles: 1 }, /^1 file on the hub is missing or damaged/],
  ['files that were damaged', { damagedFiles: 2 }, /^2 saved files were damaged/],
])('%s is shown beside the last backup', async (_, change, message) => {
  state = { ...state, ...change };
  renderWithHub(hub, <BackupsScreen />);
  expect(await screen.findByText(message)).toBeOnTheScreen();
  expect(screen.getByText(/, checked$/)).toBeOnTheScreen();
});

test('a hub without a backup says when the first one comes', async () => {
  state = withoutBackup;
  renderWithHub(hub, <BackupsScreen />);
  expect(await screen.findByText('None yet. The first one is made in 6 min')).toBeOnTheScreen();
});

test('an old backup is no problem while backups are off', async () => {
  state = {
    ...state,
    enabled: false,
    last: { name: 'a', createdAt: hoursAgo(24 * 30), sizeBytes: 1 },
  };
  renderWithHub(hub, <BackupsScreen />);
  expect(await screen.findByText(/Automatic backups are off$/)).toBeOnTheScreen();
  expect(screen.queryByText(/36 hours/)).toBeNull();
  expect(screen.getByRole('switch', { name: 'Back up every day' })).not.toBeChecked();
});

test('the hour, the number and off are changed on the page', async () => {
  await openPage();
  expect(radio('7')).toBeChecked();
  fireEvent.press(button('Time, 04:00'));
  fireEvent.press(await screen.findByRole('radio', { name: '02:00' }));
  expect(await screen.findByRole('button', { name: 'Time, 02:00' })).toBeOnTheScreen();
  fireEvent.press(radio('14'));
  await waitFor(() => expect(state.kept).toBe(14));
  fireEvent.press(screen.getByRole('switch', { name: 'Back up every day' }));
  await waitFor(() => expect(state.enabled).toBe(false));
  expect(bodies()).toEqual([{ hour: 2, timeZone: 'Asia/Tokyo' }, { kept: 14 }, { enabled: false }]);
});

test('fewer backups say how many go, and nothing goes without a yes', async () => {
  state = { ...state, kept: 30, stored: 12 };
  await openPage();
  fireEvent.press(radio('3'));
  expect(await screen.findByText('Keep only 3 backups?')).toBeOnTheScreen();
  expect(
    screen.getByText('The next backup deletes the 9 oldest ones. This cannot be undone.'),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
  await sheetToClose('Keep only 3 backups?');
  expect(bodies()).toEqual([]);
  fireEvent.press(radio('3'));
  fireEvent.press(await screen.findByRole('button', { name: 'Delete 9' }));
  await waitFor(() => expect(bodies()).toEqual([{ kept: 3 }]));
  fireEvent.press(radio('14'));
  await waitFor(() => expect(bodies()).toEqual([{ kept: 3 }, { kept: 14 }]));
});

test('an hour in another zone says so until one is chosen here', async () => {
  state = { ...state, hour: 4, timeZone: 'UTC', kept: 5 };
  await openPage();
  expect(screen.getByText('Now at 04:00 in UTC')).toBeOnTheScreen();
  expect(button('Time, No time chosen')).toBeOnTheScreen();
  expect(radio('5')).toBeChecked();
  fireEvent.press(button('Time, No time chosen'));
  fireEvent.press(await screen.findByRole('radio', { name: '04:00' }));
  expect(await screen.findByRole('button', { name: 'Time, 04:00' })).toBeOnTheScreen();
  expect(screen.queryByText('Now at 04:00 in UTC')).toBeNull();
});

test('a refused change goes back and says why', async () => {
  await openPage();
  hub.fail('patch', '/backup-settings', 422, { detail: 'this time zone is not known' });
  fireEvent.press(button('Time, 04:00'));
  fireEvent.press(await screen.findByRole('radio', { name: '01:00' }));
  expect(await screen.findByText('this time zone is not known')).toBeOnTheScreen();
  expect(await screen.findByRole('button', { name: 'Time, 04:00' })).toBeOnTheScreen();
});

test('a backup made by hand shows when it is done', async () => {
  hub.respond('post', '/backups', () => {
    state = { ...state, running: true };
    return json(202, state);
  });
  await openPage();
  fireEvent.press(screen.getByRole('button', { name: 'Back up now' }));
  const busy = await screen.findByRole('button', { name: 'Back up now', busy: true });
  expect(busy).toBeDisabled();
  state = {
    ...state,
    running: false,
    last: { name: 'b', createdAt: now.toISOString(), sizeBytes: 1 },
  };
  await act(() => jest.advanceTimersByTimeAsync(6_000));
  expect(await screen.findByText('Today, 09:30, checked')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Back up now' })).toBeEnabled();
});

test('a hub that fails says so and can be asked again', async () => {
  hub.fail('get', '/backup-state', 500, { detail: 'the database is away' });
  renderWithHub(hub, <BackupsScreen />);
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  hub.answer('get', '/backup-state', () => state);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('Today, 04:00, checked')).toBeOnTheScreen();
});

test('a change on another device arrives through its event', async () => {
  await openPage();
  await hub.connect();
  state = { ...state, kept: 30 };
  hub.publish({ type: 'backups.updated', data: undefined });
  await waitFor(() => expect(radio('30')).toBeChecked());
});

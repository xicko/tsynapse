import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from '../files-screen';
import { resetFileSystem } from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';

jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));
jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const minute = 60_000;
const day = 24 * 60 * minute;
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers({ now: new Date(2026, 0, 10, 12, 0) });
  resetFileSystem();
  shell.leave();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'My phone' }),
      createDevice({ id: 'desk', displayName: 'Desk' }),
    ],
  });
});

afterEach(() => jest.useRealTimers());

const ago = (passed: number) => new Date(Date.now() - passed).toISOString();
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

async function openHistory() {
  renderWithHub(hub, <FilesScreen />);
  fireEvent.press(await screen.findByRole('tab', { name: /^Sent/ }));
  await waitFor(() =>
    expect(screen.queryByLabelText('Loading what was sent…')).not.toBeOnTheScreen(),
  );
}

test('the tab has all of them by day', async () => {
  files.arrive('old.zip', { arrivedAt: ago(day), way: 'hub', sizeBytes: 2_000 });
  files.arrive('contract.pdf', { arrivedAt: ago(5 * minute) });
  await openHistory();
  expect(screen.getByText('Today')).toBeOnTheScreen();
  expect(screen.getByText('contract.pdf')).toBeOnTheScreen();
  expect(await screen.findByText('11:55 · 1 KB · My phone → Desk, directly')).toBeOnTheScreen();
  expect(screen.getByText('Yesterday')).toBeOnTheScreen();
  expect(screen.getByText('12:00 · 2 KB · My phone → Desk, through the hub')).toBeOnTheScreen();
  expect(screen.queryByText('Open the folder for files')).toBeNull();
});

test('a hub that keeps no history has nothing to clear', async () => {
  hub.fail('get', '/file-arrivals', 404);
  await openHistory();
  expect(await screen.findByText('Nothing was sent')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Clear the list of what was sent' })).toBeNull();
});

test('a file that reaches a computer shows up by itself', async () => {
  await openHistory();
  await screen.findByText('Nothing was sent');
  await hub.connect();
  files.arrive('contract.pdf', { arrivedAt: ago(0) });
  hub.publish({ type: 'file.arrived', data: { deviceId: 'desk' } });
  expect(await screen.findByText('contract.pdf')).toBeOnTheScreen();
});

test('older ones are loaded at the end of the list', async () => {
  files.arrivalsPerPage = 2;
  for (const name of ['one', 'two', 'three']) files.arrive(name, { arrivedAt: ago(minute) });
  await openHistory();
  expect(screen.queryByText('one')).toBeNull();
  fireEvent(screen.getByTestId('query-list'), 'endReached');
  expect(await screen.findByText('one')).toBeOnTheScreen();
});

test('files that were sent together are one line', async () => {
  const group = { key: 'trip-0001', name: 'Trip', count: 3, arrived: 2 };
  files.arrive('a.jpg', { arrivedAt: ago(3 * minute), group });
  files.arrive('contract.pdf', { arrivedAt: ago(2 * minute) });
  files.arrive('b.jpg', { arrivedAt: ago(minute), group });
  await openHistory();
  expect(screen.getAllByText('Trip')).toHaveLength(1);
  const together = '11:59 · 2 of 3 files · My phone → Desk, directly';
  expect(await screen.findByText(together)).toBeOnTheScreen();
  expect(screen.getByText('contract.pdf')).toBeOnTheScreen();
  expect(screen.queryByText('a.jpg')).toBeNull();
});

test('the list is cleared after a question', async () => {
  files.arrive('contract.pdf', { arrivedAt: ago(minute) });
  await openHistory();
  press('Clear the list of what was sent');
  await screen.findByText('Clear this list?');
  press('Clear');
  expect(await screen.findByText('Nothing was sent')).toBeOnTheScreen();
  expect(files.arrivals).toHaveLength(0);
});

test('a list that could not be cleared stays', async () => {
  files.arrive('contract.pdf', { arrivedAt: ago(minute) });
  hub.fail('delete', '/file-arrivals', 500, { detail: 'the database is away' });
  await openHistory();
  press('Clear the list of what was sent');
  await screen.findByText('Clear this list?');
  press('Clear');
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  expect(screen.getByText('contract.pdf')).toBeOnTheScreen();
});

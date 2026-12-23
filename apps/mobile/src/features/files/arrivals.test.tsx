import {
  fireEvent,
  screen,
  waitFor,
  waitForElementToBeRemoved,
  within,
} from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from './files-screen';
import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeFiles } from './testing/fake-files';

jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));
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
  fireEvent.press(await screen.findByRole('button', { name: /^Sent to devices/ }));
  return within(await screen.findByTestId('arrivals-sheet'));
}

test('the screen names the last one, and the sheet all of them by day', async () => {
  files.arrive('old.zip', { arrivedAt: ago(day), way: 'hub', sizeBytes: 2_000 });
  files.arrive('contract.pdf', { arrivedAt: ago(5 * minute) });
  const sheet = await openHistory();
  expect(await screen.findByText('Last one to Desk, 5 min ago')).toBeOnTheScreen();
  expect(sheet.getByText('Today')).toBeOnTheScreen();
  expect(sheet.getByText('contract.pdf')).toBeOnTheScreen();
  expect(sheet.getByText('11:55 · 1 KB · My phone → Desk, directly')).toBeOnTheScreen();
  expect(sheet.getByText('Yesterday')).toBeOnTheScreen();
  expect(sheet.getByText('12:00 · 2 KB · My phone → Desk, through the hub')).toBeOnTheScreen();
  expect(sheet.queryByText('Open the folder for files')).toBeNull();
});

test('nothing is said while nothing was sent, and on a hub that keeps no history', async () => {
  hub.fail('get', '/file-arrivals', 404);
  files.store('a.txt', contentOf(1));
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('a.txt');
  await waitFor(() => expect(hub.countOf('get', '/file-arrivals')).toBe(1));
  expect(screen.queryByText('Sent to devices')).toBeNull();
});

test('a file that reaches a computer shows up by itself', async () => {
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('No files yet');
  await hub.connect();
  files.arrive('contract.pdf', { arrivedAt: ago(0) });
  hub.publish({ type: 'file.arrived', data: { deviceId: 'desk' } });
  expect(await screen.findByText('Last one to Desk, just now')).toBeOnTheScreen();
});

test('older ones are loaded when they are asked for', async () => {
  files.arrivalsPerPage = 2;
  for (const name of ['one', 'two', 'three']) files.arrive(name, { arrivedAt: ago(minute) });
  const sheet = await openHistory();
  expect(sheet.queryByText('one')).toBeNull();
  press('Show older ones');
  expect(await sheet.findByText('one')).toBeOnTheScreen();
  expect(sheet.queryByText('Show older ones')).toBeNull();
});

test('files that were sent together are one line', async () => {
  const group = { key: 'trip-0001', name: 'Trip', count: 3, arrived: 2 };
  files.arrive('a.jpg', { arrivedAt: ago(3 * minute), group });
  files.arrive('contract.pdf', { arrivedAt: ago(2 * minute) });
  files.arrive('b.jpg', { arrivedAt: ago(minute), group });
  const sheet = await openHistory();
  expect(sheet.getAllByText('Trip')).toHaveLength(1);
  expect(sheet.getByText('11:59 · 2 of 3 files · My phone → Desk, directly')).toBeOnTheScreen();
  expect(sheet.getByText('contract.pdf')).toBeOnTheScreen();
  expect(sheet.queryByText('a.jpg')).toBeNull();
});

test('the list is cleared after a question', async () => {
  files.arrive('contract.pdf', { arrivedAt: ago(minute) });
  await openHistory();
  press('Clear this list');
  await screen.findByText('Clear this list?');
  press('Clear');
  await waitForElementToBeRemoved(() => screen.queryAllByText('Sent to devices'));
  expect(files.arrivals).toHaveLength(0);
});

test('a list that could not be cleared stays', async () => {
  files.arrive('contract.pdf', { arrivedAt: ago(minute) });
  hub.fail('delete', '/file-arrivals', 500, { detail: 'the database is away' });
  const sheet = await openHistory();
  press('Clear this list');
  await screen.findByText('Clear this list?');
  press('Clear');
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  expect(sheet.getByText('contract.pdf')).toBeOnTheScreen();
});

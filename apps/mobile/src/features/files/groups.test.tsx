import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from './files-screen';
import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeFiles } from './testing/fake-files';
import { openTab } from './testing/open-tab';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useIsFocused: () => true,
}));
jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'device-1', displayName: 'tablet' })],
  });
});

afterEach(() => jest.useRealTimers());

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

const storeTrip = (details = {}) =>
  files.storeGroup(
    'Trip',
    [{ name: 'b10.jpg', folder: 'sea' }, { name: 'b9.jpg', folder: 'sea' }, { name: 'map.pdf' }],
    details,
  );

async function openTrip() {
  fireEvent.press(await screen.findByRole('button', { name: /^Trip, / }));
  await screen.findByText('Files sent together');
  await screen.findByRole('button', { name: /^map\.pdf/ });
}

async function confirmDeletion(question: string) {
  press('Delete');
  await screen.findByText(question);
  fireEvent.press(screen.getAllByRole('button', { name: 'Delete' }).at(-1) ?? screen.root);
}

test('what was sent together is one row, and its files are inside by folder', async () => {
  files.store('single.txt', contentOf(10));
  storeTrip();
  renderWithHub(hub, <FilesScreen />);
  expect(await screen.findByRole('button', { name: /^Trip, 3 files, 3 KB, / })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: /^single\.txt, 10 B, / })).toBeOnTheScreen();
  expect(screen.queryByText('map.pdf')).toBeNull();
  await openTrip();
  expect(screen.getByRole('heading', { name: 'sea' })).toBeOnTheScreen();
  const inside = screen
    .getAllByRole('button', { name: /\.(jpg|pdf), / })
    .map(({ props }) => String(props['aria-label']).split(',')[0]);
  expect(inside).toEqual(['map.pdf', 'b9.jpg', 'b10.jpg']);
  press(/^b9\.jpg/);
  expect(await screen.findByText('Trip/sea')).toBeOnTheScreen();
});

test('says how many files are missing', async () => {
  storeTrip({ count: 5 });
  renderWithHub(hub, <FilesScreen />);
  expect(await screen.findByRole('button', { name: /^Trip, 3 of 5 files, / })).toBeOnTheScreen();
  await openTrip();
  expect(screen.getByText('2 files did not arrive yet')).toBeOnTheScreen();
});

test('goes with one request, and with all its files', async () => {
  storeTrip();
  files.store('single.txt', contentOf(10));
  renderWithHub(hub, <FilesScreen />);
  await openTrip();
  await confirmDeletion('Delete 3 files?');
  expect(await screen.findByText('Files deleted')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Trip')).not.toBeOnTheScreen());
  expect([...files.files.values()].map(({ name }) => name)).toEqual(['single.txt']);
  expect(hub.countOf('post', '/file-deletions')).toBe(1);
  expect(hub.countOf('delete', '/files/{fileId}')).toBe(0);
});

test('a phone downloads each file of it, and shows them below its name', async () => {
  storeTrip();
  renderWithHub(hub, <FilesScreen />);
  await openTrip();
  press('Download');
  expect(await screen.findByText('3 files arrived')).toBeOnTheScreen();
  await openTab('Arrived');
  expect(await screen.findByRole('button', { name: /^map\.pdf, / })).toBeOnTheScreen();
  expect(screen.getByRole('heading', { name: 'Trip' })).toBeOnTheScreen();
});

test('a selection of files and groups is deleted together', async () => {
  storeTrip();
  files.store('single.txt', contentOf(10));
  files.store('kept.txt', contentOf(10));
  renderWithHub(hub, <FilesScreen />);
  const single = await screen.findByRole('button', { name: /^single/ });
  fireEvent(single, 'accessibilityAction', { nativeEvent: { actionName: 'choose' } });
  await screen.findByText('1 selected');
  fireEvent.press(screen.getByRole('checkbox', { name: /^Trip/ }));
  await screen.findByText('2 selected');
  await confirmDeletion('Delete 4 files?');
  expect(await screen.findByText('4 files deleted')).toBeOnTheScreen();
  expect([...files.files.values()].map(({ name }) => name)).toEqual(['kept.txt']);
});

const choose = (name: string) => fireEvent.press(screen.getByRole('radio', { name }));

test('the space of the hub leads to the largest and the oldest files, and back', async () => {
  files.store('old.txt', contentOf(100));
  files.store('large.iso', contentOf(9_000));
  files.store('small.txt', contentOf(10));
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('small.txt');
  const order = () =>
    screen
      .getAllByRole('button', { name: /^(old|large|small)/ })
      .map(({ props }) => String(props['aria-label'])[0]);
  expect(order()).toEqual(['s', 'l', 'o']);
  press(/Show the largest first$/);
  await waitFor(() => expect(order()).toEqual(['l', 'o', 's']));
  choose('Oldest');
  await waitFor(() => expect(order()).toEqual(['o', 'l', 's']));
  choose('Newest');
  await waitFor(() => expect(order()).toEqual(['s', 'l', 'o']));
});

test('a hub that cannot show the oldest first is named as older', async () => {
  files.knowsAge = false;
  files.store('old.txt', contentOf(10));
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('old.txt');
  press(/Show the largest first$/);
  await screen.findByText('old.txt');
  choose('Oldest');
  expect(await screen.findByText(/^The hub needs an update for this/)).toBeOnTheScreen();
  choose('Newest');
  expect(await screen.findByText('old.txt')).toBeOnTheScreen();
});

test('a hub from before groups shows its files as before', async () => {
  files.knowsGroups = false;
  files.store('old.txt', contentOf(10));
  files.store('older.txt', contentOf(10));
  renderWithHub(hub, <FilesScreen />);
  const old = await screen.findByRole('button', { name: /^old\.txt/ });
  fireEvent(old, 'accessibilityAction', { nativeEvent: { actionName: 'choose' } });
  await screen.findByText('1 selected');
  fireEvent.press(screen.getByRole('checkbox', { name: /^older/ }));
  await screen.findByText('2 selected');
  await confirmDeletion('Delete 2 files?');
  expect(await screen.findByText('2 files deleted')).toBeOnTheScreen();
  expect(files.files.size).toBe(0);
});

test('follows a group that grows and goes', async () => {
  const { id } = storeTrip({ count: 4 });
  renderWithHub(hub, <FilesScreen />);
  await screen.findByRole('button', { name: /^Trip, 3 of 4 files/ });
  await hub.connect();
  const last = files.store('last.jpg', contentOf(10), { groupId: id });
  hub.publish({ type: 'file.created', data: { fileId: last.id } });
  expect(await screen.findByRole('button', { name: /^Trip, 4 files/ })).toBeOnTheScreen();
  files.groups.delete(id);
  files.files.clear();
  hub.publish({ type: 'file.group.deleted', data: { groupId: id } });
  await waitFor(() => expect(screen.queryByText('Trip')).not.toBeOnTheScreen());
});

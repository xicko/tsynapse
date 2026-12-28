import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { SheetManager } from '@tsynapse/ui/sheets';
import { shareAsync } from 'expo-sharing';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from './files-screen';
import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeFiles } from './testing/fake-files';
import { openTab } from './testing/open-tab';

jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));
jest.mock('expo-sharing', () => ({ shareAsync: jest.fn(() => Promise.resolve()) }));

const hub = installFakeHub();
const longName = `${'a-very-long-name-'.repeat(10)}.mp4`;
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  jest.mocked(shareAsync).mockClear();
  files = new FakeFiles(hub);
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'device-1', displayName: 'tablet' })],
  });
});

afterEach(() => jest.useRealTimers());

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

const sheetCloses = () =>
  waitFor(() => expect(screen.queryByText('SHA-256')).not.toBeOnTheScreen());

async function confirmDelete() {
  press('Delete');
  await screen.findByText('Delete this file?');
  fireEvent.press(screen.getAllByRole('button', { name: 'Delete' }).at(-1) ?? screen.root);
}

async function openFile(name = 'film.mp4', content = contentOf(3_000)) {
  const file = files.store(name, content);
  renderWithHub(hub, <FilesScreen />);
  fireEvent.press(await screen.findByRole('button', { name: new RegExp(`^${name}, `) }));
  await screen.findByRole('button', { name: 'Download' });
  await waitFor(() => expect(hub.countOf('get', '/files/{fileId}')).toBe(1));
  return file;
}

test('shows the whole name, the device it came from and the hash', async () => {
  const file = await openFile(longName);
  expect(screen.getAllByText(longName)).toHaveLength(2);
  expect(await screen.findByText('tablet')).toBeOnTheScreen();
  expect(screen.getByText(file.sha256)).toBeOnTheScreen();
});

test('downloads a file, then offers to open or share it from this device', async () => {
  await openFile();
  press('Download');
  expect(await screen.findByText('1 file arrived')).toBeOnTheScreen();
  await sheetCloses();
  await openTab('Arrived');
  fireEvent.press(await screen.findByRole('button', { name: /^film\.mp4, / }));
  await waitFor(() =>
    expect(shareAsync).toHaveBeenCalledWith(
      expect.stringMatching(/\/finished\/film\.mp4$/),
      expect.objectContaining({ mimeType: 'application/octet-stream' }),
    ),
  );
  jest.mocked(shareAsync).mockRejectedValueOnce(new Error('no app'));
  fireEvent.press(screen.getByRole('button', { name: /^film\.mp4, / }));
  expect(await screen.findByText('Could not share the file.')).toBeOnTheScreen();
});

test('asks before it deletes, and removes the file from the list', async () => {
  await openFile();
  press('Delete');
  await screen.findByText('Delete this file?');
  press('Cancel');
  await waitFor(() => expect(screen.queryByText('Delete this file?')).not.toBeOnTheScreen());
  expect(files.files.size).toBe(1);
  await confirmDelete();
  expect(await screen.findByText('File deleted')).toBeOnTheScreen();
  expect(files.files.size).toBe(0);
  expect(await screen.findByText('No files yet')).toBeOnTheScreen();
  await sheetCloses();
});

test('a file that another device deleted meanwhile counts as deleted', async () => {
  await openFile();
  files.files.clear();
  await confirmDelete();
  expect(await screen.findByText('File deleted')).toBeOnTheScreen();
  await sheetCloses();
});

test('a refused delete says why and keeps the file', async () => {
  await openFile();
  hub.fail('delete', '/files/{fileId}', 503, { detail: 'the files directory is not available' });
  await confirmDelete();
  expect(await screen.findByText('the files directory is not available')).toBeOnTheScreen();
  expect(screen.getAllByText('film.mp4').length).toBeGreaterThan(0);
});

test('a file that is gone says so', async () => {
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('No files yet');
  act(() => void SheetManager.show('file-sheet', { payload: { fileId: 'gone' } }));
  expect(await screen.findByText('This file no longer exists')).toBeOnTheScreen();
});

test('an open file that is deleted elsewhere changes to gone', async () => {
  const file = await openFile();
  await hub.connect();
  files.files.clear();
  hub.publish({ type: 'file.deleted', data: { fileId: file.id } });
  expect(await screen.findByText('This file no longer exists')).toBeOnTheScreen();
});

test('a file that cannot be loaded offers another try', async () => {
  hub.fail('get', '/files/{fileId}', 500, { detail: 'the database is away' });
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('No files yet');
  const file = files.store('late.txt', contentOf(1));
  act(() => void SheetManager.show('file-sheet', { payload: { fileId: file.id } }));
  expect(await screen.findByText('Could not load this file')).toBeOnTheScreen();
  hub.respond('get', '/files/{fileId}', () => json(200, file));
  fireEvent.press(screen.getByText('Retry'));
  expect(await screen.findByText('late.txt')).toBeOnTheScreen();
});

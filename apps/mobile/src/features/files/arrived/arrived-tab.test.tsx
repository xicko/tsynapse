import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { NativeTransfer } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from '../files-screen';
import { FakeFiles } from '../testing/fake-files';
import { calls, fakePhone } from '../testing/fake-native-transfers';
import { useSeenArrivalsStore } from './seen-arrivals';

jest.mock('tsynapse-native', () => jest.requireActual<object>('../testing/fake-native-transfers'));
jest.mock('../transfers/create-engine', () =>
  jest.requireActual<object>('../transfers/create-engine.android.ts'),
);

const hub = installFakeHub();
const savedUri = 'content://media/external_primary/images/media/1';

function arrived(id: string, name: string, change: Partial<NativeTransfer> = {}) {
  const saved = { savedUri, savedIn: 'Download/tsynapse' };
  const sizes = { sizeBytes: 1_500, doneBytes: 1_500 };
  const what = { id, name, hubUrl: hub.url, startedAt: Date.now() } as const;
  return { ...what, ...saved, ...sizes, kind: 'download', phase: 'finished', ...change } as const;
}

const shows = (...transfers: readonly Partial<NativeTransfer>[]) =>
  act(() => fakePhone.shows(...transfers.map((one) => ({ hubUrl: hub.url, ...one }))));

const row = (name: RegExp) => screen.getByRole('button', { name });
const tab = (name: string) => screen.getByRole('tab', { name });
const choose = (name: RegExp, action: string) =>
  fireEvent(row(name), 'accessibilityAction', { nativeEvent: { actionName: action } });

let files: FakeFiles;

beforeEach(() => {
  fakePhone.reset();
  files = new FakeFiles(hub);
  act(() => useSeenArrivalsStore.getState().see([]));
});

async function openFiles() {
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('No files yet');
}

async function openArrived() {
  await openFiles();
  fireEvent.press(screen.getByRole('tab', { name: /^Arrived/ }));
}

test('one low line leads to what arrived, and it is new only until somebody looked', async () => {
  await openFiles();
  expect(tab('Arrived')).toBeOnTheScreen();
  shows(arrived('download-1', 'a.jpg'), arrived('download-2', 'b.pdf'));
  expect(screen.getByRole('tab', { name: 'Arrived, 2' })).toBeOnTheScreen();
  expect(screen.queryByText('a.jpg')).toBeNull();

  fireEvent.press(row(/^2 files arrived/));
  expect(await screen.findByText('a.jpg')).toBeOnTheScreen();
  expect(screen.getByText('b.pdf')).toBeOnTheScreen();
  expect(tab('Arrived')).toBeSelected();

  fireEvent.press(tab('Files'));
  await screen.findByText('No files yet');
  expect(screen.queryByText('2 files arrived')).toBeNull();
  shows(arrived('download-1', 'a.jpg'), arrived('download-3', 'c.zip'));
  expect(await screen.findByText('1 file arrived')).toBeOnTheScreen();
});

test('a press opens a file, and the menu has the rest', async () => {
  await openArrived();
  shows(arrived('download-1', 'photo.jpg'));
  expect(screen.getByText('1.5 KB · now · Download/tsynapse')).toBeOnTheScreen();
  fireEvent.press(row(/^photo\.jpg/));
  await waitFor(() => expect(calls.open).toHaveBeenCalledWith('download-1'));
  choose(/^photo\.jpg/, 'share');
  await waitFor(() => expect(calls.share).toHaveBeenCalledWith('download-1'));
  choose(/^photo\.jpg/, 'remove');
  expect(calls.cancel).toHaveBeenCalledWith(['download-1']);
  fakePhone.fails('ERR_FILE_MISSING');
  fireEvent.press(row(/^photo\.jpg/));
  expect(await screen.findByText('The file is no longer on this phone.')).toBeOnTheScreen();
});

test('one press clears all of them, and asks only when a file would be lost', async () => {
  await openArrived();
  shows(arrived('download-1', 'a.jpg'), arrived('download-2', 'b.pdf'));
  const clear = { name: 'Clear all files that arrived' };
  fireEvent.press(screen.getByRole('button', clear));
  expect(calls.cancel).toHaveBeenCalledWith(['download-1', 'download-2']);

  shows(arrived('download-1', 'a.jpg'), arrived('download-3', 'only-here.txt', { savedUri: null }));
  fireEvent.press(screen.getByRole('button', clear));
  expect(await screen.findByText('Remove this file?')).toBeOnTheScreen();
  expect(calls.cancel).toHaveBeenCalledTimes(1);
  fireEvent.press(screen.getByRole('button', { name: 'Remove' }));
  await waitFor(() => expect(calls.cancel).toHaveBeenCalledWith(['download-1', 'download-3']));
});

test('files that came together stand below their name, also while others still come', async () => {
  await openArrived();
  const group = { key: 'trip', name: 'Trip', count: 2, sizeBytes: 3_000, fromFolder: true };
  const moving = { phase: 'moving', phaseBytes: 750, savedUri: null, savedIn: null } as const;
  shows(
    arrived('download-1', 'a.jpg', { group }),
    arrived('download-2', 'b.jpg', { group, ...moving }),
    arrived('download-3', 'alone.pdf'),
  );
  expect(screen.getByText(/^Downloading, 1 of 2 files/)).toBeOnTheScreen();
  expect(screen.getByText('a.jpg')).toBeOnTheScreen();
  expect(screen.getByText('alone.pdf')).toBeOnTheScreen();
  expect(screen.queryByText('b.jpg')).toBeNull();
  shows(arrived('download-1', 'a.jpg', { group }), arrived('download-2', 'b.jpg', { group }));
  expect(await screen.findByText('b.jpg')).toBeOnTheScreen();
  expect(screen.queryByRole('progressbar')).toBeNull();
});

test('the line tells of what moves first, and of trouble before anything else', async () => {
  await openFiles();
  const upload = { id: 'upload-1', kind: 'upload', name: 'film.mp4', sizeBytes: 1_000 } as const;
  shows(arrived('download-1', 'a.jpg'), { ...upload, phase: 'moving', phaseBytes: 430 });
  expect(screen.getByText('Sending film.mp4, 43%')).toBeOnTheScreen();
  expect(screen.getByRole('tab', { name: 'Sent, 1' })).toBeOnTheScreen();
  shows(arrived('download-1', 'a.jpg'), { ...upload, phase: 'paused', doneBytes: 430 });
  expect(screen.getByText('Paused: film.mp4, 43%')).toBeOnTheScreen();
  shows(arrived('download-1', 'a.jpg'), { ...upload, phase: 'needs-file' });
  fireEvent.press(row(/^1 file needs your help/));
  expect(await screen.findByRole('button', { name: 'Choose film.mp4 again' })).toBeOnTheScreen();
});

test('a history that cannot be loaded says so, also below a file that is being sent', async () => {
  hub.fail('get', '/file-arrivals', 500, { detail: 'the database is away' });
  await openFiles();
  fireEvent.press(tab('Sent'));
  const upload = { id: 'upload-1', kind: 'upload', name: 'film.mp4', sizeBytes: 1_000 } as const;
  shows({ ...upload, phase: 'moving', phaseBytes: 430 });
  expect(
    await screen.findByText('Could not load what was sent', undefined, { timeout: 15_000 }),
  ).toBeOnTheScreen();
  expect(screen.getByRole('progressbar', { name: 'Progress of film.mp4' })).toBeOnTheScreen();
  expect(screen.getByText('Retry')).toBeOnTheScreen();
});

test('a sent file is there once, also when the clock of the phone is ahead', async () => {
  const hour = 60 * 60_000;
  files.arrive('film.mp4', { sizeBytes: 1_000, arrivedAt: new Date().toISOString() });
  await openFiles();
  const upload = { id: 'upload-1', kind: 'upload', name: 'film.mp4', sizeBytes: 1_000 } as const;
  const sent = {
    phase: 'finished',
    way: 'direct',
    recipientId: 'desk',
    recipientName: 'Desk',
  } as const;
  shows({ ...upload, ...sent, startedAt: Date.now() + hour });
  fireEvent.press(tab('Sent'));
  expect(await screen.findByText('Today')).toBeOnTheScreen();
  expect(screen.getAllByText('film.mp4')).toHaveLength(1);
  shows({ ...upload, ...sent, way: 'hub', startedAt: Date.now() });
  expect(await screen.findByText('On the hub. Desk takes it from there.')).toBeOnTheScreen();
  expect(screen.getAllByText('film.mp4')).toHaveLength(2);
});

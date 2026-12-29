import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerJob, ExplorerPlace, Node } from '@tsynapse/api';

import { contentOf } from '@/features/files/testing/content';
import { resetFileSystem } from '@/features/files/testing/engine-harness';
import { FakeComputer } from '@/features/files/testing/fake-computer';
import { FakeFiles } from '@/features/files/testing/fake-files';
import { nextPick } from '@/features/files/testing/fake-picker';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('expo-document-picker', () =>
  jest.requireActual<object>('@/features/files/testing/fake-picker'),
);
jest.mock('@/features/files/on-device/native-digest', () =>
  jest.requireActual<object>('@/features/files/testing/fake-digest'),
);

const hub = installFakeHub();
let files: FakeFiles;
let computer: FakeComputer;

const home: ExplorerPlace = { id: 'home', kind: 'home', state: 'ready', can: ['write'] };
const laptop: Node = {
  id: 'laptop',
  name: 'laptop.example.test',
  displayName: 'laptop',
  os: 'linux',
  arch: 'amd64',
  version: '1',
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
  capabilities: ['files'],
  withheldCapabilities: [],
};
const folderWith = (...items: ExplorerEntry[]) =>
  hub.answer('get', '/explorer/entries', { items, total: items.length, mark: 'm', canWrite: true });
const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const asked = () =>
  hub.requests.filter(({ path }) => path === '/explorer/expected-files').map(({ body }) => body);

beforeEach(() => {
  resetPhone();
  resetFileSystem();
  files = new FakeFiles(hub);
  computer = new FakeComputer(hub);
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'phone',
    deviceName: 'phone.example.test',
    hubId: '0198c1a2-0000-7000-8000-0000000000a1',
  });
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/nodes', { items: [laptop] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/jobs', { items: [] });
  hub.answer('get', '/explorer/places', { items: [home] });
  folderWith({ name: 'a.txt', kind: 'file' });
});

const openFolder = () => openApp(hub, '/storage/browse?on=laptop&place=home&path=Trips');

async function choosePhoto() {
  await press('Add');
  await press('Upload files');
  expect(await screen.findByText('To Trips')).toBeOnTheScreen();
  nextPick('photo.jpg', contentOf(100));
  await press('Choose files');
  await screen.findByText('photo.jpg');
}

test('the computer hears where a file goes before it is sent, and the folder shows it', async () => {
  hub.answer('post', '/explorer/expected-files', undefined);
  await openFolder();
  await choosePhoto();
  await press('Upload');
  await waitFor(() => expect(computer.stored).toHaveLength(1));
  expect(asked()).toEqual([
    { to: { deviceId: 'laptop', placeId: 'home', path: 'Trips' }, keys: [computer.keys[0]] },
  ]);
  expect(files.uploads.size).toBe(0);

  folderWith({ name: 'photo.jpg', kind: 'file' });
  const moved: ExplorerJob = {
    ...{ id: 'job-1', deviceId: 'laptop', kind: 'move', state: 'done', names: ['photo.jpg'] },
    ...{ itemCount: 1, doneFiles: 1, doneBytes: 100, problems: [], problemCount: 0 },
    ...{ canUndo: true, startedAt: '2026-01-02T03:04:05Z' },
  };
  hub.answer('get', '/explorer/jobs', { items: [moved] });
  act(() =>
    hub.publish({ type: 'explorer.job.updated', data: { deviceId: 'laptop', jobId: 'job-1' } }),
  );
  expect(await screen.findByRole('button', { name: /^photo\.jpg/ })).toBeOnTheScreen();
});

test('a file that takes long shows how far it is where it goes', async () => {
  const gate = createGate();
  computer.beforeAppend = gate.pass;
  hub.answer('post', '/explorer/expected-files', undefined);
  await openFolder();
  await choosePhoto();
  await press('Upload');
  expect(await screen.findByText('Sending photo.jpg, 0%')).toBeOnTheScreen();
  expect(screen.getByText('To laptop')).toBeOnTheScreen();
  act(() => gate.open());
  await waitFor(() => expect(computer.stored).toHaveLength(1));
  await waitFor(() => expect(screen.queryByText(/^Sending photo/)).not.toBeOnTheScreen());
});

test('when the folder takes nothing, the sheet says why and nothing is sent', async () => {
  hub.fail('post', '/explorer/expected-files', 403, {
    type: 'urn:tsynapse:explorer:denied',
    detail: 'this disk can only be read',
  });
  await openFolder();
  await choosePhoto();
  await press('Upload');
  expect(await screen.findByText('This disk can only be read.')).toBeOnTheScreen();
  expect(screen.getByText('photo.jpg')).toBeOnTheScreen();
  expect(computer.keys).toEqual([]);
  expect(files.uploads.size).toBe(0);
});

test('a computer that receives no files offers only the new folder', async () => {
  hub.answer('get', '/nodes', { items: [{ ...laptop, capabilities: [] }] });
  await openFolder();
  await press('New folder');
  expect(await screen.findByLabelText('Name')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Add' })).not.toBeOnTheScreen();
});

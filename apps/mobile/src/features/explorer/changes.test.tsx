import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerJob, ExplorerPlace } from '@tsynapse/api';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { useFolderLookStore } from './folder-look';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const home: ExplorerPlace = { id: 'home', kind: 'home', state: 'ready', can: ['write'] };
const folder = (name: string): ExplorerEntry => ({ name, kind: 'folder' });
const file = (name: string): ExplorerEntry => ({ name, kind: 'file', sizeBytes: 1_500 });

const row = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await row(name));
const pageOf = (path = '') => `/storage/browse?on=laptop&place=home&path=${path}`;

function offerFolders(folders: Readonly<Record<string, readonly ExplorerEntry[]>>) {
  hub.answer('get', '/explorer/entries', ({ query }: FakeRequest) => {
    const items = [...(folders[query['path'] ?? ''] ?? [])];
    return { items, total: items.length, mark: 'as-it-is', canWrite: true };
  });
}

beforeEach(() => {
  resetPhone();
  act(() => useFolderLookStore.getState().change({ sort: 'name', view: 'list', hidden: false }));
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/jobs', { items: [] });
  hub.answer('get', '/explorer/places', { items: [home] });
});

afterEach(restoreWindow);

const jobOf = (more: Partial<ExplorerJob> = {}): ExplorerJob => ({
  id: 'job-1',
  deviceId: 'laptop',
  kind: 'trash',
  state: 'running',
  names: ['old.txt'],
  itemCount: 1,
  doneFiles: 0,
  doneBytes: 0,
  problems: [],
  problemCount: 0,
  canUndo: false,
  startedAt: '2026-01-01T00:00:00Z',
  ...more,
});

const openLastChanges = async () => {
  await press('Sorted by Name. Change');
  fireEvent.press(await screen.findByText('Last changes'));
};

const tellAboutTheJob = () => {
  jest.advanceTimersByTime(1);
  hub.publish({ type: 'explorer.job.updated', data: { deviceId: 'laptop', jobId: 'job-1' } });
};

const chosen = (name: string | RegExp) => screen.findByRole('checkbox', { name });
const bodies = (path: string) =>
  hub.requests
    .filter((sent) => sent.method === 'POST' && sent.path === path)
    .map(({ body }) => body);

async function choose(name: string) {
  fireEvent(await row(new RegExp(`^${name}`)), 'longPress');
  await press('Select');
  await screen.findByText('1 selected');
}

test('what goes to the trash can be brought back', async () => {
  const withTrash: ExplorerPlace = { ...home, can: ['write', 'trash'] };
  hub.answer('get', '/explorer/places', { items: [withTrash] });
  offerFolders({ '': [file('old.txt'), file('new.txt')] });
  hub.answer('post', '/explorer/jobs', jobOf());
  hub.answer('get', '/explorer/jobs', { items: [jobOf({ state: 'done', canUndo: true })] });
  const back = jobOf({ id: 'job-2', state: 'done' });
  hub.answer('post', '/explorer/jobs/{jobId}/undo', back);
  await openApp(hub, pageOf());
  await choose('old.txt');
  fireEvent.press(await chosen(/^new\.txt/));
  expect(await screen.findByText('2 selected')).toBeOnTheScreen();
  offerFolders({ '': [] });
  await press('Move to the trash');
  await waitFor(() => expect(bodies('/explorer/jobs')).toHaveLength(1));
  tellAboutTheJob();
  expect(await screen.findByText('1 item is in the trash')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([
    { kind: 'trash', items: [{ path: 'old.txt' }, { path: 'new.txt' }] },
  ]);
  expect(await screen.findByText('This folder is empty')).toBeOnTheScreen();

  const [first] = await screen.findAllByRole('button', { name: 'Undo' });
  if (first) fireEvent.press(first);
  expect(await screen.findByText('1 item is back')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByRole('button', { name: 'Undo' })).not.toBeOnTheScreen());
});

test.each([
  ['copy', '1 item copied', 'Undone'],
  ['move', '1 item moved', '1 item is back'],
  ['trash', '1 item is in the trash', '1 item is back'],
] as const)('a %s from before is undone from the last changes', async (kind, did, undone) => {
  offerFolders({ '': [file('new.txt')] });
  hub.answer('get', '/explorer/jobs', { items: [jobOf({ kind, state: 'done', canUndo: true })] });
  hub.answer('post', '/explorer/jobs/{jobId}/undo', jobOf({ id: 'job-2', state: 'done' }));
  await openApp(hub, pageOf());
  await openLastChanges();
  expect(await screen.findByText(did)).toBeOnTheScreen();
  expect(screen.getByText(/ · old\.txt$/)).toBeOnTheScreen();
  await press(`Undo: ${did}`);
  expect(await screen.findByText(undone)).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText(did)).not.toBeOnTheScreen());
});

test('of several jobs an older one is undone, too', async () => {
  offerFolders({ '': [file('new.txt')] });
  const ended = { state: 'done', canUndo: true } as const;
  hub.answer('get', '/explorer/jobs', {
    items: [
      jobOf({ ...ended, kind: 'copy', endedAt: '2026-01-01T00:01:00Z' }),
      jobOf({ ...ended, id: 'job-2', endedAt: '2026-01-01T00:02:00Z' }),
      jobOf({ id: 'job-3', kind: 'move', state: 'done', endedAt: '2026-01-01T00:03:00Z' }),
    ],
  });
  hub.answer('post', '/explorer/jobs/{jobId}/undo', jobOf({ id: 'job-4', state: 'done' }));
  await openApp(hub, pageOf());
  await openLastChanges();
  expect(await row('Undo: 1 item is in the trash')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /1 item moved/ })).not.toBeOnTheScreen();
  await press('Undo: 1 item copied');
  expect(await screen.findByText('Undone')).toBeOnTheScreen();
  expect(hub.requests.filter(({ path }) => path === '/explorer/jobs/job-1/undo')).toHaveLength(1);
});

test('what cannot be undone any more says so and goes away', async () => {
  offerFolders({ '': [file('new.txt')] });
  hub.answer('get', '/explorer/jobs', { items: [jobOf({ state: 'done', canUndo: true })] });
  hub.fail('post', '/explorer/jobs/{jobId}/undo', 404);
  await openApp(hub, pageOf());
  await openLastChanges();
  const button = 'Undo: 1 item is in the trash';
  expect(await row(button)).toBeOnTheScreen();
  hub.answer('get', '/explorer/jobs', { items: [] });
  await press(button);
  expect(await screen.findByText('Nothing was brought back')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByRole('button', { name: button })).not.toBeOnTheScreen());
});

test('without a trash it asks, and a long folder goes as a whole but for some', async () => {
  hub.answer('get', '/explorer/entries', {
    items: [file('a.txt'), file('b.txt')],
    total: 9_000,
    nextCursor: 'more',
    mark: 'as-it-is',
    canWrite: true,
  });
  hub.answer(
    'post',
    '/explorer/jobs',
    jobOf({ kind: 'delete', state: 'failed', itemCount: 8_999, problemCount: 1 }),
  );
  await openApp(hub, pageOf());
  await choose('a.txt');
  await press('Select all');
  fireEvent.press(await chosen(/^b\.txt/));
  expect(await screen.findByText('8999 selected')).toBeOnTheScreen();
  await press('Delete');
  expect(await screen.findByText('Delete 8,999 items?')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toHaveLength(0);
  const answers = screen.getAllByRole('button', { name: 'Delete' });
  const sure = answers.at(-1);
  if (sure) fireEvent.press(sure);
  expect(await screen.findByText('Nothing was deleted')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([
    { kind: 'delete', allIn: { placeId: 'home', path: '', except: ['b.txt'], mark: 'as-it-is' } },
  ]);
});

test('a name that is taken is told at the field', async () => {
  offerFolders({ '': [file('a.txt')] });
  hub.fail('post', '/explorer/renames', 409, {
    type: 'urn:tsynapse:explorer:exists',
    detail: 'the name is taken',
  });
  await openApp(hub, pageOf());
  fireEvent(await row(/^a\.txt/), 'longPress');
  await press('Rename');
  const field = await screen.findByLabelText('Name');
  fireEvent.changeText(field, 'b.txt');
  await press('Save');
  expect(await screen.findByText('This name is taken here.')).toBeOnTheScreen();
  hub.answer('post', '/explorer/renames', file('b.txt'));
  await press('Save');
  expect(await screen.findByText('Renamed')).toBeOnTheScreen();
  expect(bodies('/explorer/renames').at(-1)).toMatchObject({
    at: { path: 'a.txt' },
    name: 'b.txt',
  });
});

test('what may only be read can be copied, and nothing else', async () => {
  hub.answer('get', '/explorer/places', { items: [{ ...home, can: [] }] });
  offerFolders({ '': [file('a.txt')] });
  await openApp(hub, pageOf());
  fireEvent(await row(/^a\.txt/), 'longPress');
  expect(await row('Details')).toBeOnTheScreen();
  expect(await row('Copy')).toBeOnTheScreen();
  for (const name of ['Rename', 'Move', 'Delete']) {
    expect(screen.queryByRole('button', { name })).not.toBeOnTheScreen();
  }
  expect(screen.queryByRole('button', { name: 'New folder' })).toBeNull();
});

const withBoth = (path = '') =>
  `/storage?tab=browse&on=laptop&place=home&path=&on2=laptop&place2=home&path2=${path}&side=2`;

test('what is copied is put into another folder, and a taken name asks', async () => {
  offerFolders({ '': [folder('Trips'), file('a.jpg')], Trips: [file('b.jpg')] });
  const question = { name: 'a.jpg', here: file('a.jpg'), there: file('a.jpg') };
  const copy = jobOf({ kind: 'copy', names: ['a.jpg'], state: 'asks', question });
  hub.answer('post', '/explorer/jobs', jobOf({ kind: 'copy' }));
  hub.answer('get', '/explorer/jobs', { items: [copy] });
  await openApp(hub, pageOf());
  await choose('a.jpg');
  await press('Copy');
  expect(await screen.findByText('From Home')).toBeOnTheScreen();
  await press('Trips');
  await row(/^b\.jpg/);
  await press('Copy here');
  await waitFor(() => expect(bodies('/explorer/jobs')).toHaveLength(1));
  tellAboutTheJob();
  expect(await screen.findByText('This name is there already')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([
    { kind: 'copy', items: [{ path: 'a.jpg' }], to: { path: 'Trips' }, whenThere: 'ask' },
  ]);

  hub.answer('post', '/explorer/jobs/{jobId}/answers', jobOf({ kind: 'copy' }));
  hub.answer('get', '/explorer/jobs', { items: [jobOf({ kind: 'copy', state: 'done' })] });
  await press('Keep both');
  tellAboutTheJob();
  expect(await screen.findByText('1 item copied')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs/job-1/answers')).toEqual([{ whenThere: 'both', forAll: false }]);
  expect(screen.queryByText('From Home')).not.toBeOnTheScreen();
});

test('nothing is moved into the folder where it is, and it goes to the other side', async () => {
  resizeWindow(1440);
  offerFolders({ '': [folder('Trips'), file('a.jpg')], Trips: [file('b.jpg')] });
  hub.answer('get', '/explorer/jobs', { items: [] });
  hub.answer('post', '/explorer/jobs', jobOf({ kind: 'move', state: 'done' }));
  await openApp(hub, withBoth('Trips'));
  await row(/^b\.jpg/);
  await choose('a.jpg');
  await press('Move');
  expect(await screen.findByText('To move, open another folder')).toBeOnTheScreen();
  await press('Move here');
  expect(await screen.findByText('1 item moved')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([{ kind: 'move', to: { path: 'Trips' } }]);
});

test('work that lasts shows how far it is, and stops', async () => {
  offerFolders({ '': [file('a.jpg')] });
  const running = jobOf({ kind: 'copy', itemCount: 3, doneBytes: 1_000, bytes: 4_000 });
  hub.answer('get', '/explorer/jobs', { items: [running] });
  hub.answer('delete', '/explorer/jobs/{jobId}', undefined);
  await openApp(hub, pageOf());
  expect(await screen.findByText('Copying 3 items')).toBeOnTheScreen();
  expect(await screen.findByText('1 KB of 4 KB')).toBeOnTheScreen();
  hub.answer('get', '/explorer/jobs', { items: [{ ...running, state: 'stopped' }] });
  await press('Stop');
  await waitFor(() => expect(screen.queryByText('Copying 3 items')).not.toBeOnTheScreen());
});

const packs: ExplorerPlace = { ...home, can: ['write', 'zip'] };

test('what is chosen goes into a zip named after the folder, and that can be undone', async () => {
  hub.answer('get', '/explorer/places', { items: [packs] });
  offerFolders({ Trips: [file('a.jpg'), folder('b')] });
  hub.answer(
    'post',
    '/explorer/jobs',
    jobOf({ kind: 'zip', itemCount: 2, state: 'done', canUndo: true }),
  );
  const back = jobOf({ id: 'job-2', kind: 'zip', state: 'done' });
  hub.answer('post', '/explorer/jobs/{jobId}/undo', back);
  await openApp(hub, pageOf('Trips'));
  await choose('a.jpg');
  await press('More');
  await press('Select all');
  expect(await screen.findByText('2 selected')).toBeOnTheScreen();
  await press('More');
  expect(screen.queryByRole('button', { name: 'Unpack' })).not.toBeOnTheScreen();
  await press('Make a zip');
  expect(await screen.findByText('2 items packed')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([
    {
      kind: 'zip',
      items: [{ path: 'Trips/a.jpg' }, { path: 'Trips/b' }],
      to: { placeId: 'home', path: 'Trips' },
      name: 'Trips.zip',
    },
  ]);
  expect(screen.queryByText('2 selected')).not.toBeOnTheScreen();
  await press('Undo');
  expect(await screen.findByText('Undone')).toBeOnTheScreen();
});

test('a zip is unpacked where it lies, and what stays out is told', async () => {
  hub.answer('get', '/explorer/places', { items: [packs] });
  offerFolders({ '': [file('plans.zip')] });
  const path = 'plans.zip/link';
  const reason = 'a link in a zip can lead anywhere, so it was left out';
  const problems = [{ path, code: 'denied', reason }] satisfies ExplorerJob['problems'];
  const ended = jobOf({ kind: 'unzip', state: 'done', problems, problemCount: 1 });
  hub.answer('get', '/explorer/entry', { ...file('plans.zip'), folder: '/home/someone' });
  hub.answer('post', '/explorer/jobs', ended);
  await openApp(hub, pageOf());
  await press(/^plans\.zip/);
  await press('Unpack');
  expect(await screen.findByText('1 item was left out')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([
    { kind: 'unzip', items: [{ path: 'plans.zip' }], to: { path: '' } },
  ]);
});

test.each([
  ['zip', 'Could not make the zip', 'No zip was made.'],
  ['unzip', '“plans.zip” was not unpacked', 'What was finished stays.'],
] as const)('%s that fails or is stopped says so', async (kind, failed, left) => {
  hub.answer('get', '/explorer/places', { items: [packs] });
  offerFolders({ '': [file('plans.zip')] });
  const label = kind === 'zip' ? 'Make a zip' : 'Unpack';
  const reason = 'it is locked with a password';
  const problems = [
    { path: 'plans.zip', code: 'unsupported', reason },
  ] satisfies ExplorerJob['problems'];
  const names = ['plans.zip'];
  hub.answer(
    'post',
    '/explorer/jobs',
    jobOf({ kind, names, state: 'failed', problems, problemCount: 1 }),
  );
  await openApp(hub, pageOf());
  fireEvent(await row(/^plans\.zip/), 'longPress');
  await press(label);
  expect(await screen.findByText(failed)).toBeOnTheScreen();
  expect(await screen.findByText(/locked with a password/)).toBeOnTheScreen();
  hub.answer('post', '/explorer/jobs', jobOf({ kind, state: 'stopped' }));
  fireEvent(await row(/^plans\.zip/), 'longPress');
  await press(label);
  expect(await screen.findByText(left)).toBeOnTheScreen();
});

test.each([
  ['two folders are joined', folder('a'), 'Join the folders'],
  ['a file never takes the place of a folder', file('a'), undefined],
])('%s', async (_, arrives, wanted) => {
  const question = { name: 'a', here: arrives, there: folder('a') };
  hub.answer('get', '/explorer/jobs', {
    items: [jobOf({ kind: 'copy', state: 'asks', question })],
  });
  offerFolders({ '': [folder('a')] });
  await openApp(hub, pageOf());
  await press('Choose');
  expect(await row('Keep both')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Replace' })).not.toBeOnTheScreen();
  const joining = screen.queryByRole('button', { name: 'Join the folders' });
  expect(joining === null).toBe(wanted === undefined);
});

test('a folder that does not know its running work says so, and asks again', async () => {
  offerFolders({ '': [folder('Trips')] });
  hub.fail('get', '/explorer/jobs', 500);
  await openApp(hub, pageOf());
  expect(await screen.findByText('Did not load: what is being copied or moved')).toBeOnTheScreen();
  expect(await row(/^Trips/)).toBeOnTheScreen();
  hub.answer('get', '/explorer/jobs', { items: [] });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await waitFor(() => expect(screen.queryByText(/^Did not load/)).not.toBeOnTheScreen());
});

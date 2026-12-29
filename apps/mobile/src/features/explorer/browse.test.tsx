import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerJob, ExplorerPlace } from '@tsynapse/api';

import { installFakeHub, json, problem, type FakeRequest } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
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
const listed = () => hub.requests.filter(({ path }) => path === '/explorer/entries');

function offerFolders(folders: Readonly<Record<string, readonly ExplorerEntry[]>>) {
  hub.answer('get', '/explorer/entries', ({ query }: FakeRequest) => {
    const items = [...(folders[query['path'] ?? ''] ?? [])];
    return { items, total: items.length, mark: 'as-it-is', canWrite: true };
  });
}

function refuse(status: number, code: string, detail = 'said the computer') {
  hub.fail('get', '/explorer/entries', status, { type: `urn:tsynapse:explorer:${code}`, detail });
}

beforeEach(() => {
  resetPhone();
  act(() => useFolderLookStore.getState().change({ sort: 'name', view: 'list', hidden: false }));
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/places', { items: [home] });
});

afterEach(restoreWindow);

test('each folder is a page, and the path leads back up', async () => {
  phone.places = [{ id: 'storage', kind: 'storage', state: 'ready', can: [] }];
  phone.folders = { '': [folder('Trips')], Trips: [folder('Lake')], 'Trips/Lake': [file('a.jpg')] };
  const app = await openApp(hub, '/storage?tab=browse');
  await press(/^Storage/);
  await press('Trips');
  await press('Lake');
  expect(await row(/^a\.jpg, 1\.5 KB/)).toBeOnTheScreen();
  expect(app.getSearchParams()).toMatchObject({ on: 'here', path: 'Trips/Lake' });

  await press('Storage');
  expect(await row('Trips')).toBeOnTheScreen();
  await waitFor(() => expect(app.getSearchParams()['path']).toBeUndefined());
  await press('Places');
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
  expect(await row(/^Storage/)).toBeOnTheScreen();
});

test('in a wide window the folder stands beside the places', async () => {
  resizeWindow(1440);
  offerFolders({ '': [folder('100% sure')], '100% sure': [file('b.txt')] });
  const app = await openApp(hub, pageOf());
  await press('100% sure');
  expect(await row(/^b\.txt/)).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/storage');
  expect(app.getSearchParams()).toMatchObject({ tab: 'browse', path: '100% sure' });
});

test('two folders stand side by side, and each goes its own way', async () => {
  resizeWindow(1440);
  offerFolders({ '': [folder('Trips'), folder('Bills')], Bills: [file('may.pdf')] });
  const app = await openApp(hub, `/storage?tab=browse&on=laptop&place=home&path=`);
  await press('Show a second folder');
  await waitFor(() => expect(screen.getAllByRole('button', { name: 'Bills' })).toHaveLength(2));
  expect(screen.queryByRole('button', { name: 'Show a second folder' })).toBeNull();

  const [, inSecond] = screen.getAllByRole('button', { name: 'Bills' });
  if (inSecond) fireEvent.press(inSecond);
  expect(await row(/^may\.pdf/)).toBeOnTheScreen();
  expect(await row('Trips')).toBeOnTheScreen();
  expect(app.getSearchParams()).toMatchObject({ place: 'home', path2: 'Bills', side: '2' });
});

test('on a phone the last folder of another place is one menu away', async () => {
  const disk: ExplorerPlace = { ...home, id: 'disk:backup', kind: 'disk', name: 'Backup' };
  hub.answer('get', '/explorer/places', { items: [home, disk] });
  offerFolders({ Trips: [file('lake.jpg')] });
  const app = await openApp(hub, pageOf('Trips'));
  await row(/^lake\.jpg/);
  await press('Other places');
  await press(/^Backup/);
  await waitFor(() => expect(app.getSearchParams()['place']).toBe('disk:backup'));
  await press('Other places');
  await press(/^Trips/);
  await waitFor(() =>
    expect(app.getSearchParams()).toMatchObject({ place: 'home', path: 'Trips' }),
  );
});

test('the order, hidden files and the search go to the computer', async () => {
  offerFolders({ '': [file('a.txt')] });
  await openApp(hub, pageOf());
  await press(/^Sorted by Name/);
  await press('Newest first');
  await waitFor(() => expect(listed().at(-1)?.query).toMatchObject({ sort: 'changed' }));
  expect(listed().at(-1)?.query).toMatchObject({ descending: 'true', hidden: 'false' });
  await press(/^Sorted by Newest first/);
  await press('Show hidden files');
  await waitFor(() => expect(listed().at(-1)?.query).toMatchObject({ hidden: 'true' }));
  await press('Search in this folder');
  fireEvent.changeText(await screen.findByRole('searchbox'), 'plan');
  await waitFor(() => expect(listed().at(-1)?.query).toMatchObject({ search: 'plan' }));
});

test('a list that the computer has forgotten is read again from the start', async () => {
  let isForgotten = true;
  hub.respond('get', '/explorer/entries', ({ query }) => {
    if (query['cursor'] && isForgotten) {
      isForgotten = false;
      return problem(409, { type: 'urn:tsynapse:explorer:stale', detail: 'too old' });
    }
    const items = [file(query['cursor'] ? 'last.txt' : 'first.txt')];
    return json(200, {
      items,
      total: 2,
      canWrite: true,
      ...(query['cursor'] ? {} : { nextCursor: 'more' }),
    });
  });
  await openApp(hub, pageOf());
  await row(/^first\.txt/);
  fireEvent(screen.getByTestId('query-list'), 'endReached');
  expect(await row(/^last\.txt/)).toBeOnTheScreen();
  expect(listed().map(({ query }) => query['cursor'])).toEqual([
    undefined,
    'more',
    undefined,
    'more',
  ]);
});

test.each([
  [404, 'missing', 'This folder no longer exists', false],
  [403, 'denied', 'This folder cannot be opened', false],
  [409, 'older-node', 'This computer needs an update', false],
  [410, 'gone', 'This place is no longer connected', true],
  [422, 'unsupported', 'Could not read this folder', true],
] as const)('%i %s says "%s"', async (status, code, title, mayHelpAgain) => {
  refuse(status, code);
  await openApp(hub, pageOf('Trips'));
  expect(await screen.findByText(title)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Retry' }) !== null).toBe(mayHelpAgain);
});

test('a place that is not ready says why, and its folder is not asked for', async () => {
  const away: ExplorerPlace = { ...home, state: 'unreachable', reason: 'nothing answers there' };
  hub.answer('get', '/explorer/places', { items: [away] });
  await openApp(hub, pageOf());
  expect(await screen.findByText('Nothing answers there.')).toBeOnTheScreen();
  expect(listed()).toEqual([]);
});

test('the storage of this phone opens after the switch of Android', async () => {
  phone.places = [{ id: 'storage', kind: 'storage', state: 'needs_right', can: [] }];
  await openApp(hub, '/storage/browse?on=here&place=storage');
  await press('Allow in Android');
  expect(phone.calls).toContain('all files');
});

test('a file shows its details', async () => {
  offerFolders({ '': [file('plan.pdf')] });
  hub.answer('get', '/explorer/entry', { ...file('plan.pdf'), folder: '/home/someone' });
  await openApp(hub, pageOf());
  await press(/^plan\.pdf/);
  expect(await screen.findByText('/home/someone')).toBeOnTheScreen();
  expect(await row('Copy path')).toBeOnTheScreen();
});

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

const chosen = (name: string | RegExp) => screen.findByRole('checkbox', { name });
const bodies = (path: string) =>
  hub.requests
    .filter((sent) => sent.method === 'POST' && sent.path === path)
    .map(({ body }) => body);

async function choose(name: string) {
  fireEvent(await row(new RegExp(`^${name}`)), 'longPress');
  await press('Select');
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
  expect(await screen.findByText('1 item is in the trash')).toBeOnTheScreen();
  expect(bodies('/explorer/jobs')).toMatchObject([
    { kind: 'trash', items: [{ path: 'old.txt' }, { path: 'new.txt' }] },
  ]);
  expect(await screen.findByText('This folder is empty')).toBeOnTheScreen();

  await press('Undo');
  expect(await screen.findByText('1 item is back')).toBeOnTheScreen();
});

test('without a trash it asks, and a long folder goes as a whole but for some', async () => {
  hub.answer('get', '/explorer/entries', {
    items: [file('a.txt'), file('b.txt')],
    total: 9_000,
    nextCursor: 'more',
    mark: 'as-it-is',
    canWrite: true,
  });
  hub.answer('post', '/explorer/jobs', jobOf({ kind: 'delete', state: 'failed', problemCount: 1 }));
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

test('a folder that may only be read offers no change', async () => {
  hub.answer('get', '/explorer/places', { items: [{ ...home, can: [] }] });
  offerFolders({ '': [file('a.txt')] });
  await openApp(hub, pageOf());
  fireEvent(await row(/^a\.txt/), 'longPress');
  expect(await row('Details')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Select' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'New folder' })).toBeNull();
});

import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerDetails, ExplorerEntry, ExplorerPlace } from '@tsynapse/api';

import { computer } from '@/features/agents/testing/fake-agents';
import { installFakeHub, json, problem, type FakeRequest } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { useFolderLookStore } from './folder-look';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('@/lock/authenticate', () => ({
  ...jest.requireActual<object>('@/lock/authenticate'),
  ownerAgrees: () => Promise.resolve(true),
}));

const hub = installFakeHub();
const home: ExplorerPlace = {
  id: 'home',
  kind: 'home',
  folder: '/home/someone',
  state: 'ready',
  can: ['write'],
};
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
  hub.answer('get', '/explorer/jobs', { items: [] });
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
  hub.respond('GET', '/explorer/entries', ({ query }) => {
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
  expect(await screen.findByText(/only when you allow it to manage all files/)).toBeOnTheScreen();
  await press('Allow in Android');
  expect(phone.calls).toContain('all files');
});

test('a file shows its details', async () => {
  offerFolders({ '': [file('plan.pdf')] });
  hub.answer('get', '/explorer/entry', { ...file('plan.pdf'), folder: '/home/someone' });
  await openApp(hub, pageOf());
  await press(/^plan\.pdf/);
  expect(await screen.findByText('/home/someone')).toBeOnTheScreen();
  expect(await row('Copy the path')).toBeOnTheScreen();
});

test('a link of a slow disk opens once its details know the folder', async () => {
  offerFolders({ '': [{ name: 'photos', kind: 'link' }], photos: [file('a.jpg')] });
  hub.answer('get', '/explorer/entry', {
    name: 'photos',
    kind: 'link',
    leadsTo: 'folder',
    folder: '/made-up',
  });
  const app = await openApp(hub, pageOf());
  await press('photos');
  await press('Open the folder');
  expect(await row(/^a\.jpg/)).toBeOnTheScreen();
  expect(app.getSearchParams()).toMatchObject({ path: 'photos' });
});

const laptop = computer('laptop', { capabilities: ['terminal'] });
const detailsOf = (name: string, more: Partial<ExplorerDetails> = {}): ExplorerDetails => ({
  name,
  kind: 'file',
  sizeBytes: 1_500,
  folder: '/home/someone',
  ...more,
});

test('a text is read from its computer, and the file can be fetched', async () => {
  hub.answer('get', '/me', {
    deviceId: 'desk',
    deviceName: 'desk',
    displayName: 'Someone',
    login: 'someone@example.com',
    hubId: 'hub',
  });
  hub.answer('get', '/nodes', { items: [laptop] });
  offerFolders({ '': [file('notes.txt')] });
  hub.answer('get', '/explorer/entry', detailsOf('notes.txt'));
  const ranges: (string | null)[] = [];
  hub.respond('GET', '/explorer/content', ({ headers }) => {
    ranges.push(headers.get('Range'));
    return new Response('water the roses');
  });
  await openApp(hub, pageOf());
  await press(/^notes\.txt/);
  expect(await screen.findByText('water the roses')).toBeOnTheScreen();
  const [asked] = hub.requests.filter(({ path }) => path === '/explorer/content');
  expect(asked?.query).toMatchObject({ deviceId: 'laptop', path: 'notes.txt', view: 'true' });
  expect(ranges).toEqual(['bytes=0-63999']);
  for (const name of ['Get it here', 'Copy the path', 'Open a terminal here']) {
    expect(await row(name)).toBeOnTheScreen();
  }
  expect(screen.queryByRole('button', { name: 'Start an agent here' })).not.toBeOnTheScreen();
});

test('a picture opens large, and a file without a view shows its facts', async () => {
  offerFolders({ '': [file('rose.jpg'), file('letter.docx')] });
  hub.answer('get', '/explorer/entry', ({ query }: FakeRequest) => detailsOf(query['path'] ?? ''));
  await openApp(hub, pageOf());
  await press(/^letter\.docx/);
  expect(await screen.findByText('/home/someone')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /large$/ })).not.toBeOnTheScreen();
  await press('Close');
  await press(/^rose\.jpg/);
  expect(await row('Show rose.jpg large')).toBeOnTheScreen();
});

test('a folder is read again when its computer is back', async () => {
  hub.answer('get', '/nodes', { items: [computer('laptop', { connected: false })] });
  hub.fail('get', '/explorer/places', 503, { type: 'about:blank', detail: 'not connected' });
  await openApp(hub, pageOf());
  expect(await row('Retry')).toBeOnTheScreen();
  offerFolders({ '': [file('a.txt')] });
  hub.answer('get', '/explorer/places', { items: [home] });
  hub.answer('get', '/nodes', { items: [laptop] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'laptop' } });
  expect(await row(/^a\.txt/)).toBeOnTheScreen();
});

test('a computer that waits for a yes is allowed from the list of places', async () => {
  const waits = computer('laptop', {
    capabilities: [],
    withheldCapabilities: [{ capability: 'explorer', reason: 'not yet' }],
    trust: { mayAllow: true, given: [] },
  });
  hub.answer('get', '/nodes', { items: [waits, computer('attic', { capabilities: [] })] });
  hub.respond('PUT', '/nodes/laptop/trust/explorer', () => json(200, laptop));
  await openApp(hub, '/storage?tab=browse');
  expect(await screen.findByText('It is ready and waits for your yes.')).toBeOnTheScreen();
  expect(screen.getByText('Not turned on there')).toBeOnTheScreen();
  await press('Allow laptop to show all its files');
  hub.answer('get', '/nodes', {
    items: [computer('laptop', { capabilities: ['explorer'] })],
  });
  fireEvent.press((await screen.findAllByRole('button', { name: 'Allow' })).at(-1) ?? screen.root);
  await waitFor(() =>
    expect(hub.requests.map(({ path }) => path)).toContain('/nodes/laptop/trust/explorer'),
  );
  expect(await row(/^Home/)).toBeOnTheScreen();
});

test('a key of another computer stays closed until the phone approves', async () => {
  const locked: ExplorerDetails = { ...file('id_ed25519'), folder: '/home/ada', needsPhone: true };
  offerFolders({ '': [file('id_ed25519')] });
  let isLocked = true;
  hub.answer('get', '/explorer/entry', () => ({ ...locked, needsPhone: isLocked }));
  hub.answer('post', '/explorer/permissions', () => {
    isLocked = false;
    return undefined;
  });
  await openApp(hub, pageOf());
  await press(/^id_ed25519/);
  expect(await screen.findByText('Your phone has to approve this file')).toBeOnTheScreen();
  await press('Ask the phone');
  await waitFor(() =>
    expect(screen.queryByText('Your phone has to approve this file')).not.toBeOnTheScreen(),
  );
  const [asked] = hub.requests.filter(({ path }) => path === '/explorer/permissions');
  expect(asked?.body).toEqual({ deviceId: 'laptop' });
});

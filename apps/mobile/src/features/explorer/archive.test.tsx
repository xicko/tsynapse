import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerJob, ExplorerPlace } from '@tsynapse/api';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const home: ExplorerPlace = { id: 'home', kind: 'home', state: 'ready', can: ['write', 'zip'] };
const folder = (name: string): ExplorerEntry => ({ name, kind: 'folder' });
const file = (name: string): ExplorerEntry => ({ name, kind: 'file', sizeBytes: 1_500 });
const unpacked: ExplorerJob = {
  id: 'job-1',
  deviceId: 'laptop',
  kind: 'unzip',
  state: 'done',
  names: ['plans.zip'],
  itemCount: 1,
  doneFiles: 2,
  doneBytes: 3_000,
  problems: [],
  problemCount: 0,
  canUndo: true,
  startedAt: '2026-01-01T00:00:00Z',
};

const row = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await row(name));
const pageOf = (path = '') => `/storage/browse?on=laptop&place=home&path=${path}`;
const listed = () => hub.requests.filter(({ path }) => path === '/explorer/entries');

function refuse(status: number, code: string, detail = 'said the computer') {
  hub.fail('get', '/explorer/entries', status, { type: `urn:tsynapse:explorer:${code}`, detail });
}

beforeEach(() => {
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/jobs', { items: [] });
  hub.answer('get', '/explorer/places', { items: [home] });
});

const packed = (name: string): ExplorerEntry => ({ ...file(name), isArchive: true });

function offerArchive(entries: readonly ExplorerEntry[]) {
  hub.answer('get', '/explorer/entries', ({ query }: FakeRequest) => {
    const { path = '' } = query;
    const isInside = path.startsWith('plans.zip');
    const items = isInside ? [...entries] : [packed('plans.zip')];
    const found = { items, total: items.length, mark: 'as-it-is', canWrite: !isInside };
    return isInside ? { ...found, archive: 'plans.zip' } : found;
  });
}

test('an archive opens like a folder that only lets things out', async () => {
  offerArchive([folder('Lake'), file('a.txt')]);
  hub.answer('post', '/explorer/jobs', unpacked);
  const app = await openApp(hub, pageOf());
  await press(/^plans\.zip/);
  expect(await row('Lake')).toBeOnTheScreen();
  expect(app.getSearchParams()).toMatchObject({ path: 'plans.zip' });
  expect(screen.queryByRole('button', { name: 'New folder' })).not.toBeOnTheScreen();

  fireEvent(await row(/^a\.txt/), 'longPress');
  expect(await row('Copy')).toBeOnTheScreen();
  for (const name of ['Rename', 'Move', 'Delete', 'Move to the trash', 'Make a zip', 'Unpack']) {
    expect(screen.queryByRole('button', { name })).not.toBeOnTheScreen();
  }
  await press('Copy');
  await press('Unpack all');
  expect(await screen.findByText('1 archive unpacked')).toBeOnTheScreen();
  const started = hub.requests.find(({ body }) => body !== undefined);
  expect(started?.body).toMatchObject({
    kind: 'unzip',
    items: [{ path: 'plans.zip' }],
    to: { path: '' },
  });
});

test.each([
  ['locked', 'This archive needs a password'],
  ['damaged', 'This archive cannot be opened'],
])('an archive that is %s says so', async (code, title) => {
  refuse(422, code, 'said the computer');
  await openApp(hub, pageOf('plans.zip'));
  expect(await screen.findByText(title)).toBeOnTheScreen();
  expect(screen.getByText('Said the computer.')).toBeOnTheScreen();
  expect(listed()).toHaveLength(1);
});

test('an archive that takes long to read is asked for again until it is there', async () => {
  refuse(409, 'reading');
  await openApp(hub, pageOf('plans.zip'));
  await waitFor(() => expect(listed().length).toBeGreaterThan(1), { timeout: 4_000 });
  offerArchive([file('a.txt')]);
  expect(
    await screen.findByRole('button', { name: /^a\.txt/ }, { timeout: 4_000 }),
  ).toBeOnTheScreen();
});

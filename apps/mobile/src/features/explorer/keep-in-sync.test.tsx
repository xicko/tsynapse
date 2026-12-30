import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerPlace, Folder, FolderPlace, Node } from '@tsynapse/api';

import { computer } from '@/features/agents/testing/fake-agents';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const home: ExplorerPlace = {
  id: 'home',
  kind: 'home',
  state: 'ready',
  can: ['write'],
  folder: '/home/someone',
};
const system: ExplorerPlace = {
  id: 'system',
  kind: 'system',
  state: 'ready',
  can: [],
  folder: '/',
};
const entries: ExplorerEntry[] = [
  { name: 'Trips', kind: 'folder' },
  { name: '.config', kind: 'folder', isHidden: true },
  { name: 'a.txt', kind: 'file', sizeBytes: 1 },
];
const both = ['explorer', 'folders'] as const;
const trips: Folder = {
  id: '01940000-0000-7000-8000-000000000001',
  name: 'Holidays',
  createdAt: '2026-01-02T03:04:05Z',
  computers: [{ nodeId: 'laptop', path: '~/Trips', kept: true }],
};

const nodesAre = (laptop: Partial<Node>, desktop: Partial<Node>) =>
  hub.answer('get', '/nodes', {
    items: [
      { ...computer('laptop'), ...laptop },
      { ...computer('desktop'), ...desktop },
    ],
  });

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/jobs', { items: [] });
  hub.answer('get', '/explorer/places', { items: [home, system] });
  hub.answer('get', '/explorer/entries', {
    items: entries,
    total: entries.length,
    mark: 'as-it-is',
    canWrite: true,
  });
  hub.answer('get', '/folders', { items: [] });
  hub.answer('post', '/folder-checks', ({ body }: FakeRequest) => {
    const { name, computers } = body as { name: string; computers: readonly FolderPlace[] };
    return {
      items: computers.map(({ nodeId, path }) => ({
        nodeId,
        path: path ?? `~/Synced/${name}`,
        files: path ? 3 : 0,
        bytes: path ? 300 : 0,
      })),
    };
  });
  hub.answer('post', '/folders', trips);
  nodesAre({ capabilities: [...both] }, { capabilities: [...both] });
});

const label = 'Keep in sync…';
const row = (name: string | RegExp) => screen.findByRole('button', { name });

async function openMenuOf(name: RegExp, place = 'home') {
  await openApp(hub, `/storage/browse?on=laptop&place=${place}&path=`);
  fireEvent(await row(name), 'longPress');
  await row('Copy');
}

test('a folder is kept in sync from where it lies', async () => {
  await openMenuOf(/^Trips/);
  fireEvent.press(await row(label));
  expect(await screen.findByText('Sync a folder')).toBeOnTheScreen();
  expect(await screen.findByDisplayValue('Trips')).toBeOnTheScreen();
  expect(await screen.findByText('~/Trips\n3 files there already (300 B)')).toBeOnTheScreen();
  expect(await screen.findByText('~/Synced/Trips\nNo files there yet')).toBeOnTheScreen();
  fireEvent.press(await row('Sync folder'));
  await waitFor(() => expect(hub.countOf('post', '/folders')).toBe(1));
  const sent = hub.requests.find(({ method, path }) => method === 'POST' && path === '/folders');
  expect(sent?.body).toEqual({
    name: 'Trips',
    computers: [{ nodeId: 'laptop', path: '~/Trips' }, { nodeId: 'desktop' }],
    join: false,
  });
});

test('a folder that is synced already opens as it is', async () => {
  hub.answer('get', '/folders', { items: [trips] });
  await openMenuOf(/^Trips/);
  fireEvent.press(await row(label));
  expect(await screen.findByText('Change Holidays')).toBeOnTheScreen();
});

test.each([
  ['a file', /^a\.txt/, 'home'],
  ['a hidden folder', /^\.config/, 'home'],
  ['a folder outside of the home folder', /^Trips/, 'system'],
])('%s cannot be kept in sync', async (_, name, place) => {
  await openMenuOf(name, place);
  expect(screen.queryByText(label)).toBeNull();
});

test('a computer that does not sync folders does not speak of it', async () => {
  nodesAre({ capabilities: ['explorer'] }, { capabilities: [...both] });
  await openMenuOf(/^Trips/);
  expect(screen.queryByText(label)).toBeNull();
});

test.each([
  [
    'is not allowed yet',
    { withheldCapabilities: [{ capability: 'folders' as const, reason: 'not allowed yet' }] },
    { capabilities: [...both] },
    'Not trusted by the hub',
  ],
  [
    'is the only one',
    { capabilities: [...both] },
    { capabilities: [] },
    'No other computer can sync folders',
  ],
])('a computer that %s says why', async (_, laptop, desktop, why) => {
  nodesAre({ capabilities: ['explorer'], ...laptop }, desktop);
  await openMenuOf(/^Trips/);
  expect(await screen.findByText(why)).toBeOnTheScreen();
  fireEvent.press(screen.getByText(label));
  expect(screen.queryByText('Sync a folder')).toBeNull();
});

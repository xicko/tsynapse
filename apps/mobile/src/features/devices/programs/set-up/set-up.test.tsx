import type { DevicePackages, RememberedComputer } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createTerminal } from '@/features/terminals/testing/open-terminals';
import { createDevice } from '@/testing/device-fixture';
import { json } from '@/testing/fake-hub';

import { byHand, offersFor, sourcesFor } from './set-up-plan';

const agents = installFakeAgents();
const { hub, known } = agents;

const readAt = '2026-12-20T08:00:00Z';
const before = '2026-11-20T08:00:00Z';
const formula = (name: string) => ({ name, kind: 'formula' as const });
const old: DevicePackages = {
  readAt,
  items: [
    {
      manager: 'homebrew',
      readAt,
      packages: [formula('acme/tools/plan'), formula('gh'), formula('jq')],
    },
    {
      manager: 'app_store',
      readAt,
      packages: [{ name: 'Draw', number: '12' }, { name: 'Sketches' }],
    },
  ],
  others: { readAt, names: ['Paint', 'Code Studio', 'Meet'] },
};
const fresh: DevicePackages = {
  readAt,
  items: [{ manager: 'homebrew', readAt, packages: [formula('gh')] }],
};
const remembered = (id: string, fields: Partial<RememberedComputer> = {}): RememberedComputer => ({
  deviceId: id,
  name: id,
  os: 'darwin',
  programs: 5,
  readAt,
  ...fields,
});
const command = "/opt/homebrew/bin/brew bundle install --no-upgrade --file='/x/Brewfile'";

const sent = (path: string) =>
  hub.requests
    .filter((request) => request.method === 'POST' && request.path === path)
    .map(({ body }) => body);
const button = (name: string) => screen.getByRole('button', { name });
const tick = (name: string | RegExp) => screen.findByRole('checkbox', { name });

async function openPage() {
  await agents.open('/devices/set-up/mini');
  await screen.findByText('1 program of this list is there already.');
}

beforeEach(() => {
  known.nodes = [computer('mini', { os: 'darwin', capabilities: ['terminal'] })];
  const mini = createDevice({ id: 'mini', os: 'macOS' });
  hub.answer('get', '/terminals', { items: [] });
  hub.answer('get', '/devices', { items: [mini] });
  hub.answer('get', '/devices/{deviceId}', mini);
  hub.answer('get', '/devices/{deviceId}/packages', ({ path }) =>
    path.includes('mini') ? { items: [] } : old,
  );
  hub.answer('post', '/devices/{deviceId}/package-readings', fresh);
  hub.answer('get', '/package-lists', {
    items: [remembered('mini'), remembered('laptop', { gone: true })],
  });
});

test('only another computer with the same system can be the example', () => {
  const all = [
    remembered('mini'),
    remembered('small', { programs: 2 }),
    remembered('big', { programs: 9 }),
    remembered('desk', { os: 'linux' }),
    remembered('empty', { programs: 0 }),
  ];
  expect(sourcesFor({ id: 'mini', os: 'darwin' }, all).map(({ deviceId }) => deviceId)).toEqual([
    'big',
    'small',
  ]);
});

test('a list from before the disk was wiped does not count as installed', () => {
  const wiped: DevicePackages = {
    readAt,
    items: [{ manager: 'homebrew', readAt: before, problem: 'gone', packages: [formula('gh')] }],
  };
  const missing = (target: DevicePackages) => offersFor(old, target)[0]?.missing.length;
  expect(missing(wiped)).toBe(3);
  expect(missing(fresh)).toBe(2);
});

test('what is there already, by hand or from a cask, is not left to do', () => {
  const cask = { name: 'code-studio', kind: 'cask' as const };
  const target: DevicePackages = {
    readAt,
    items: [{ manager: 'homebrew', readAt, packages: [cask] }],
    others: { readAt, names: ['Paint'] },
  };
  expect(byHand(old, target)).toEqual([{ name: 'Meet' }]);
  expect(byHand(old, { ...target, readAt: before })).toHaveLength(3);
});

test('the chosen programs become a command that waits in a terminal', async () => {
  hub.answer('post', '/devices/{deviceId}/package-files', { command });
  hub.answer('post', '/terminals', createTerminal('one'));
  await agents.open('/devices/programs/mini');
  fireEvent.press(await screen.findByRole('button', { name: 'Set up like another computer' }));
  await screen.findByText('1 program of this list is there already.');
  expect(screen.queryByRole('checkbox', { name: 'gh' })).not.toBeOnTheScreen();
  expect(
    await tick('acme/tools/plan. From acme/tools, not from Homebrew. It will be trusted.'),
  ).toBeChecked();
  expect(
    screen.getByText(/the number in the App Store is not known: Sketches\./),
  ).toBeOnTheScreen();
  expect(screen.getByText('Install by hand · 3')).toBeOnTheScreen();

  fireEvent.press(await tick('jq'));
  fireEvent.press(button('Install 2 programs'));
  await waitFor(() => expect(sent('/terminals')).toHaveLength(1));
  expect(sent('/devices/mini/package-files')).toEqual([
    {
      lists: [
        { manager: 'homebrew', packages: [formula('acme/tools/plan')] },
        { manager: 'app_store', packages: [{ name: 'Draw', number: '12' }] },
      ],
    },
  ]);
  expect(sent('/terminals')).toEqual([expect.objectContaining({ nodeId: 'mini', typed: command })]);
});

test('a computer without Homebrew gets its installer first', async () => {
  hub.fail('post', '/devices/{deviceId}/package-files', 409, {
    type: 'urn:tsynapse:packages:no-manager',
    detail: 'Homebrew is not installed on this computer',
  });
  hub.answer('post', '/terminals', createTerminal('one'));
  await openPage();
  fireEvent.press(button('Install 3 programs'));
  expect(await screen.findByText('Homebrew is not installed on this computer.')).toBeOnTheScreen();
  expect(sent('/terminals')).toEqual([]);
  fireEvent.press(button('Install Homebrew first'));
  await waitFor(() => expect(sent('/terminals')).toHaveLength(1));
  expect(sent('/terminals')).toEqual([
    expect.objectContaining({
      nodeId: 'mini',
      typed:
        '/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"',
    }),
  ]);
});

test('computers that do not load are a failure, not an endless wait', async () => {
  hub.fail('get', '/nodes', 500);
  await agents.open('/devices/set-up/mini');
  expect(await screen.findByText('Could not load the lists of the computers')).toBeOnTheScreen();
});

test('the list of a removed computer can be forgotten', async () => {
  hub.respond('delete', '/devices/{deviceId}/packages', () => {
    hub.answer('get', '/package-lists', { items: [remembered('mini')] });
    return json(204, undefined);
  });
  await openPage();
  fireEvent.press(button('Forget the list of laptop'));
  fireEvent.press(await screen.findByRole('button', { name: 'Forget' }));
  expect(await screen.findByText('No other computer')).toBeOnTheScreen();
  expect(hub.countOf('delete', '/devices/{deviceId}/packages')).toBe(1);
});

test('another computer also gives its projects, settings and synced folders', async () => {
  known.nodes = [
    computer('mini', { os: 'darwin', capabilities: ['terminal', 'agent'] }),
    computer('server', { os: 'linux', capabilities: ['agent'] }),
  ];
  const changedAt = readAt;
  const providerAt = (nodeId: string, directory: string) => ({
    nodeId,
    name: 'claude',
    directories: [directory],
    offers: ['clone'],
  });
  const project = {
    id: 'shop',
    name: 'shop',
    repository: 'example.com/acme/shop',
    computers: [
      { nodeId: 'server', folders: ['/srv/code/shop'], agents: 1, atWork: 0, updatedAt: readAt },
    ],
  };
  const folder = {
    id: 'notes',
    name: 'Notes',
    createdAt: readAt,
    computers: [{ nodeId: 'server', path: '~/Notes', kept: true }],
  };
  const clone = { projectId: 'shop', nodeId: 'mini', directory: '/code/shop', changedAt };
  hub.answer('get', '/agent-providers', {
    items: [providerAt('server', '/srv/code'), providerAt('mini', '/code')],
    problems: [],
  } as never);
  hub.answer('get', '/agent-projects', { items: [project] } as never);
  hub.answer('get', '/agent-clones', { items: [] });
  hub.answer('get', '/folders', { items: [folder] });
  hub.answer('get', '/agent-load-limits', {
    items: [{ nodeId: 'server', percent: 50, changedAt }],
  });
  hub.answer('post', '/agent-clones', { items: [{ ...clone, state: 'goes' }] });
  hub.answer('put', '/agent-load-limits/{nodeId}', {
    nodeId: 'mini',
    percent: 50,
    changedAt,
    holds: true,
  });
  hub.answer('patch', '/folders/{folderId}', folder);
  const bodies = (method: string, path: string) =>
    hub.requests
      .filter((request) => request.method === method && request.path === path)
      .map(({ body }) => body);

  await agents.open('/devices/set-up/mini');
  fireEvent.press(await screen.findByRole('radio', { name: /^server/ }));
  fireEvent.press(await screen.findByRole('button', { name: 'Clone 1 project' }));
  expect(await screen.findByText('Cloning into /code/shop')).toBeOnTheScreen();
  expect(bodies('POST', '/agent-clones')).toEqual([
    { nodeId: 'mini', projects: [{ projectId: 'shop', directory: '/code/shop' }] },
  ]);
  expect(screen.queryByText('jq')).not.toBeOnTheScreen();
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Nothing is chosen' })).not.toBeOnTheScreen(),
  );

  fireEvent.press(button('Take over 1 setting'));
  await waitFor(() => expect(bodies('PUT', '/agent-load-limits/mini')).toEqual([{ percent: 50 }]));
  fireEvent.press(button('Sync 1 folder'));
  await waitFor(() =>
    expect(bodies('PATCH', '/folders/notes')).toEqual([
      {
        name: 'Notes',
        computers: [
          { nodeId: 'server', path: '~/Notes' },
          { nodeId: 'mini', path: '~/Notes' },
        ],
      },
    ]),
  );
});

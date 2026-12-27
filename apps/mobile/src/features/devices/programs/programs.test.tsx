import type { DevicePackages } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';

const agents = installFakeAgents();
const { hub, known } = agents;

const minutesAgo = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();
const readAt = minutesAgo(3 * 24 * 60);
const tools = Array.from({ length: 24 }, (_, index) => ({
  name: `tool-${index}`,
  kind: 'formula' as const,
}));
const kept: DevicePackages = {
  readAt,
  items: [
    { manager: 'homebrew', readAt, packages: [{ name: 'firefox', kind: 'cask' }, ...tools] },
    {
      manager: 'app_store',
      readAt: minutesAgo(10 * 24 * 60),
      problem: 'the folder for programs could not be read',
      packages: [{ name: 'Plan & Draw', number: '497799835' }],
    },
  ],
};

const readings = () => hub.countOf('post', '/devices/{deviceId}/package-readings');
const button = (name: string) => screen.getByRole('button', { name });

beforeEach(() => {
  known.nodes = [computer('mini', { os: 'darwin', capabilities: ['terminal'] })];
  const mini = createDevice({ id: 'mini', os: 'macOS' });
  hub.answer('get', '/devices', { items: [mini] });
  hub.answer('get', '/devices/{deviceId}', mini);
  hub.answer('get', '/devices/{deviceId}/packages', kept);
  hub.answer('get', '/package-lists', { items: [] });
});

test('the page of a computer leads to its programs, which can be searched', async () => {
  await agents.open('/devices/mini');
  fireEvent.press(await screen.findByRole('button', { name: 'Installed programs' }));
  expect(await screen.findByText('26 programs, read 3 days ago')).toBeOnTheScreen();
  expect(screen.getByText('App Store · 1')).toBeOnTheScreen();
  expect(
    screen.getByText('The folder for programs could not be read. This list was read 10 days ago.'),
  ).toBeOnTheScreen();

  expect(screen.queryByText('tool-23')).not.toBeOnTheScreen();
  fireEvent.press(button('Show 5 more'));
  expect(screen.getByText('tool-23')).toBeOnTheScreen();

  const field = screen.getByLabelText('Find a program');
  fireEvent.changeText(field, 'DRAW plan');
  await waitFor(() => expect(screen.queryByText('firefox')).not.toBeOnTheScreen());
  expect(screen.getByText('Plan & Draw')).toBeOnTheScreen();
  fireEvent.changeText(field, 'nowhere');
  expect(await screen.findByText('No program has this in its name.')).toBeOnTheScreen();
});

test('apps without a package manager have a list of their own', async () => {
  hub.answer('get', '/devices/{deviceId}/packages', {
    readAt,
    items: [],
    others: { readAt, names: ['Paint', 'Sketches'] },
  });
  await agents.open('/devices/programs/mini');
  expect(await screen.findByText('Without a package manager · 2')).toBeOnTheScreen();
  expect(screen.getByText('2 programs, read 3 days ago')).toBeOnTheScreen();
  expect(screen.getByText('Sketches')).toBeOnTheScreen();
});

test('a computer that was not asked yet is asked with one press', async () => {
  hub.answer('get', '/devices/{deviceId}/packages', { items: [] });
  hub.answer('post', '/devices/{deviceId}/package-readings', {
    ...kept,
    readAt: minutesAgo(0),
  });
  await agents.open('/devices/programs/mini');
  fireEvent.press(await screen.findByRole('button', { name: 'Read now' }));
  expect(await screen.findByText('26 programs, read just now')).toBeOnTheScreen();
  expect(readings()).toBe(1);
});

test('a computer that is off still shows what the hub remembers', async () => {
  known.nodes = [computer('mini', { os: 'darwin', capabilities: ['terminal'], connected: false })];
  await agents.open('/devices/programs/mini');
  expect(await screen.findByText('firefox')).toBeOnTheScreen();
  expect(
    await screen.findByText('Not connected, so this is the list that the hub remembers.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Read again' })).not.toBeOnTheScreen();
});

test('says what did not load instead of that the computer does not run tsyn', async () => {
  hub.fail('get', '/nodes', 500);
  await agents.open('/devices/programs/mini');
  expect(await screen.findByText('Did not load: computers')).toBeOnTheScreen();
  expect(screen.getByText('firefox')).toBeOnTheScreen();
  expect(screen.queryByText(/tsynapse does not run there/)).not.toBeOnTheScreen();
});

test('a list that cannot be read again stays and says why', async () => {
  hub.fail('post', '/devices/{deviceId}/package-readings', 504, {
    detail: 'the node did not answer in time',
  });
  await agents.open('/devices/programs/mini');
  fireEvent.press(await screen.findByRole('button', { name: 'Read again' }));
  expect(await screen.findByText('Could not read the programs')).toBeOnTheScreen();
  expect(screen.getByText('firefox')).toBeOnTheScreen();
});

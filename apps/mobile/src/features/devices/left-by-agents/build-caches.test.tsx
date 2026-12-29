import type { AgentLeftoverList, BuildCache, Problem } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';

const agents = installFakeAgents();
const { hub, known } = agents;
const gigabyte = 1_000_000_000;
const now = new Date().toISOString();

const withCaches = (caches: readonly BuildCache[]): AgentLeftoverList => ({
  items: [],
  complete: true,
  weighing: false,
  caches,
});

const builds: BuildCache = {
  kind: 'go-builds',
  folder: '/home/me/.cache/go-build',
  sizeBytes: 12 * gigabyte,
};
const gradle: BuildCache = {
  kind: 'gradle',
  folder: '/home/me/.gradle/caches',
  sizeBytes: 2 * gigabyte,
};

const changes = () => hub.requests.filter(({ method }) => method !== 'GET');

beforeEach(() => {
  const desk = createDevice({ id: 'desk', displayName: 'Desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  hub.answer('post', '/terminals', { id: 'one', nodeId: 'desk', createdAt: now });
  known.nodes = [
    computer('desk', {
      displayName: 'Desk',
      capabilities: ['agent', 'terminal'],
      disks: [{ freeBytes: 20 * gigabyte, totalBytes: 900 * gigabyte }],
      disksAt: now,
    }),
  ];
});

test('a cache is shown with its size, and its command is typed only after a press', async () => {
  hub.answer('get', '/agent-leftovers', withCaches([gradle, builds]));
  await agents.open('/devices/left/desk');
  const [first, second] = await screen.findAllByRole('button', { name: /without use$/ });
  expect(first).toHaveAccessibleName('What Go compiled, 12 GB, Deleted after 5 days without use');
  expect(second).toHaveAccessibleName(
    'Cache of Gradle, 2 GB, Deleted after 7 to 30 days without use',
  );
  fireEvent.press(screen.getByRole('button', { name: /^What Go compiled/ }));
  const command = await screen.findByText('Type “go clean -cache” in a terminal');
  expect(changes()).toEqual([]);
  fireEvent.press(command);
  await waitFor(() =>
    expect(changes().map(({ path, body }) => [path, body])).toEqual([
      ['/terminals', expect.objectContaining({ nodeId: 'desk', typed: 'go clean -cache' })],
    ]),
  );
});

test('a tool without a command for it offers only the path', async () => {
  hub.answer('get', '/agent-leftovers', withCaches([gradle]));
  await agents.open('/devices/left/desk');
  fireEvent.press(await screen.findByRole('button', { name: /^Cache of Gradle/ }));
  expect(await screen.findByText('Copy the path')).toBeOnTheScreen();
  expect(screen.queryByText(/in a terminal$/)).not.toBeOnTheScreen();
});

test('the size of a cache comes in while it is measured', async () => {
  jest.useFakeTimers();
  const { kind, folder } = builds;
  hub.answer('get', '/agent-leftovers', withCaches([{ kind, folder }]));
  await agents.open('/devices/left/desk');
  expect(await screen.findByText('measuring…')).toBeOnTheScreen();
  hub.answer('get', '/agent-leftovers', withCaches([builds]));
  await act(() => jest.advanceTimersByTimeAsync(3_100));
  expect(await screen.findByText('12 GB')).toBeOnTheScreen();
  jest.useRealTimers();
});

test('a full disk names the caches above 5 GB', async () => {
  const full: Problem = {
    kind: 'computer-disk',
    subject: 'desk',
    deviceId: 'desk',
    title: 'Only 20 GB free on Desk',
    detail: 'The disk has 900 GB.',
    action: 'Empty the bin there.',
    since: now,
    urgent: true,
    muted: false,
  };
  hub.answer('get', '/problems', { items: [full], kinds: [] });
  hub.answer('get', '/agent-leftovers', withCaches([gradle, builds]));
  await agents.open('/hub');
  expect(
    await screen.findByText('Large caches of builds there: What Go compiled (12 GB).'),
  ).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Left by agents on Desk' })).toBeOnTheScreen();
});

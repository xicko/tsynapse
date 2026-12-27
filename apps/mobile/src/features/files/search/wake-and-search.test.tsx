import type { Device, Node } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { json } from '@/testing/fake-hub';

const agents = installFakeAgents();
const { hub, known } = agents;

const names = ['laptop', 'desk', 'attic', 'cellar'] as const;
type Name = (typeof names)[number];

let devices: Record<Name, Device>;

const nodeOf = (name: Name, connected: boolean): Node =>
  computer(name, { capabilities: ['terminal'], connected });

function change(name: Name, fields: Partial<Device>, connected = false) {
  devices[name] = { ...devices[name], ...fields };
  known.nodes = known.nodes.map((node) => (node.id === name ? nodeOf(name, connected) : node));
}

function tell(name: Name) {
  hub.publish({ type: 'device.updated', data: { deviceId: name } });
  hub.publish({ type: 'node.updated', data: { nodeId: name } });
}

const asleep = (id: Name) =>
  createDevice({
    id,
    displayName: id,
    online: false,
    wakeHelp: { chance: 'likely', helpers: ['laptop'] },
    config: { macAddress: '00:00:5e:00:53:01' },
  });

const button = (name: string) => screen.getByRole('button', { name });
const woken = () =>
  hub.requests.flatMap(({ path }) => /^\/devices\/(.+)\/wake$/.exec(path)?.[1] ?? []);
const asked = () =>
  hub.requests.filter(({ path }) => path === '/file-search').map(({ query }) => query['nodeId']);

beforeEach(async () => {
  devices = {
    laptop: createDevice({ id: 'laptop', displayName: 'laptop' }),
    desk: asleep('desk'),
    attic: asleep('attic'),
    cellar: createDevice({ id: 'cellar', displayName: 'cellar', online: false }),
  };
  known.nodes = names.map((name) => nodeOf(name, name === 'laptop'));
  hub.answer('get', '/devices', () => ({ items: Object.values(devices) }));
  hub.answer('get', '/terminals', { items: [] });
  hub.answer('get', '/file-search', { items: [], source: 'spotlight', complete: true });
  hub.respond('post', '/devices/{deviceId}/wake', ({ path }) => {
    const name = names.find((one) => path.includes(one));
    if (name) {
      const lastWake = { startedAt: new Date().toISOString(), cameOnline: false, sure: true };
      change(name, { lastWake });
    }
    return json(202, undefined);
  });
  await agents.open('/find?q=plan');
  await screen.findByText('Nothing found');
  await hub.connect();
});

test('a computer that sleeps is woken with one press and then searched', async () => {
  expect(screen.getAllByText('Off. laptop will wake it')).toHaveLength(2);
  expect(screen.queryByRole('button', { name: 'Wake cellar' })).not.toBeOnTheScreen();
  fireEvent.press(button('Wake desk'));
  expect(await screen.findByText(/^Waiting for desk\..* Then it is searched\.$/)).toBeOnTheScreen();
  expect(button('Wake desk')).toBeBusy();
  expect(button('Wake attic')).not.toBeBusy();

  change('desk', { online: true });
  tell('desk');
  expect(await screen.findByText(/^desk is on\. Waiting for tsynapse there/)).toBeOnTheScreen();
  expect(asked()).toEqual(['laptop']);
  change('desk', { online: true }, true);
  tell('desk');
  expect(await screen.findByLabelText('desk')).toBeOnTheScreen();
  await waitFor(() => expect(asked()).toEqual(['laptop', 'desk']));
  expect(woken()).toEqual(['desk']);
});

test('all that sleep are woken together, and each is searched when it is on', async () => {
  fireEvent.press(button('Wake all'));
  await waitFor(() => expect(woken()).toEqual(['desk', 'attic']));
  expect(await screen.findByText(/^Waiting for .*desk.*Each one is searched/)).toBeOnTheScreen();
  expect(button('Wake desk')).toBeBusy();

  change('attic', { online: true }, true);
  tell('attic');
  await waitFor(() => expect(asked()).toEqual(['laptop', 'attic']));
  const attic = within(await screen.findByLabelText('attic'));
  expect(await attic.findByText('Nothing found')).toBeOnTheScreen();
  expect(await screen.findByText(/^Waiting for desk\./)).toBeOnTheScreen();
  expect(asked()).toEqual(['laptop', 'attic']);
});

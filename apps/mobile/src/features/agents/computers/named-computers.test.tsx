import type { Device } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { createDevice } from '@/testing/device-fixture';

import { computer, installFakeAgents } from '../testing/fake-agents';

import { deviceNamed } from './named-device';

const agents = installFakeAgents();
const openUrl = jest.spyOn(Linking, 'openURL');
const withMac = { macAddress: '02:00:00:00:00:01' };

const mac = createDevice({
  id: 'nMac1CNTRL',
  name: 'mac.example.test',
  displayName: 'Mac',
  os: 'macOS',
});
const tower = createDevice({
  id: 'nTower1CNTRL',
  name: 'tower.example.test',
  displayName: 'Tower',
  os: 'windows',
  online: false,
  addresses: ['192.0.2.20'],
  config: withMac,
});

beforeEach(() => {
  openUrl.mockReset();
  openUrl.mockResolvedValue(undefined);
});

async function openAnswer(text: string, devices: readonly Device[] = [mac, tower]) {
  agents.hub.answer('get', '/devices', { items: [...devices] });
  const session = agents.session({ nodeId: mac.id, state: 'idle' });
  agents.write(session, { kind: 'message', text });
  await agents.open(`/agents/${session.id}`);
  return session;
}

const askedForTerminal = () =>
  agents.hub.requests.find(({ method, path }) => method === 'POST' && path === '/terminals')?.body;
const card = (name: string) => within(screen.getByLabelText(name));

test('a computer in an answer gets a card that opens its screen', async () => {
  await openAnswer('Please allow it on [this computer](tsynapse://devices/nMac1CNTRL).');
  expect(await screen.findByText('Please allow it on this computer.')).toBeOnTheScreen();
  await waitFor(() => expect(card('Mac').getByText('Online · macOS')).toBeOnTheScreen());
  expect(openUrl).not.toHaveBeenCalled();
  fireEvent.press(card('Mac').getByRole('button', { name: 'Open screen, Mac' }));
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith('vnc://192.0.2.10'));
});

test('the card says what the hub knows, whatever the answer calls the computer', async () => {
  await openAnswer(
    '[Mac, vnc://192.0.2.66](tsynapse://devices/tower) and [again](tsynapse://devices/Tower)',
  );
  await waitFor(() => expect(screen.getAllByLabelText('Tower')).toHaveLength(1));
  expect(card('Tower').getByText(/^Offline, seen .* · Windows$/)).toBeOnTheScreen();
  expect(card('Tower').queryByRole('button', { name: 'Open screen, Tower' })).toBeNull();
  agents.hub.answer('post', '/devices/{deviceId}/wake', undefined);
  fireEvent.press(card('Tower').getByRole('button', { name: 'Wake, Tower' }));
  await waitFor(() => expect(agents.hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1));
  expect(openUrl).not.toHaveBeenCalled();
});

test('the computer of the hub has no button to wake it', async () => {
  const hub = createDevice({ ...tower, id: 'nHub1CNTRL', displayName: 'Hub', hostsHub: true });
  await openAnswer('[it](tsynapse://devices/nHub1CNTRL)', [hub]);
  await waitFor(() => expect(card('Hub').queryAllByRole('button')).toEqual([]));
});

test('a computer that nobody knows, or that two devices are called, stays text', async () => {
  const twins = ['one', 'two'].map((id) => createDevice({ id, displayName: 'Twin' }));
  await openAnswer('[a](tsynapse://devices/nobody) or [b](tsynapse://devices/twin)', twins);
  expect(await screen.findByText('a or b')).toBeOnTheScreen();
  await waitFor(() => expect(agents.hub.countOf('get', '/devices')).toBeGreaterThan(0));
  expect(screen.queryByLabelText('Twin')).toBeNull();
  expect(screen.queryByRole('link')).toBeNull();
});

test('many computers in one paragraph get only a few cards', async () => {
  const many = Array.from({ length: 6 }, (_, index) => createDevice({ id: `n${index}` }));
  await openAnswer(many.map(({ id }) => `[x](tsynapse://devices/${id})`).join(' '), many);
  await waitFor(() => expect(screen.getAllByLabelText(/^n\d$/)).toHaveLength(3));
});

test('a terminal opens on the computer of the card', async () => {
  agents.known.nodes = [
    computer(mac.id, { displayName: 'Mac', capabilities: ['agent', 'terminal'] }),
  ];
  agents.hub.fail('post', '/terminals', 503, { detail: 'the computer is busy' });
  await openAnswer('[it](tsynapse://devices/nMac1CNTRL)');
  const name = 'Open terminal, Mac';
  await waitFor(() => expect(card('Mac').getByRole('button', { name })).toBeOnTheScreen());
  fireEvent.press(card('Mac').getByRole('button', { name }));
  expect(await screen.findByText('Could not open a terminal on Mac')).toBeOnTheScreen();
  expect(askedForTerminal()).toMatchObject({ nodeId: mac.id });
});

test('the page of a session opens the screen of its own computer', async () => {
  await openAnswer('Done.');
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  fireEvent.press(await screen.findByRole('button', { name: /^(Open|Show) (the |its )?screen/ }));
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith('vnc://192.0.2.10'));
});

test('its details open a terminal in its folder', async () => {
  agents.known.nodes = [
    computer(mac.id, { displayName: 'Mac', capabilities: ['agent', 'terminal'] }),
  ];
  agents.hub.fail('post', '/terminals', 503, { detail: 'the computer is busy' });
  const { directory } = await openAnswer('Done.');
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  fireEvent.press(await screen.findByRole('button', { name: 'Open terminal, Mac' }));
  await waitFor(() => expect(askedForTerminal()).toMatchObject({ nodeId: mac.id, directory }));
});

test('an id wins over a name, and a name counts in any case', () => {
  const known = [
    { id: 'n1', name: 'desk.example.test', displayName: 'My desk' },
    { id: 'n2', name: 'n1.example.test', displayName: 'Other' },
  ];
  expect(deviceNamed('n1', known)).toBe(known[0]);
  expect(deviceNamed('DESK', known)).toBe(known[0]);
  expect(deviceNamed('desk.example.test', known)).toBe(known[0]);
  expect(deviceNamed('constructor', known)).toBeUndefined();
});

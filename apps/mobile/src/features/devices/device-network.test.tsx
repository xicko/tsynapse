import type { Device } from '@tsynapse/api';
import { fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

const hub = installFakeHub();
const home = '01900000-0000-7000-8000-000000000001';
const seenAt = '2026-01-02T03:04:05Z';
let devices: Device[] = [];

const mini = createDevice({
  id: 'mini',
  os: 'macOS',
  hostsHub: true,
  place: { id: home, address: '192.168.7.20', seenAt },
});
const desk = createDevice({
  id: 'desk',
  os: 'windows',
  online: false,
  tags: ['tag:desk'],
  config: { macAddress: '00:00:5e:00:53:01' },
  place: { id: home, address: '192.168.7.40', seenAt },
  wakeHelp: { chance: 'likely', helpers: ['mini'] },
  exitNode: true,
  offeredNetworks: ['198.51.100.0/24'],
  joinedAt: '2025-02-03T04:05:06Z',
});
const server = createDevice({
  id: 'server',
  os: 'linux',
  connection: { way: 'relay', relay: 'nyc' },
});

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const copies = (label: string) => expect(button(`Copy ${label}`)).toBeOnTheScreen();

beforeEach(() => {
  devices = [mini, desk, server];
  hub.answer('get', '/devices', () => ({ items: devices }));
  hub.answer('get', '/devices/{deviceId}', ({ path }) => {
    const found = devices.find(({ id }) => path.endsWith(id));
    if (!found) throw new Error(`no device at ${path}`);
    return found;
  });
  hub.answer('get', '/nodes', { items: [] });
});

afterEach(restoreWindow);

test.each([400, 1280])(
  'what helps first is open and the rest is folded, %s wide',
  async (width) => {
    resizeWindow(width);
    await openApp(hub, '/devices/desk?tab=facts');
    expect(await screen.findByText('192.168.7.40')).toBeOnTheScreen();
    expect(await screen.findByRole('button', { name: 'Copy Same network' })).toBeOnTheScreen();
    expect(screen.getAllByText('mini')).toHaveLength(width === 400 ? 1 : 2);
    const open = [
      'Tailscale IP',
      'Short name',
      'Last address',
      'Last there',
      'Same network',
      'MAC',
    ];
    open.forEach(copies);

    expect(screen.queryByText('Full name')).toBeNull();
    const more = button('Tailscale facts');
    expect(more.props['aria-expanded']).toBe(false);
    fireEvent.press(more);
    expect(screen.getByText('desk.example.test')).toBeOnTheScreen();
    expect(screen.getByText('198.51.100.0/24')).toBeOnTheScreen();
    expect(screen.getByText('2001:db8::10')).toBeOnTheScreen();
    const folded = [
      'IPv6 address',
      'Full name',
      'Hostname',
      'ID',
      'Owner',
      'Tags',
      'Exit node',
      'Offers networks',
      'In the tailnet since',
      'Key expires',
    ];
    folded.forEach(copies);
    fireEvent.press(button('Tailscale facts'));
    await waitFor(() => expect(screen.queryByText('Full name')).not.toBeOnTheScreen());
  },
);

test('a device whose neighbours are not known yet does not claim to be alone', async () => {
  hub.answer('get', '/devices', () => new Promise<never>(() => undefined));
  await openApp(hub, '/devices/desk?tab=facts');
  expect(await screen.findByText('Same network')).toBeOnTheScreen();
  expect(screen.queryByText('None of your devices')).toBeNull();
});

test('the page says when the devices beside it did not load', async () => {
  hub.fail('get', '/devices', 500);
  await openApp(hub, '/devices/desk?tab=facts');
  expect(await screen.findByText(/^Did not load: .*devices/)).toBeOnTheScreen();
});

test('a device elsewhere says how the hub reaches it, and nothing about a place', async () => {
  await openApp(hub, '/devices/server?tab=facts');
  expect(await screen.findByText('Through the relay nyc')).toBeOnTheScreen();
  copies('Connection');
  expect(screen.queryByText(/ocal address/)).toBeNull();
  expect(screen.queryByText('Same network')).toBeNull();
});

test('a computer whose Tailscale lost its own server says so while that lasts', async () => {
  const note = /Tailscale there lost the connection to its server/;
  devices = [mini, { ...server, lostLine: true }];
  await openApp(hub, '/devices/server');
  expect(await screen.findByText(note)).toBeOnTheScreen();
  devices = [mini, server];
  hub.publish({ type: 'device.updated', data: { deviceId: 'server' } });
  await waitFor(() => expect(screen.queryByText(note)).not.toBeOnTheScreen());
});

test('the owner names a place and says that it is home', async () => {
  devices = [
    mini,
    { ...desk, place: { id: home, address: '192.168.7.40', seenAt, isHome: false } },
  ];
  let asked: unknown;
  hub.answer('patch', '/places/{placeId}', ({ path, body }) => {
    asked = { path, body };
    const named = { id: home, address: '192.168.7.40', seenAt, isHome: true, name: 'The flat' };
    devices = [mini, { ...desk, place: named }];
    return undefined;
  });
  await openApp(hub, '/devices/desk?tab=facts');
  expect(await screen.findByText('Not home')).toBeOnTheScreen();
  fireEvent.press(button('Change Last place'));
  fireEvent.changeText(await screen.findByLabelText('Name'), ' The flat ');
  fireEvent.press(screen.getByRole('radio', { name: 'Yes' }));
  fireEvent.press(button('Save'));
  expect(await screen.findByText('The flat (home)')).toBeOnTheScreen();
  expect(asked).toEqual({ path: `/places/${home}`, body: { name: 'The flat', home: 'yes' } });
});

test('an old hub leaves out what it does not know', async () => {
  devices = [createDevice({ id: 'desk', os: 'windows', online: false })];
  await openApp(hub, '/devices/desk?tab=facts');
  expect(await screen.findByText('Short name')).toBeOnTheScreen();
  fireEvent.press(button('Tailscale facts'));
  expect(screen.getByText('Full name')).toBeOnTheScreen();
  for (const unknown of ['Exit node', 'Offers networks', 'In the tailnet since', 'Connection']) {
    expect(screen.queryByText(unknown)).toBeNull();
  }
});

test('the computer of the hub is marked in the list and in its details', async () => {
  await openApp(hub, '/devices');
  const row = await screen.findByRole('button', {
    name: 'mini, online, runs the hub. Show details',
  });
  expect(screen.getAllByText('Hub', { includeHiddenElements: true })).toHaveLength(1);
  fireEvent.press(row);
  expect(await screen.findByText('The hub runs here')).toBeOnTheScreen();
});

test('the list says who wakes a device, and offers no wake that nobody can send', async () => {
  await openApp(hub, '/devices');
  expect(
    await screen.findByRole('button', { name: 'Wake desk. mini will wake it' }),
  ).toBeOnTheScreen();
  await hub.connect();
  devices = [mini, { ...desk, wakeHelp: { chance: 'no-node', helpers: [] } }, server];
  hub.publish({ type: 'node.updated', data: { nodeId: 'mini' } });
  expect(await screen.findByRole('button', { name: 'More for desk' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Wake desk/ })).toBeNull();
});

test('the controls say who wakes a device before the press, or why nobody can', async () => {
  const open = await openApp(hub, '/devices/desk');
  expect(open.getPathname()).toBe('/devices/desk');
  expect(
    await screen.findByRole('button', { name: 'Wake on LAN, mini will wake it' }),
  ).toBeEnabled();
  await hub.connect();
  devices = [mini, { ...desk, wakeHelp: { chance: 'no-node', helpers: [] } }, server];
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
  expect(
    await screen.findByRole('button', {
      name: 'Wake on LAN, No other computer is on that can wake it',
    }),
  ).toBeDisabled();
});

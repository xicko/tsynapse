import type { Node, WakeCheck } from '@tsynapse/api';
import { screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { doubtAbout, fixOf } from './readiness';

const hub = installFakeHub();

const connected: Node = {
  id: 'desk',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '9.9.9',
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
  capabilities: ['agent'],
  withheldCapabilities: [],
};

const check = (name: string, state: WakeCheck['state'], card?: string): WakeCheck => ({
  name,
  state,
  ...(card ? { card } : {}),
});

async function openDevice(
  overrides: Parameters<typeof createDevice>[0],
  nodes: readonly Node[] = [],
) {
  const device = createDevice({
    id: 'desk',
    os: 'windows',
    wakeHelp: { chance: 'likely', helpers: ['mini'] },
    ...overrides,
  });
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
  hub.answer('get', '/nodes', { items: nodes });
  await openApp(hub, '/devices/desk?tab=facts');
  await screen.findByText('Short name');
}

const read = (state: 'ready' | 'not-ready' | 'unknown', ...checks: WakeCheck[]) => ({
  wakeReadiness: { state, checks, readAt: new Date(Date.now() - 3 * 60_000).toISOString() },
});

test('a computer that is ready says so, with what cannot be read from here', async () => {
  await openDevice(read('ready', check('cable', 'ok'), check('magic-packet', 'ok')));
  expect(screen.getByText('Ready to wake')).toBeOnTheScreen();
  expect(screen.getByText('Read 3 min ago')).toBeOnTheScreen();
  expect(screen.getByText(/BIOS or UEFI/)).toBeOnTheScreen();
});

test('what is missing is listed in order, with the place to put it right', async () => {
  await openDevice(
    read(
      'not-ready',
      check('cable', 'ok', 'Ethernet'),
      check('may-wake', 'missing', 'Ethernet'),
      check('fast-startup', 'missing'),
    ),
  );
  expect(screen.getByText('Not ready to wake')).toBeOnTheScreen();
  expect(screen.getByText('1. Ethernet may not wake the computer')).toBeOnTheScreen();
  expect(screen.getByText(/Allow this device to wake the computer/)).toBeOnTheScreen();
  expect(screen.getByText('2. Fast Startup is on')).toBeOnTheScreen();
  expect(screen.queryByText(/It could not read/)).toBeNull();
});

test('a command can be copied', async () => {
  await openDevice({
    os: 'linux',
    ...read('not-ready', check('magic-packet', 'missing', 'enp3s0')),
  });
  expect(screen.getByText('sudo ethtool -s enp3s0 wol g')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Copy the command' })).toBeOnTheScreen();
});

test('what could not be read is not known, never ready', async () => {
  await openDevice(read('unknown', check('cable', 'ok'), check('magic-packet', 'unknown')));
  expect(screen.getByText('Not known whether it can wake')).toBeOnTheScreen();
  expect(
    screen.getByText('It could not read whether its network card listens for the wake packet.'),
  ).toBeOnTheScreen();
  expect(screen.queryByText('Ready to wake')).toBeNull();
});

test('a computer whose node did not read it yet is not known', async () => {
  await openDevice({});
  expect(screen.getByText('Not known whether it can wake')).toBeOnTheScreen();
  expect(screen.getByText(/with tsynapse up to date/)).toBeOnTheScreen();
});

test('a computer that is on but may not look says how it can', async () => {
  await openDevice({}, [connected]);
  expect(await screen.findByText(/^tsynapse may not look there/)).toBeOnTheScreen();
  expect(screen.queryByText(/with tsynapse up to date/)).toBeNull();
});

test('a MacBook says what happens on battery, and that a shutdown is different', async () => {
  await openDevice({
    os: 'macOS',
    ...read('ready', check('network-access', 'ok'), check('battery', 'limited')),
  });
  expect(screen.getByText('It wakes only with the power adapter')).toBeOnTheScreen();
  expect(screen.getByText(/not after it was shut down/)).toBeOnTheScreen();
});

test('a Windows computer that waits for a login says so, and with which command it stops', async () => {
  await openDevice({ os: 'windows', ...read('ready', check('login', 'limited')) });
  expect(screen.getByText('Ready to wake')).toBeOnTheScreen();
  expect(screen.getByText('It waits for a login after a restart')).toBeOnTheScreen();
  expect(screen.getByText('tailscale set --unattended=true')).toBeOnTheScreen();
});

test.each([
  ['the computer of the hub', { hostsHub: true }],
  ['a phone', { os: 'android' }],
  ['any device of an old hub', { wakeHelp: undefined }],
] as const)('%s has nothing about waking', async (_, overrides) => {
  await openDevice({ ...read('ready'), ...overrides });
  expect(screen.queryByText(/to wake/)).toBeNull();
});

test('a command never holds a name that a shell could read as something else', () => {
  const fix = fixOf(check('magic-packet', 'missing', 'eth0; reboot'), { os: 'linux' });
  expect(fix.command).toBeUndefined();
});

test('a check from a newer node is still listed', () => {
  expect(fixOf(check('deep-sleep', 'missing'), { os: 'linux' })).toEqual({
    title: 'Deep sleep',
    help: 'This is not set up for waking.',
  });
});

test('the doubt before a wake names the first thing that is missing', () => {
  const { wakeReadiness } = read(
    'not-ready',
    check('cable', 'ok'),
    check('fast-startup', 'missing'),
  );
  expect(doubtAbout({ os: 'windows', wakeReadiness })).toBe(
    'The signal may not reach it: Fast Startup is on',
  );
  expect(doubtAbout({ os: 'windows' })).toBeUndefined();
});

test.each([
  { which: 'a Mac', overrides: read('ready', check('network-access', 'ok')) },
  { which: 'a Mac that runs the hub', overrides: { hostsHub: true } },
])('$which that may not use the local network names the way to allow it', async ({ overrides }) => {
  await openDevice({ os: 'macOS', cannotWakeOthers: true, ...overrides });
  expect(screen.getByText('It cannot wake other computers')).toBeOnTheScreen();
  expect(screen.getByText(/Privacy & Security > Local Network/)).toBeOnTheScreen();
});

test('a Mac that wakes others says nothing about it', async () => {
  await openDevice({ os: 'macOS', ...read('ready', check('network-access', 'ok')) });
  expect(screen.getByText('Ready to wake')).toBeOnTheScreen();
  expect(screen.queryByText('It cannot wake other computers')).not.toBeOnTheScreen();
});

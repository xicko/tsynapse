import type { AgentSession, Device, Node, Power, Terminal } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const startedAt = '2026-01-02T03:04:05Z';
const path = '/devices/{deviceId}/power';

const everything: Power = {
  actions: ['sleep', 'shut-down', 'restart', 'lock'],
  missing: [],
  forces: true,
  wakeUp: 'likely',
};

const node: Node = {
  id: 'desk',
  name: 'desk.example.test',
  displayName: 'desk',
  os: 'windows',
  arch: 'amd64',
  version: '1',
  connected: true,
  connectedAt: startedAt,
  capabilities: ['battery', 'wake', 'power'],
  withheldCapabilities: [],
};

const on = createDevice({
  id: 'desk',
  os: 'windows',
  config: { macAddress: '00:00:5e:00:53:01' },
  power: everything,
});
const off: Device = { ...on, online: false, power: undefined };

let device: Device;
let nodes: Node[];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const isOn = 'Wake on LAN, The computer is on. The app can wake it again';
const rest = 'Sleep or shut down, Or restart or lock it';

const sent = () =>
  hub.requests
    .filter((request) => request.method === 'POST' && request.path === '/devices/desk/power')
    .map(({ body }) => body);

const changed = (powerChange: Partial<NonNullable<Device['powerChange']>>): Device => ({
  ...device,
  powerChange: { action: 'sleep', forced: false, startedAt, state: 'leaving', ...powerChange },
});

async function open(shown: Device, tab = 'now') {
  device = shown;
  await openApp(hub, `/devices/desk?tab=${tab}`);
  await screen.findByRole('button', { name: tab === 'now' ? 'Copy IP' : 'Rename' });
  await hub.connect();
}

function update(next: Device) {
  device = next;
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
}

async function choose(action: string) {
  fireEvent.press(button(rest));
  fireEvent.press(await screen.findByRole('button', { name: action }));
}

async function sleep() {
  await choose('Sleep');
  await screen.findByText('Sleep: desk?');
  fireEvent.press(button('Sleep'));
}

beforeEach(() => {
  nodes = [node];
  hub.answer('get', '/devices', () => ({ items: [device] }));
  hub.answer('get', '/devices/{deviceId}', () => device);
  hub.answer('get', '/adb/connections', { items: [] });
  hub.answer('get', '/nodes', () => ({ items: nodes }));
  hub.answer('get', '/agent-sessions', { items: [] });
  hub.answer('get', '/terminals', { items: [] });
  hub.respond('post', path, () => new Response(null, { status: 202 }));
});

test('the place of Wake never turns into Sleep, and sleep asks first', async () => {
  hub.answer('get', '/terminals', { items: [{ id: 'one', nodeId: 'desk' } as Terminal] });
  hub.answer('post', '/devices/{deviceId}/wake', () => undefined as never);
  await open({ ...off, wakeHelp: { chance: 'likely', helpers: [] } });
  fireEvent.press(button(/^Wake on LAN, /));
  update({ ...on, power: { ...everything, wakeUp: 'no-node' } });
  const woken = 'Wake on LAN, The computer is on. Nothing that is on can wake it again';
  expect(await screen.findByRole('button', { name: woken })).toBeDisabled();
  await choose('Sleep');
  expect(await screen.findByText('Sleep: desk?')).toBeOnTheScreen();
  expect(
    screen.getByText(
      'This stands still until it wakes: 1 open terminal. No other connected computer can wake it again.',
    ),
  ).toBeOnTheScreen();
  fireEvent.press(button('Cancel'));
  await waitFor(() => expect(screen.queryByText('Sleep: desk?')).not.toBeOnTheScreen());
  await waitFor(() => expect(button(rest)).toBeEnabled());
  expect(sent()).toEqual([]);
});

test('sleep is followed until the computer is gone, and becomes Wake', async () => {
  const gate = createGate();
  hub.respond('post', path, async () => {
    await gate.pass();
    device = changed({});
    return new Response(null, { status: 202 });
  });
  await open(on);
  expect(button(isOn)).toBeDisabled();
  await sleep();
  await waitFor(() => expect(button(rest)).toBeBusy());
  fireEvent.press(button(rest));
  gate.open();
  expect(await screen.findByRole('button', { name: 'Going to sleep…' })).toBeBusy();
  expect(sent()).toEqual([{ action: 'sleep' }]);

  update({ ...off, powerChange: changed({ state: 'gone' }).powerChange });
  expect(await screen.findByRole('button', { name: /^Wake on LAN, Asleep since / })).toBeEnabled();
  expect(button(rest)).toBeDisabled();
  update(on);
  expect(await screen.findByRole('button', { name: isOn })).toBeDisabled();
  expect(button(rest)).toBeEnabled();
});

test('a shutdown asks first and names what would end', async () => {
  const running = { nodeId: 'desk' } as AgentSession;
  const elsewhere = { nodeId: 'laptop' } as AgentSession;
  hub.answer('get', '/agent-sessions', ({ query }) => ({
    items: query.state === 'idle' ? [] : [running, elsewhere],
  }));
  hub.answer('get', '/terminals', { items: [{ id: 'one', nodeId: 'desk' } as Terminal] });
  await open(on);
  await choose('Shut down');
  expect(await screen.findByText('Shut down: desk?')).toBeOnTheScreen();
  expect(
    screen.getByText(
      'This ends there: 3 running agents and 1 open terminal. A program with unsaved work may stop it.',
    ),
  ).toBeOnTheScreen();
  fireEvent.press(button('Cancel'));
  await waitFor(() => expect(screen.queryByText('Shut down: desk?')).not.toBeOnTheScreen());
  expect(sent()).toEqual([]);

  await waitFor(() => expect(button(rest)).toBeEnabled());
  await choose('Restart');
  await screen.findByText('Restart: desk?');
  fireEvent.press(button('Restart'));
  await waitFor(() => expect(sent()).toEqual([{ action: 'restart' }]));
});

test.each([
  ['no-card', /Nothing can wake it: no card is known$/, /Its network card is not known/],
  ['no-node', /Nothing that is on can wake it again$/, /No other connected computer can wake it/],
  ['unsure', /The app may not be able to wake it$/, /No other computer on its network is on now/],
  [
    'turned-off',
    /Waking is turned off in the settings$/,
    /Wake on LAN is turned off in the settings/,
  ],
] as const)('says that nothing may wake it again: %s', async (wakeUp, hint, warning) => {
  hub.fail('get', '/terminals', 503);
  await open({ ...on, power: { ...everything, wakeUp } });
  expect(screen.getByText(hint)).toBeOnTheScreen();
  await choose('Shut down');
  expect(await screen.findByText(warning)).toBeOnTheScreen();
  expect(screen.getByText(/^What runs there could not be checked\./)).toBeOnTheScreen();
});

test('a program that stops the shutdown is named, and only then may it be forced', async () => {
  await open(on);
  expect(screen.queryByRole('button', { name: 'Shut down anyway' })).toBeNull();
  update(changed({ action: 'shut-down' }));
  expect(await screen.findByRole('button', { name: 'Shutting down…' })).toBeBusy();
  update(changed({ action: 'shut-down', state: 'stayed' }));
  expect(await screen.findByText(/^desk is still on\. A program there may/)).toBeOnTheScreen();
  update(
    changed({
      action: 'shut-down',
      state: 'failed',
      reason: 'stopped by an editor',
      blocked: true,
    }),
  );
  expect(
    await screen.findByText('desk did not shut down. Stopped by an editor.'),
  ).toBeOnTheScreen();
  fireEvent.press(button('Shut down anyway'));
  expect(await screen.findByText('Shut down anyway: desk?')).toBeOnTheScreen();
  expect(screen.getByText(/Unsaved work in them is lost/)).toBeOnTheScreen();
  const [, agreed] = screen.getAllByRole('button', { name: 'Shut down anyway' });
  fireEvent.press(agreed ?? button('Shut down anyway'));
  await waitFor(() => expect(sent()).toEqual([{ action: 'shut-down', force: true }]));
});

test('what force cannot help with is not offered again', async () => {
  await open(on);
  update(changed({ state: 'stayed' }));
  expect(await screen.findByText(/Something there may keep it awake/)).toBeOnTheScreen();
  update(changed({ action: 'restart', state: 'failed', reason: 'no right to do it' }));
  expect(await screen.findByText('desk did not restart. No right to do it.')).toBeOnTheScreen();
  update(changed({ action: 'restart', state: 'stayed', forced: true }));
  expect(await screen.findByText(/^desk is still on/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /anyway/ })).toBeNull();
});

test('a lock acts at once, and what is missing says why', async () => {
  await open({
    ...on,
    power: {
      ...everything,
      actions: ['lock'],
      missing: [
        { action: 'sleep', reason: 'it never sleeps' },
        { action: 'restart', reason: 'it asks on its screen' },
      ],
    },
  });
  fireEvent.press(button(rest));
  expect(await screen.findByRole('button', { name: 'Sleep, it never sleeps' })).toBeDisabled();
  expect(
    await screen.findByRole('button', { name: 'Restart, it asks on its screen' }),
  ).toBeDisabled();
  fireEvent.press(button('Lock'));
  expect(await screen.findByText('desk is locked')).toBeOnTheScreen();
  expect(sent()).toEqual([{ action: 'lock' }]);
});

test('the computer of the hub can be neither turned off nor woken', async () => {
  await open({ ...on, hostsHub: true });
  expect(screen.getByRole('button', { name: 'Copy IP' })).toBeOnTheScreen();
  for (const name of [/^Sleep/, /^Wake/, /^Turn on sleep/, /MAC address/, rest]) {
    expect(screen.queryByRole('button', { name })).not.toBeOnTheScreen();
  }
});

test('a refusal says why and can be tried again', async () => {
  hub.fail('post', path, 503, { detail: 'the node is not connected' });
  await open(on);
  await sleep();
  expect(await screen.findByText('desk did not go to sleep')).toBeOnTheScreen();
  expect(screen.getByText('the node is not connected')).toBeOnTheScreen();
  await waitFor(() => expect(button(rest)).toBeEnabled());
});

test('a computer without it shows how to turn it on in its settings, and Now only once it is off', async () => {
  nodes = [
    {
      ...node,
      capabilities: ['battery', 'backup'],
      withheldCapabilities: [{ capability: 'terminal', reason: 'not trusted' }],
    },
  ];
  await open({ ...on, power: undefined }, 'settings');
  fireEvent.press(button('Allow sleep and shutdown'));
  expect(
    await screen.findByText(/tsyn\.exe" install --capabilities battery,terminal,power$/),
  ).toBeOnTheScreen();
  expect(screen.getByText(/run this command in PowerShell as administrator/)).toBeOnTheScreen();
  expect(button('Copy the command')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('tab', { name: 'Now' }));
  await screen.findByRole('button', { name: 'Copy IP' });
  expect(screen.queryByRole('button', { name: /^Wake on LAN/ })).toBeNull();
  update({ ...off, wakeHelp: { chance: 'likely', helpers: [] } });
  expect(await screen.findByRole('button', { name: /^Wake on LAN, It is off/ })).toBeEnabled();
  expect(screen.queryByRole('button', { name: rest })).toBeNull();
});

test('a computer that is off keeps both places, also without a known card', async () => {
  await open({ ...off, config: { batterySyncEnabled: true, alertsEnabled: true } });
  expect(button('Wake on LAN, No network card of it is known')).toBeDisabled();
  expect(button(rest)).toBeDisabled();
  update({ ...off, powerChange: changed({ action: 'restart', state: 'gone' }).powerChange });
  expect(await screen.findByRole('button', { name: 'Restarting…' })).toBeBusy();
});

test('a computer that is off says who will wake it, or why nobody can', async () => {
  await open({ ...off, wakeHelp: { chance: 'likely', helpers: [] } });
  const wake = 'Wake on LAN, It is off. A computer on its network will wake it';
  expect(button(wake)).toBeEnabled();
  update({ ...off, wakeHelp: { chance: 'turned-off', helpers: [] } });
  const refused = 'Wake on LAN, It is off. Waking is turned off in the settings';
  expect(await screen.findByRole('button', { name: refused })).toBeDisabled();
});

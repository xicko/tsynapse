import type { AgentProvider, Device, StartAgentsInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { savedDrafts } from '@/drafts/draft-store';
import { createDevice } from '@/testing/device-fixture';
import { installFakeAppState } from '@/testing/fake-app-state';
import { json } from '@/testing/fake-hub';

import { computer, installFakeAgents } from '../testing/fake-agents';

import type { ComputerChoice } from './choices';
import { useLastStartStore } from './last-start-store';

const agents = installFakeAgents();
const appState = installFakeAppState();
const { hub, known } = agents;
const minute = 60_000;
const prompt = 'Fix the checkout test and nothing else';
const folder = '/home/me/projects';

let desk: Device;

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.press(button(name));
const field = () => screen.getByLabelText('What should it do?');
const wakes = () => hub.countOf('post', '/devices/{deviceId}/wake');
const started = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => body as StartAgentsInputBody);

const deskAgents = [
  { nodeId: 'desk', name: 'claude', version: '2.1.0', directories: [folder] },
] as const;
const laptopAgents = [
  { nodeId: 'laptop', name: 'codex', version: '0.99.1', directories: ['/code'] },
] as const;

function turnOn(items: readonly AgentProvider[] = deskAgents) {
  desk = { ...desk, online: true };
  known.nodes = [computer('desk'), computer('laptop')];
  known.providers = { items: [...items, ...laptopAgents], problems: [] };
}

function tell() {
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
  hub.publish({ type: 'node.updated', data: { nodeId: 'desk' } });
}

const lastTime = (choices: Readonly<Record<string, ComputerChoice>>) =>
  act(() => useLastStartStore.getState().remember(hub.url, { policy: 'ask', choices }));

const onDesk: ComputerChoice = { provider: 'claude', directories: [folder], model: '' };

async function openStart() {
  const app = await agents.open('/agents/start');
  await screen.findByLabelText('What should it do?');
  await hub.connect();
  return app;
}

async function wakeAndStart(name = 'Wake and start') {
  fireEvent.changeText(field(), prompt);
  fireEvent.press(await screen.findByRole('button', { name }));
  await waitFor(() => expect(wakes()).toBe(1));
  await screen.findByRole('button', { name: 'Waking desk…' });
}

beforeEach(() => {
  desk = createDevice({
    id: 'desk',
    os: 'linux',
    online: false,
    config: { macAddress: '00:00:5e:00:53:01' },
    wakeHelp: { chance: 'likely', helpers: ['laptop'] },
  });
  known.nodes = [computer('desk', { connected: false }), computer('laptop')];
  known.providers = { items: [...laptopAgents], problems: [] };
  hub.answer('get', '/devices', () => ({ items: [desk, createDevice({ id: 'laptop' })] }));
  hub.respond('post', '/devices/{deviceId}/wake', () => {
    const lastWake = { startedAt: new Date().toISOString(), cameOnline: false, sure: true };
    desk = { ...desk, lastWake };
    return json(202, undefined);
  });
  hub.answer('post', '/agent-sessions', ({ body }) => ({
    items: ((body as StartAgentsInputBody).targets ?? []).map((target) =>
      agents.session({ ...target, prompt }),
    ),
  }));
});

test('one press wakes the computer of the last time and starts the agent once', async () => {
  lastTime({ desk: onDesk });
  const app = await openStart();
  expect(
    await screen.findByRole('checkbox', { name: 'desk. Off. laptop will wake it' }),
  ).toBeChecked();
  expect(screen.getByRole('checkbox', { name: folder })).toBeChecked();
  await wakeAndStart();
  expect(screen.getByText(/^Waiting for desk\..* Then the agent starts by itself\.$/)).toBeTruthy();
  expect(started()).toHaveLength(0);
  turnOn();
  tell();
  await waitFor(() => expect(app.getPathname()).toMatch(/^\/agents\/0197a000/));
  expect(started()).toEqual([
    {
      prompt,
      approvalPolicy: 'ask',
      targets: [{ nodeId: 'desk', provider: 'claude', directory: folder }],
    },
  ]);
  expect(wakes()).toBe(1);
});

test('a task that is changed meanwhile does not start by itself, and stays', async () => {
  lastTime({ desk: onDesk });
  await openStart();
  await wakeAndStart();
  fireEvent.changeText(field(), `${prompt}, please`);
  expect(await screen.findByText(/^You changed something/)).toBeOnTheScreen();
  press('Start when it is on');
  await screen.findByRole('button', { name: 'Waking desk…' });
  expect(wakes()).toBe(1);
  turnOn();
  tell();
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]?.prompt).toBe(`${prompt}, please`);
});

test('a second press between the computer and its agent does not start twice', async () => {
  lastTime({ desk: onDesk });
  await openStart();
  await wakeAndStart();
  turnOn([]);
  tell();
  expect(await screen.findByText(/^desk is on\. Waiting for tsynapse there\./)).toBeOnTheScreen();
  fireEvent(field(), 'keyPress', {
    nativeEvent: { key: 'Enter', metaKey: true },
    preventDefault: jest.fn(),
  });
  fireEvent.press(button('Waking desk…'));
  await agents.wait(1_000);
  expect(started()).toHaveLength(0);
  turnOn();
  tell();
  await waitFor(() => expect(started()).toHaveLength(1));
  await agents.wait(5_000);
  expect(started()).toHaveLength(1);
});

test('several computers start together, once the last one is there', async () => {
  lastTime({ desk: onDesk, laptop: { provider: 'codex', directories: ['/code'], model: '' } });
  await openStart();
  await wakeAndStart('Wake and start 2 agents');
  await agents.wait(minute);
  expect(started()).toHaveLength(0);
  turnOn();
  tell();
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]?.targets).toHaveLength(2);
});

test('a computer that was never used is woken first and then chosen', async () => {
  await openStart();
  press('Wake desk');
  await waitFor(() => expect(wakes()).toBe(1));
  turnOn();
  tell();
  expect(await screen.findByRole('checkbox', { name: 'desk. Claude Code' })).toBeChecked();
  expect(screen.getByRole('checkbox', { name: folder })).toBeChecked();
  await agents.wait(5_000);
  expect(started()).toHaveLength(0);
});

test('the folders of earlier sessions can be chosen while the computer is off', async () => {
  agents.session({ nodeId: 'desk', directory: '/srv/shop' });
  await openStart();
  fireEvent.press(await screen.findByRole('checkbox', { name: /^desk\. Off/ }));
  expect(screen.getByRole('checkbox', { name: '/srv/shop' })).toBeChecked();
  expect(screen.getByText(/^Claude Code, as last time/)).toBeOnTheScreen();
  expect(button('Wake and start')).toBeEnabled();
});

test('a computer of the last start can be left out and chosen again', async () => {
  lastTime({ desk: onDesk });
  await openStart();
  const box = () => screen.getByRole('checkbox', { name: /^desk\. Off/ });
  await screen.findByRole('checkbox', { name: /^desk\. Off/ });
  fireEvent.press(box());
  expect(box()).not.toBeChecked();
  expect(button('Start')).toBeOnTheScreen();
  fireEvent.press(box());
  expect(box()).toBeChecked();
  expect(button('Wake and start')).toBeOnTheScreen();
});

test('leaving the page starts nothing and keeps the task', async () => {
  lastTime({ desk: onDesk });
  await openStart();
  await wakeAndStart();
  act(() => router.navigate('/devices'));
  await agents.wait(1_000);
  turnOn();
  tell();
  await agents.wait(5_000);
  expect(started()).toHaveLength(0);
  expect(JSON.stringify(savedDrafts())).toContain(prompt);
});

test('after a long time in the background nothing starts, and the app asks again', async () => {
  lastTime({ desk: onDesk });
  await openStart();
  await wakeAndStart();
  appState.change('background');
  turnOn();
  await agents.wait(30 * minute);
  appState.change('active');
  tell();
  expect(await screen.findByText(/^desk is on now\. You asked a while ago/)).toBeOnTheScreen();
  expect(started()).toHaveLength(0);
  expect(field().props['value']).toBe(prompt);
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
});

test('a computer that comes without its agent says so, and nothing starts', async () => {
  lastTime({ desk: onDesk });
  await openStart();
  await wakeAndStart();
  turnOn([]);
  tell();
  await agents.wait(1_000);
  await agents.wait(minute + 1_000);
  expect(
    await screen.findByText('desk is on, but the agent that you chose does not answer there.'),
  ).toBeOnTheScreen();
  expect(started()).toHaveLength(0);
});

describe('a plan first', () => {
  const wanted = () => screen.getByRole('switch', { name: 'Plan first' });
  const plans = (can: boolean) => [{ ...deskAgents[0], plans: can }] as const;

  beforeEach(() => {
    act(() =>
      useLastStartStore
        .getState()
        .remember(hub.url, { policy: 'ask', planFirst: true, choices: { desk: onDesk } }),
    );
  });

  test('is shown and kept while the computer is off', async () => {
    await openStart();
    expect(await screen.findByRole('switch', { name: 'Plan first' })).toBeChecked();
    await wakeAndStart();
    turnOn(plans(true));
    tell();
    await waitFor(() => expect(started()).toHaveLength(1));
    expect(started()[0]?.planFirst).toBe(true);
  });

  test('is never dropped without a word when the agent there cannot plan', async () => {
    await openStart();
    await wakeAndStart();
    turnOn(plans(false));
    tell();
    expect(
      await screen.findByText(/^desk is on, but nothing started\. Plan first: Not possible yet/),
    ).toBeOnTheScreen();
    expect(started()).toHaveLength(0);
    expect(wanted()).toBeChecked();
  });
});

test('the computer of the hub is never offered for waking', async () => {
  desk = { ...desk, hostsHub: true };
  lastTime({ desk: onDesk });
  await openStart();
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
  expect(button('Start')).toBeOnTheScreen();
});

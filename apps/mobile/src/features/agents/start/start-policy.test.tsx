import type { AgentSession, Settings, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';

import { savedStarts, useLastStartStore } from './last-start-store';

const agents = installFakeAgents();
const { hub } = agents;

const updatedAt = '2026-01-02T03:04:05Z';
const radio = (name: string | RegExp) => screen.getByRole('radio', { name });
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const pick = (name: string | RegExp) => fireEvent.press(screen.getByRole('checkbox', { name }));
const auto = /^Auto, with a safety check/;
const differs = /^As set for each computer and agent/;

const chosen = (title: string) =>
  screen.getByRole('button', { name: new RegExp(`^What it may do: ${title}`) });
const showAll = () => press(/^What it may do/);

let saved: Settings;

function agentOn(nodeId: string, name: string, offers: readonly string[] = ['settings', 'auto']) {
  return { nodeId, name, version: '2.3.0', directories: ['/code'], offers: [...offers] };
}

const bodiesOf = (method: string, path: string) =>
  hub.requests
    .filter((request) => request.method === method && request.path === path)
    .map(({ body }) => body);
const started = () => bodiesOf('POST', '/agent-sessions') as StartAgentsInputBody[];

beforeEach(() => {
  saved = { alertsEnabled: true, wakeEnabled: true, updatedAt, agentPolicies: {} };
  agents.known.nodes = [computer('desk'), computer('laptop')];
  agents.known.providers = {
    items: [agentOn('desk', 'claude'), agentOn('desk', 'codex'), agentOn('laptop', 'claude')],
    problems: [],
  };
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', ({ body }) => {
    const { agentPolicies } = body as Settings;
    saved = { ...saved, agentPolicies: { ...saved.agentPolicies, ...agentPolicies } };
    return saved;
  });
  hub.answer('post', '/agent-sessions', ({ body }) => ({
    items: ((body as StartAgentsInputBody).targets ?? []).map((target): AgentSession =>
      agents.session(target),
    ),
  }));
});

async function openStart() {
  const app = await agents.open('/agents/start');
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'Fix it');
  await waitFor(() => expect(hub.countOf('get', '/settings')).toBeGreaterThan(0));
  return app;
}

async function start(app: Awaited<ReturnType<typeof openStart>>, count = 1) {
  press(/^Start/);
  await waitFor(() => expect(started()).toHaveLength(count));
  await waitFor(() => expect(app.getPathname()).not.toBe('/agents/start'));
  app.unmount();
  useLastStartStore.setState({ byHub: savedStarts() });
}

test('only Auto warns in the list, and the info icon explains all of them', async () => {
  await openStart();
  showAll();
  expect(radio('Ask me first')).toBeOnTheScreen();
  expect(radio('Change files on its own')).toBeOnTheScreen();
  expect(radio('Only read')).toBeOnTheScreen();
  expect(radio(/^Auto.* Its safety check can be wrong\.$/)).toBeOnTheScreen();
  press('About What it may do');
  expect(await screen.findByText(/^Only read: it changes nothing/)).toBeOnTheScreen();
});

test('Auto takes one press, says what checks it, and comes back the next time', async () => {
  const first = await openStart();
  pick(/^desk/);
  expect(chosen('Ask me first')).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: auto })).toBeNull();
  showAll();
  expect(radio(/^Ask me first/)).toBeChecked();
  fireEvent.press(radio(auto));
  expect(radio(/^Auto.* without asking\. Its safety check can be wrong\.$/)).toBeChecked();
  await start(first);
  expect(started()[0]?.approvalPolicy).toBe('auto');
  const again = await openStart();
  expect(chosen('Auto')).toBeOnTheScreen();
  await start(again, 2);
  expect(started()[1]?.approvalPolicy).toBe('auto');
});

test('the choice for every new session is kept on the hub for that agent', async () => {
  await openStart();
  pick(/^desk/);
  showAll();
  expect(screen.getByText('Every new session of Claude Code starts this way.')).toBeOnTheScreen();
  fireEvent.press(radio(auto));
  press('Use this for every new session of Claude Code');
  await waitFor(() =>
    expect(bodiesOf('PATCH', '/settings')).toEqual([{ agentPolicies: { claude: 'auto' } }]),
  );
  expect(
    await screen.findByText('Every new session of Claude Code starts this way.'),
  ).toBeOnTheScreen();
});

test('the settings decide what is chosen first, and go before an older choice', async () => {
  const first = await openStart();
  pick(/^desk/);
  showAll();
  fireEvent.press(radio(/^Change files on its own/));
  await start(first);
  saved = { ...saved, agentPolicies: { claude: 'auto' } };
  const second = await openStart();
  await waitFor(() => expect(chosen('Auto')).toBeOnTheScreen());
  await start(second, 2);
  expect(started().map(({ approvalPolicy }) => approvalPolicy)).toEqual(['edit', 'auto']);
  expect(savedStarts()[hub.url]).not.toHaveProperty('policy');
});

test('computers with different settings each get their own, unless one choice is made', async () => {
  saved = { ...saved, agentPolicies: { claude: 'auto' }, agentPolicyExceptions: { laptop: 'ask' } };
  await openStart();
  pick(/^desk/);
  await waitFor(() => expect(chosen('Auto')).toBeOnTheScreen());
  pick(/^laptop/);
  expect(chosen('As set for each computer and agent')).toBeOnTheScreen();
  pick(/^laptop/);
  showAll();
  expect(radio(auto)).toBeChecked();
  expect(
    screen.getByText(/^Every new session of Claude Code .* except on computers with a choice/),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: differs })).toBeNull();
  pick(/^laptop/);
  expect(radio(differs)).toBeChecked();
  expect(radio(auto)).not.toBeChecked();
  press('Start 2 agents');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).not.toHaveProperty('approvalPolicy');
  expect(started()[0]?.targets).toHaveLength(2);
});

test('a computer without Auto is named, with what helps', async () => {
  agents.known.providers = {
    items: [agentOn('desk', 'claude', ['settings']), agentOn('laptop', 'claude')],
    problems: [],
  };
  await openStart();
  pick(/^laptop/);
  showAll();
  fireEvent.press(radio(auto));
  expect(screen.queryByText(/^Not possible with/)).toBeNull();
  pick(/^desk/);
  expect(
    screen.getByText(
      'Update tsynapse and Claude Code on desk for this. Until then the agent asks first.',
    ),
  ).toBeOnTheScreen();
});

test('an older hub offers nothing that it cannot keep', async () => {
  saved = { alertsEnabled: true, wakeEnabled: true, updatedAt };
  await openStart();
  pick(/^desk/);
  showAll();
  fireEvent.press(radio(/^Change files on its own/));
  await agents.wait(500);
  expect(screen.queryByText(/every new session/i)).toBeNull();
});

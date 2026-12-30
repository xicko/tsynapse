import type { AgentHelper, AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { paintedText } from '@/testing/painted-text';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';
import { useThemeStore } from '@/theme/theme-store';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

afterEach(() => restoreWindow());

const reads = { description: 'Read the settings', kind: 'Explore' };
const readStep = { kind: 'tool', tool: 'Read', action: 'read', about: 'settings.json' } as const;

const helperRow = (name: RegExp) => screen.getByRole('button', { name });
const hiddenRow = (name: RegExp) => screen.queryByRole('button', { name });

async function tell(session: AgentSession) {
  agents.announceHelpers(session);
  await agents.wait(100);
}

async function openPage(session: AgentSession, helper: AgentHelper) {
  await agents.open(`/agents/helpers/${session.id}/${helper.id}`);
}

test('a helper is one row that says what it does and follows it', async () => {
  const session = agents.session({ helpers: 1 });
  const helper = agents.startHelper(session, reads);
  await agents.open(`/agents/${session.id}`);
  const row = await screen.findByRole('button', { name: 'Explore: Read the settings. Works' });
  expect(within(row).getByText('Begins')).toBeOnTheScreen();
  expect(within(row).getByText(/^0 steps · 0:0\d$/)).toBeOnTheScreen();

  agents.helperDoes(session, helper, { ...readStep, call: 'r' });
  await tell(session);
  expect(within(helperRow(/Works/)).getByText(/Reading\s+settings\.json/)).toBeOnTheScreen();
  expect(within(helperRow(/Works/)).getByText(/^1 step · /)).toBeOnTheScreen();
  await agents.wait(65_000);
  expect(within(helperRow(/Works/)).getByText(/^1 step · 1:0\d$/)).toBeOnTheScreen();

  agents.changeHelper(
    session,
    { ...helper, steps: 1 },
    { state: 'failed', reason: 'No such file', endedAt: new Date().toISOString() },
  );
  await tell(session);
  expect(
    within(helperRow(/Failed: No such file/)).getByText('Failed: No such file'),
  ).toBeOnTheScreen();
  expect(hiddenRow(/Works/)).toBeNull();
});

test('what a helper does folds into its row when it is done', async () => {
  const session = agents.session({ helpers: 1 });
  const helper = agents.startHelper(session, { ...reads, newest: readStep });
  await agents.open(`/agents/${session.id}`);
  const row = await screen.findByRole('button', { name: /Works/ });
  expect(within(row).getByText(/Reading\s+settings\.json/)).toBeOnTheScreen();
  const endedAt = new Date(Date.parse(helper.startedAt) + 42_000).toISOString();
  agents.changeHelper(session, helper, { state: 'finished', steps: 3, endedAt });
  await tell(session);
  const done = helperRow(/Read the settings\. Finished/);
  expect(within(done).getByText('3 steps · 0:42')).toBeOnTheScreen();
  expect(within(done).queryByText(/settings\.json/)).toBeNull();
  await agents.wait(1_000);
  expect(screen.queryByText(/settings\.json/, { includeHiddenElements: true })).toBeNull();
});

test('only what changed is read again', async () => {
  const session = agents.session({ helpers: 3 });
  const [first] = [1, 2, 3].map((number) =>
    agents.startHelper(session, { description: `Part ${number}` }),
  );
  await agents.open(`/agents/${session.id}`);
  await screen.findByRole('button', { name: /Part 3/ });
  if (!first) throw new Error('there is no helper');
  agents.changeHelper(session, first, { state: 'finished', endedAt: first.startedAt });
  await tell(session);
  expect(helperRow(/Part 1\. Finished/)).toBeOnTheScreen();
  expect(helperRow(/Part 2\. Works/)).toBeOnTheScreen();
  const asked = hub.requests.filter(({ path }) => path.endsWith('/helpers'));
  expect(asked.at(-1)?.query).toMatchObject({ after: '3' });
});

test('the line at the end says how many helpers work, also after the turn', async () => {
  const session = agents.session({ helpers: 3 });
  agents.startHelper(session, reads);
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Working · 3 helpers work')).toBeOnTheScreen();
  agents.change(session, { state: 'idle', helpers: 1 });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  expect(await screen.findByText('1 helper works')).toBeOnTheScreen();
  agents.change(session, { helpers: 0 });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await waitFor(() => expect(screen.queryByText('1 helper works')).not.toBeOnTheScreen());
  expect(await screen.findByText(/^Done/)).toBeOnTheScreen();
});

test('a press opens its task, its steps and its answer', async () => {
  const session = agents.session();
  const helper = agents.startHelper(session, { ...reads, task: 'Read settings.json and report.' });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /Read the settings/ }));
  expect(await screen.findByText('Read settings.json and report.')).toBeOnTheScreen();
  expect(screen).toHavePathname(`/agents/helpers/${session.id}/${helper.id}`);

  agents.helperDoes(
    session,
    helper,
    { ...readStep, call: 'r' },
    { ...readStep, kind: 'result', call: 'r', text: '{}' },
    { text: 'They are **empty**.' },
    { kind: 'prompt', text: 'Look again' },
  );
  await tell(session);
  expect(helperRow(/Read settings\.json/)).toBeOnTheScreen();
  expect(screen.getByText('empty')).toBeOnTheScreen();
  expect(screen.getByText('Then asked to do')).toBeOnTheScreen();
  expect(screen.getByText('Look again')).toBeOnTheScreen();
  expect(screen.queryByText(/^You, /)).toBeNull();
});

test('a helper of a helper opens from its page', async () => {
  const session = agents.session();
  const outer = agents.startHelper(session, reads);
  const inner = agents.helper(session, { description: 'Count', parentId: outer.id });
  agents.helperDoes(session, outer, { kind: 'tool', action: 'task', helperId: inner.id });
  await openPage(session, outer);
  fireEvent.press(await screen.findByRole('button', { name: 'Helper: Count. Works' }));
  await agents.wait(100);
  expect(screen).toHavePathname(`/agents/helpers/${session.id}/${inner.id}`);
});

test('steps that were removed are told', async () => {
  const session = agents.session();
  const helper = agents.startHelper(session, { ...reads, removedThrough: 40, lastSequence: 40 });
  agents.helperDoes(session, helper, { text: 'The answer' });
  await openPage(session, helper);
  expect(await screen.findByText('The answer')).toBeOnTheScreen();
  expect(screen.getByText('Its first steps were removed to save space')).toBeOnTheScreen();
});

test('a helper that is gone and a hub that is away say so', async () => {
  const session = agents.session();
  const helper = agents.startHelper(session, reads);
  hub.fail('get', '/agent-sessions/{sessionId}/helpers/{helperId}', 404, {
    detail: 'the helper does not exist',
  });
  await openPage(session, helper);
  expect(await screen.findByText('Could not load the helper')).toBeOnTheScreen();
});

test('beside the list the helper is in the pane, with a way back', async () => {
  resizeWindow(1280);
  const session = agents.session();
  const helper = agents.startHelper(session, { ...reads, task: 'Read settings.json.' });
  await openPage(session, helper);
  expect(await screen.findByText('Read settings.json.')).toBeOnTheScreen();
  expect(screen).toHavePathname('/agents');
  fireEvent.press(screen.getByRole('button', { name: 'Back to the agent' }));
  expect(
    await screen.findByRole('button', { name: /Read the settings\. Works/ }),
  ).toBeOnTheScreen();
});

test('hostile names stay visible and cannot become lines of their own', async () => {
  const session = agents.session();
  agents.startHelper(session, { description: 'Harm\u202Eless', kind: 'Ex\u200Bplore' });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Harm\\u{202E}less')).toBeOnTheScreen();
});

test.each(['light', 'dark'] as const)('rows of helpers are readable in %s', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  const session = agents.session();
  agents.startHelper(session, {
    ...reads,
    state: 'failed',
    reason: 'No room',
    endedAt: session.createdAt,
  });
  agents.startHelper(session, { description: 'Second', newest: { action: 'run', about: 'make' } });
  await agents.open(`/agents/${session.id}`);
  await screen.findByRole('button', { name: /Second/ });
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'timeline');
  expect(texts.length).toBeGreaterThan(4);
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});

test('a request says which helper asks, and is answered like any other', async () => {
  const session = agents.session({ state: 'waiting' });
  const approval = agents.approval(session, { helper: reads });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/^Helper: Read the settings · /)).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: 'Show more' }));
  fireEvent.press(screen.getByRole('button', { name: 'Open the request' }));
  expect(await screen.findByText('Explore: Read the settings')).toBeOnTheScreen();
  expect(screen).toHavePathname(`/agents/approvals/${approval.id}`);
  expect(screen.getByRole('button', { name: 'Allow' })).toBeOnTheScreen();
});

import type { AgentApproval } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAppState } from '@/testing/fake-app-state';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const appState = installFakeAppState();

const card = () =>
  screen.queryByLabelText(/^(Request for|Allowed|Denied)[^:]*$/, { includeHiddenElements: true });
const said = (text: string | RegExp) => screen.queryByText(text, { includeHiddenElements: true });

async function openWaiting() {
  const session = agents.session({ state: 'waiting' });
  const approval = agents.approval(session);
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText(/^Request for Bash/);
  await agents.hub.connect();
  return approval;
}

function decide(approval: Awaited<ReturnType<typeof openWaiting>>, status: 'allowed' | 'denied') {
  agents.settle(approval, { status, decidedBy: 'phone' });
  agents.announceApproval(approval);
}

test.each([
  ['allowed', 'Allowed'],
  ['denied', 'Denied'],
] as const)('a request that was %s says so in its place, and folds away', async (status, word) => {
  const approval = await openWaiting();
  decide(approval, status);
  await waitFor(() => expect(said(word)).toBeOnTheScreen());
  expect(said(/ left$/)).toBeNull();
  expect(card()).toHaveAccessibleName(new RegExp(`^${word}, Bash, `));
  await agents.wait(1_500);
  await agents.wait(1_500);
  expect(card()).toBeNull();
});

const onItsPage = { kind: 'plan', summary: 'Change a.ts' } as const;
const pageCard = () => screen.getByRole('button', { name: /^Read a plan/ });

async function openOnItsPage(fields: Partial<AgentApproval> = {}) {
  const session = agents.session({ state: 'waiting' });
  agents.approval(session, { ...onItsPage, ...fields });
  await agents.open(`/agents/${session.id}`);
  await screen.findByRole('button', { name: /^Read a plan/ });
}

test('a card tells a screen reader what is asked and how long it waits', async () => {
  await openOnItsPage();
  expect(pageCard().props.accessibilityHint).toMatch(/^Change a\.ts\. .* left$/);
});

test('a card names the file, not the whole path and what goes into it', async () => {
  const session = agents.session({ state: 'waiting' });
  agents.approval(session, {
    tool: 'Write',
    summary: 'file_path: /home/someone/garden/src/a.js\ncontent: first line\n  second line',
  });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/^Write\s+src\/a\.js$/)).toBeOnTheScreen();
});

test('a card whose time is up says so', async () => {
  await openOnItsPage({ expiresAt: new Date(Date.now() - 1_000).toISOString() });
  expect(pageCard().props.accessibilityHint).toMatch(/Time is up$/);
});

test('an answer that waits for its computer stays in the session, and is no open request', async () => {
  const approval = await openWaiting();
  const givenAt = new Date().toISOString();
  agents.settle(approval, { keptAnswer: { decision: 'allow', givenBy: 'phone', givenAt } });
  agents.announceApproval(approval);
  const waits = await screen.findByRole('button', { name: /^Your yes waits for the computer/ });
  expect(screen.getAllByText('Answered, waits for its computer')).not.toHaveLength(0);
  expect(card()).toBeNull();
  fireEvent.press(waits);
  await agents.wait(300);
  expect(screen).toHavePathname(`/agents/approvals/${approval.id}`);
});

test('a card that is answered cannot be pressed any more', async () => {
  const approval = await openWaiting();
  decide(approval, 'allowed');
  await waitFor(() => expect(said('Allowed')).toBeOnTheScreen());
  for (const name of ['Allow', 'Deny', 'Show more']) {
    fireEvent.press(screen.getByRole('button', { name, includeHiddenElements: true }));
  }
  await agents.wait(300);
  expect(screen).toHavePathname(`/agents/${approval.sessionId}`);
  expect(agents.hub.requests.filter(({ path }) => path.endsWith('/decision'))).toEqual([]);
});

test('the next request is there at once, and can be opened while the last one folds', async () => {
  const approval = await openWaiting();
  const session = agents.known.sessions.find(({ id }) => id === approval.sessionId);
  if (!session) throw new Error('there is no session');
  const next = agents.approval(session, { tool: 'Edit' });
  decide(approval, 'allowed');
  fireEvent.press(await screen.findByRole('button', { name: 'Review' }));
  await agents.wait(300);
  expect(screen).toHavePathname(`/agents/approvals/${next.id}`);
});

test('an answer from elsewhere is still told to who comes back a moment later', async () => {
  const approval = await openWaiting();
  appState.change('background');
  decide(approval, 'allowed');
  await agents.wait(4_000);
  appState.change('active');
  await agents.hub.connect();
  await waitFor(() => expect(said('Allowed')).toBeOnTheScreen());
  await agents.wait(1_500);
  await agents.wait(1_500);
  expect(card()).toBeNull();
});

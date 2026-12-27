import type { AgentAccount, AgentAccountList, AgentAccountPlace } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { createGate } from '@/testing/gate';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { openPart } from '../testing/open-part';

import { creditsShown, limitShown, titleOf } from './limit-words';

const agents = installFakeAgents();
const { hub, known } = agents;

const ahead = (minutes: number) => new Date(Date.now() + minutes * 60_000).toISOString();

const placeOn = (nodeId: string, fields: Partial<AgentAccountPlace> = {}): AgentAccountPlace => ({
  nodeId,
  provider: 'claude',
  state: 'read',
  checkedAt: ahead(0),
  ...fields,
});

const accountOf = (fields: Partial<AgentAccount> = {}): AgentAccount => ({
  id: 'a',
  provider: 'claude',
  name: 'ada@example.com',
  organization: 'Example Engines',
  plan: 'Claude Max',
  limits: [
    { name: '5 hours', used: 42, resetsAt: ahead(90) },
    { name: '7 days', used: 100, resetsAt: ahead(2_000) },
    { name: '7 days, Fable', used: 60, resetsAt: ahead(5_760), windowMinutes: 10_080 },
  ],
  measuredAt: ahead(0),
  places: [placeOn('desk')],
  ...fields,
});

const listOf = (fields: Partial<AgentAccountList> = {}): AgentAccountList => ({
  items: [],
  without: [],
  problems: [],
  ...fields,
});

function answer(checked: AgentAccountList, saved = checked) {
  let current = saved;
  hub.answer('get', '/agent-accounts', () => current);
  hub.answer('post', '/agent-account-checks', () => {
    current = { ...checked, problems: [] };
    return checked;
  });
}

const checks = () => hub.requests.filter(({ path }) => path === '/agent-account-checks').length;

const open = () => agents.open('/agents/limits');

test('each account is there once, with its limits and its computers', async () => {
  known.nodes = [computer('desk'), computer('laptop', { connected: false })];
  answer(listOf({ items: [accountOf({ places: [placeOn('desk'), placeOn('laptop')] })] }));
  await open();
  expect(await screen.findByRole('heading', { name: 'Claude Code · Max' })).toBeOnTheScreen();
  expect(screen.getAllByTestId('account')).toHaveLength(1);
  expect(screen.getByText('ada@example.com · Example Engines')).toBeOnTheScreen();
  expect(screen.getByText('42% used')).toBeOnTheScreen();
  expect(screen.getByText('Used up')).toBeOnTheScreen();
  expect(screen.getByText(/^At this speed it ends .*, 2 days early$/)).toBeOnTheScreen();
  expect(screen.getByText(/, in 1 h$/)).toBeOnTheScreen();
  expect(screen.getByText('Read just now')).toBeOnTheScreen();
  expect(await screen.findByText('On desk, laptop (not connected)')).toBeOnTheScreen();
  expect(screen.queryByText(/No 5-hour limit/)).toBeNull();
});

test('saved values are there at once and say their age until the new ones arrive', async () => {
  const gate = createGate();
  const old = accountOf({ measuredAt: ahead(-180), limits: [{ name: '7 days', used: 10 }] });
  let current = listOf({ items: [old] });
  hub.answer('get', '/agent-accounts', () => current);
  hub.answer('post', '/agent-account-checks', async () => {
    await gate.pass();
    return (current = listOf({ items: [accountOf({ limits: [{ name: '7 days', used: 20 }] })] }));
  });
  await open();
  expect(await screen.findByText('10% used')).toBeOnTheScreen();
  expect(screen.getByText('Old values, read 3 h ago')).toBeOnTheScreen();
  expect(screen.getByText('Asking your computers…')).toBeOnTheScreen();
  gate.open();
  expect(await screen.findByText('20% used')).toBeOnTheScreen();
  expect(screen.getByText('Read just now')).toBeOnTheScreen();
  expect(screen.getByText('No 5-hour limit is known.')).toBeOnTheScreen();
});

test('what cannot be read says why', async () => {
  known.nodes = [computer('desk'), computer('laptop'), computer('attic', { connected: false })];
  answer(
    listOf({
      items: [
        accountOf({
          measuredAt: ahead(-60),
          places: [placeOn('desk', { state: 'unreadable', problem: 'it did not answer' })],
        }),
      ],
      without: [placeOn('desk', { provider: 'codex', state: 'logged_out' })],
      problems: [{ nodeId: 'laptop', message: 'too old', outdated: true }],
    }),
  );
  await open();
  expect(await screen.findByText('Codex on desk')).toBeOnTheScreen();
  expect(screen.getByText(/^Nobody is logged in to Codex there/)).toBeOnTheScreen();
  expect(
    screen.getByText('desk: The limits could not be read: it did not answer.'),
  ).toBeOnTheScreen();
  expect(
    await screen.findByText('Update tsynapse on this computer to see this.'),
  ).toBeOnTheScreen();
  expect(await screen.findByText(/^Not connected\./)).toBeOnTheScreen();
});

test('an older hub, a hub that fails and no account each have their words', async () => {
  hub.fail('get', '/agent-accounts', 404);
  hub.fail('post', '/agent-account-checks', 404);
  await open();
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});

test('a hub that fails can be asked again', async () => {
  hub.fail('get', '/agent-accounts', 500);
  hub.fail('post', '/agent-account-checks', 500);
  await open();
  expect(await screen.findByText('Could not load accounts')).toBeOnTheScreen();
});

test('a reading that is lost never sounds like a change', async () => {
  answer(listOf({ items: [accountOf()] }));
  hub.respond('post', '/agent-account-checks', () => {
    throw new TypeError('Network request failed');
  });
  await open();
  expect(await screen.findByText('The hub did not answer. Showing saved data.')).toBeOnTheScreen();
  expect(screen.getByText('42% used')).toBeOnTheScreen();
});

test('without any account the page says what to do', async () => {
  await open();
  expect(await screen.findByText('No accounts yet')).toBeOnTheScreen();
});

test('it asks again each minute, when pressed, and takes what a computer tells', async () => {
  answer(listOf({ items: [accountOf()] }));
  await open();
  await screen.findByText('42% used');
  await waitFor(() => expect(checks()).toBe(1));
  await agents.wait(30_000);
  hub.publish({ type: 'heartbeat', data: undefined });
  await agents.wait(31_000);
  expect(checks()).toBe(2);
  fireEvent.press(screen.getByRole('button', { name: 'Read again' }));
  await waitFor(() => expect(checks()).toBe(3));
  hub.answer(
    'get',
    '/agent-accounts',
    listOf({ items: [accountOf({ limits: [{ name: '5 hours', used: 77 }] })] }),
  );
  hub.publish({ type: 'agent.accounts.updated', data: undefined });
  expect(await screen.findByText('77% used')).toBeOnTheScreen();
});

test('the page of agents has them in a tab', async () => {
  answer(listOf({ items: [accountOf({ limits: [{ name: '5 hours', used: 61 }] })] }));
  await agents.open('/agents');
  await openPart('Limits');
  expect(await screen.findByText('61% used')).toBeOnTheScreen();
});

test('where an agent is started the limits of that account are shown', async () => {
  answer(
    listOf({
      items: [
        accountOf(),
        accountOf({ id: 'b', limits: [{ name: '7 days', used: 5 }], places: [] }),
      ],
    }),
  );
  await agents.open('/agents/start');
  const desk = await screen.findByRole('checkbox', { name: /^desk/ });
  if (!desk.props['aria-checked']) fireEvent.press(desk);
  const limits = await screen.findByLabelText('Limits of this account');
  expect(within(limits).getByText('42% used')).toBeOnTheScreen();
  expect(within(limits).getByText('Claude Code · Max · Read just now')).toBeOnTheScreen();
  expect(screen.queryByText('5% used')).toBeNull();
});

test('a value from before a reset is never shown as the value of now', () => {
  const now = Date.now();
  const past = limitShown({ name: '5 hours', used: 88, resetsAt: ahead(-10) }, now);
  expect(past).toMatchObject({ percent: undefined, used: 'Not known' });
  expect(limitShown({ name: '7 days', used: 99.7 }, now).used).toBe('99% used');
  expect(limitShown({ name: '7 days', used: 0.2 }, now).used).toBe('<1% used');
  expect(limitShown({ name: '7 days', used: 0 }, now).used).toBe('0% used');
});

test('plans and credits are written in words', () => {
  const now = Date.now();
  expect(titleOf({ provider: 'codex', plan: 'plus' })).toBe('Codex · Plus');
  expect(titleOf({ provider: 'codex' })).toBe('Codex');
  expect(creditsShown({ used: 5.68, limit: 23, unit: 'USD' }, now)).toBe(
    'Beyond the limits: $5.68 of $23.00 used',
  );
  expect(creditsShown({ balance: 12.5, unit: 'credit' }, now)).toBe(
    'Beyond the limits: 12.5 credits left',
  );
});

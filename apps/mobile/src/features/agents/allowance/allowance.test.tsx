import type { AgentSession, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { sheetToClose } from '@/testing/sheet-to-close';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const path = '/agent-sessions/{sessionId}/allowance';
const allowance: AgentSession['allowance'] = {
  tokens: 2_000_000,
  minutes: 90,
  usedTokens: 1_200_000,
  workedMinutes: 35,
  usedUp: false,
};
const button = (name: string | RegExp) => screen.findByRole('button', { name });

async function choose(group: string, name: string) {
  const choices = await screen.findByLabelText(group);
  fireEvent.press(within(choices).getByRole('radio', { name }));
}

async function openSettings(fields: Partial<AgentSession>) {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home/me'],
        offers: ['settings'],
      },
    ],
    problems: [],
  };
  const session = agents.session({ state: 'idle', begunPolicy: 'ask', ...fields });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await button(/^Change this session/));
  return session;
}

test('an agent starts with the allowance that was chosen', async () => {
  hub.answer('post', '/agent-sessions', () => ({ items: [agents.session()] }));
  await agents.open('/agents/start');
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'Build it');
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
  fireEvent.press(await button('Allowance: No limit. Choose another'));
  await choose('Tokens', '1M');
  await choose('Working time', '2 hours');
  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => {
    const started = hub.requests.find((sent) => sent.path === '/agent-sessions' && sent.body);
    expect((started?.body as StartAgentsInputBody | undefined)?.allowance).toEqual({
      tokens: 1_000_000,
      minutes: 120,
    });
  });
});

test('a session gets another allowance, and then none', async () => {
  const session = await openSettings({ allowance });
  const changes: unknown[] = [];
  hub.answer('put', path, ({ body }) => {
    changes.push(body);
    agents.change(session, { allowance: { ...allowance, tokens: undefined } });
    return session;
  });
  hub.answer('delete', path, () => {
    changes.push('removed');
    return undefined;
  });
  fireEvent.press(await button('Allowance: 2M tokens · 90 minutes. Choose another'));
  await choose('Tokens', 'No limit');
  fireEvent.press(await button('Change'));
  await sheetToClose('Change this session');
  expect(changes).toEqual([{ minutes: 90 }]);
  fireEvent.press(await button(/^Change this session/));
  fireEvent.press(await button('Allowance: 90 minutes. Choose another'));
  await choose('Working time', 'No limit');
  fireEvent.press(await button('Change'));
  await sheetToClose('Change this session');
  expect(changes).toEqual([{ minutes: 90 }, 'removed']);
});

test('the session says what it used, and that its allowance ended it', async () => {
  const session = agents.session({
    state: 'stopped',
    allowance: { ...allowance, usedTokens: 2_000_000, usedUp: true },
  });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await button(/^Show the details\. Stopped, its allowance is used up/));
  expect(await screen.findByText('2M of 2M tokens · 35 minutes of 90 minutes')).toBeOnTheScreen();
});

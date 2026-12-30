import { fireEvent, screen, within } from '@testing-library/react-native';

import { installFakeAgents } from './testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const running = { runningModel: 'claude-fable-5-2', runningEffort: 'xhigh' };

function offerSettings() {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home/me'],
        offers: ['settings'],
        efforts: ['low', 'high'],
        models: [{ id: 'opus', name: 'Opus' }],
      },
    ],
    problems: [],
  };
}

test('the page and the settings of a session name the model that runs, and follow it', async () => {
  offerSettings();
  const session = agents.session({ state: 'idle', begunPolicy: 'ask', model: 'opus', ...running });
  await agents.open(`/agents/${session.id}`);
  expect(
    await screen.findByRole('button', { name: 'Change this session. Fable 5.2 · Extra high' }),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Show the details/ }));
  expect(
    await screen.findByText('Claude Code, Fable 5.2, Extra high effort, asks first'),
  ).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: /^Change this session/ }));
  const sheet = within(await screen.findByTestId('session-settings-sheet'));
  expect(sheet.getByText('Runs now')).toBeOnTheScreen();
  expect(sheet.getByText('Fable 5.2 · Extra high effort')).toBeOnTheScreen();

  await hub.connect();
  agents.change(session, { runningModel: 'claude-opus-5-6', runningEffort: 'high' });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  expect(await sheet.findByText('Opus 5.6 · High effort')).toBeOnTheScreen();
  expect(
    screen.getByRole('button', {
      name: 'Change this session. Opus 5.6 · High',
      includeHiddenElements: true,
    }),
  ).toBeOnTheScreen();
});

test('without word of the agent the choice is shown, and the settings claim nothing', async () => {
  offerSettings();
  const session = agents.session({ state: 'idle', begunPolicy: 'ask', model: 'opus' });
  await agents.open(`/agents/${session.id}`);
  expect(
    await screen.findByRole('button', { name: 'Change this session. Opus' }),
  ).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: /^Change this session/ }));
  await screen.findByTestId('session-settings-sheet');
  expect(screen.queryByText('Runs now')).toBeNull();
});

test('the list names the model behind the agent', async () => {
  agents.session({ title: 'named', state: 'idle', ...running });
  agents.session({ title: 'unnamed', state: 'idle' });
  await agents.open('/agents');
  expect(await screen.findByText('desk · shop · Claude Code · Fable 5.2')).toBeOnTheScreen();
  expect(screen.getByText('desk · shop · Claude Code')).toBeOnTheScreen();
});

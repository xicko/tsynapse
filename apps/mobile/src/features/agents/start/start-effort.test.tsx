import type { StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

import { savedStarts, useLastStartStore } from './last-start-store';

const agents = installFakeAgents();
const { hub } = agents;

const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));
const radio = (name: string) => screen.getByRole('radio', { name });
const started = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => (body as StartAgentsInputBody).targets);

async function openStart(url = '/agents/start') {
  hub.answer('post', '/agent-sessions', () => ({ items: [agents.session()] }));
  await agents.open(url);
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'Fix the test');
}

function offerEfforts() {
  agents.known.providers = {
    problems: [],
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.2.0',
        directories: ['/code'],
        efforts: ['low', 'high'],
        models: [
          { id: 'opus', name: 'Opus', efforts: ['low', 'high', 'max'] },
          { id: 'haiku', name: 'Haiku', efforts: ['low'] },
        ],
      },
    ],
  };
}

test('an effort is offered that the chosen model knows, and kept for the next start', async () => {
  offerEfforts();
  await openStart();
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
  press('Another folder, model or effort');
  expect(screen.queryByRole('radio', { name: 'Max' })).toBeNull();
  fireEvent.press(radio('Opus'));
  fireEvent.press(radio('Max'));
  fireEvent.press(radio('Haiku'));
  expect(radio('Low')).toBeChecked();
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  const chosen = { provider: 'claude', model: 'haiku', effort: 'low' };
  expect(started()[0]).toEqual([{ nodeId: 'desk', directory: '/code', ...chosen }]);
  expect(savedStarts()[hub.url]?.choices['desk']).toMatchObject(chosen);
});

test('a computer that offers no effort is not sent one from the last time', async () => {
  useLastStartStore.getState().remember(hub.url, {
    policy: 'ask',
    choices: { laptop: { provider: 'codex', directories: ['/code'], model: '', effort: 'high' } },
  });
  await openStart();
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toEqual([{ nodeId: 'laptop', provider: 'codex', directory: '/code' }]);
});

test('starting again takes the effort of the session', async () => {
  offerEfforts();
  const session = agents.session({ directory: '/code', effort: 'high', state: 'stopped' });
  await openStart(`/agents/start?from=${session.id}`);
  expect(radio('High')).toBeChecked();
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toEqual([
    { nodeId: 'desk', provider: 'claude', directory: '/code', effort: 'high' },
  ]);
});

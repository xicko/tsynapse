import type { AgentSession, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const directory = '/home/me/projects';

const lead = () => screen.queryByRole('switch', { name: 'Make it the manager' });
const pick = (name: RegExp) => fireEvent.press(screen.getByRole('checkbox', { name }));

const started = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => (body as StartAgentsInputBody).asManager);

function managerIn(fields: Partial<AgentSession>) {
  agents.project(agents.session({ directory, ...fields }), [agents.session({ role: 'worker' })]);
}

async function openStart() {
  await agents.open('/agents/start');
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'Build it');
}

beforeEach(() =>
  hub.answer('post', '/agent-sessions', () => ({ items: [agents.session({ directory })] })),
);

test('beside a manager at work the owner chooses who leads the project', async () => {
  managerIn({ state: 'idle' });
  await openStart();
  expect(lead()).toBeNull();
  pick(/^desk/);
  expect(await screen.findByText('The manager before stays in the project')).toBeOnTheScreen();
  expect(lead()).not.toBeChecked();
  fireEvent.press(screen.getByRole('switch', { name: 'Make it the manager' }));
  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(started()).toEqual([true]));
});

test('an agent without workers is no manager, so there is nothing to choose', async () => {
  agents.project(agents.session({ directory, state: 'idle' }));
  await openStart();
  pick(/^desk/);
  await waitFor(() =>
    expect(hub.requests.some(({ path }) => path === '/agent-projects')).toBe(true),
  );
  expect(lead()).toBeNull();
});

test('it works beside the manager when nothing else was chosen', async () => {
  managerIn({ state: 'working' });
  await openStart();
  pick(/^desk/);
  await screen.findByText('The manager before stays in the project');
  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(started()).toEqual([undefined]));
});

test('there is nothing to choose when the manager ended, since the new one follows it', async () => {
  managerIn({ state: 'stopped' });
  await openStart();
  pick(/^desk/);
  await waitFor(() =>
    expect(hub.requests.some(({ path }) => path === '/agent-projects')).toBe(true),
  );
  expect(lead()).toBeNull();
});

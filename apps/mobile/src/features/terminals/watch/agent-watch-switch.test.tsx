import type { AgentWatch, Node } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { AgentWatchSwitch } from './agent-watch-switch';

const hub = installFakeHub();
const device = createDevice({ id: 'desk', displayName: 'Desk', os: 'linux' });
const name = 'Say when an agent in a terminal waits';

async function show(watch: AgentWatch, node: Partial<Node> = {}) {
  let now = watch;
  const desk = { ...computer('desk', { capabilities: ['terminal'] }), ...node };
  hub.answer('get', '/nodes', { items: [desk] });
  hub.respond('get', '/agent-watches/{nodeId}', () => json(200, now));
  hub.respond('put', '/agent-watches/{nodeId}', () => {
    now = { ...now, on: !now.on };
    return json(200, now);
  });
  renderWithHub(hub, <AgentWatchSwitch device={device} />);
  await waitFor(() => expect(hub.requests.length).toBeGreaterThan(0));
}

test('one press turns it on, another one off', async () => {
  await show({ available: true, on: false });
  const telling = await screen.findByRole('switch', { name });
  expect(telling).not.toBeChecked();
  fireEvent.press(telling);
  await waitFor(() => expect(telling).toBeChecked());
  fireEvent.press(telling);
  await waitFor(() => expect(telling).not.toBeChecked());
});

test('Codex wants a yes of its own, and the switch says so', async () => {
  await show({ available: true, on: false, asksFirst: true });
  const telling = await screen.findByRole('switch', { name });
  expect(screen.queryByText(/Codex asks/)).toBeNull();
  fireEvent.press(telling);
  expect(await screen.findByText('Codex asks for a yes at its next start')).toBeOnTheScreen();
});

test('an agent that was installed later is named', async () => {
  await show({ available: true, on: true, silent: ['codex'] });
  expect(await screen.findByRole('switch', { name })).toBeChecked();
  expect(screen.getByText('Codex came later. Turn this off and on for it')).toBeOnTheScreen();
});

test('settings with a mistake are said and not changed', async () => {
  await show({ available: true, on: false, unreadable: true });
  expect(await screen.findByText(/hold a mistake/)).toBeOnTheScreen();
  expect(screen.getByRole('switch', { name })).toBeDisabled();
});

test('a computer that is off or has no terminals is not asked', async () => {
  await show({ available: true, on: false }, { connected: false });
  await waitFor(() => expect(hub.requests.some(({ path }) => path === '/nodes')).toBe(true));
  expect(hub.requests.some(({ path }) => path.startsWith('/agent-watches/'))).toBe(false);
  expect(screen.queryByRole('switch', { name })).toBeNull();
});

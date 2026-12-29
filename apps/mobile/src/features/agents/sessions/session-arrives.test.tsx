import { act, screen } from '@testing-library/react-native';
import { router } from 'expo-router';

import { createGate } from '@/testing/gate';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const loading = 'Loading the session…';

async function longerThanItWaits() {
  for (let passed = 0; passed < 600; passed += 100) await agents.wait(100);
}

async function openFromTheList() {
  const session = agents.session();
  agents.writeMany(session, 3);
  const gate = createGate();
  agents.hub.answer('get', '/agent-sessions/{sessionId}/messages', async () => {
    await gate.pass();
    return { items: [] };
  });
  await agents.open('/agents');
  await agents.wait(500);
  const open = () => act(() => router.navigate(`/agents/${session.id}`));
  open();
  await agents.wait(100);
  return { gate, open };
}

test('a session that the list knows waits for its parts', async () => {
  const { gate } = await openFromTheList();
  expect(screen.getByText(loading)).toBeOnTheScreen();
  gate.open();
  await agents.wait(300);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('event 3')).toBeOnTheScreen();
});

test('a part that never comes does not keep the session away', async () => {
  await openFromTheList();
  await longerThanItWaits();
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(screen.getByText('event 3')).toBeOnTheScreen();
});

test('a session that was open before is there at once', async () => {
  const { gate, open } = await openFromTheList();
  gate.open();
  await agents.wait(500);
  act(() => router.back());
  await agents.wait(500);
  open();
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
});

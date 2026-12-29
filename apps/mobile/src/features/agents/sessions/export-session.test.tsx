import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const path = '/agent-sessions/{sessionId}/export';
const inPlace = { kept: false, pinned: false, archived: false };
const saved = { state: 'saved', name: 'Fix the cart.md', fileId: idOf(900) } as const;

test('a session is saved as Markdown from its details', async () => {
  const session = agents.session({ title: 'Fix the cart', state: 'idle', ...inPlace });
  hub.answer('post', path, saved);
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  fireEvent.press(await screen.findByRole('button', { name: 'Save as Markdown' }));
  expect(await screen.findByText('Saved to Files')).toBeOnTheScreen();
  expect(screen.getByText('Fix the cart.md')).toBeOnTheScreen();
  expect(hub.countOf('post', path)).toBe(1);
});

test('the menu of a session saves it too, and an older hub says so', async () => {
  agents.session({ title: 'Fix the cart', state: 'idle', ...inPlace });
  hub.fail('post', path, 404, { detail: 'no route for POST /api' });
  await agents.open('/agents');
  fireEvent(await screen.findByRole('button', { name: /^Fix the cart/ }), 'accessibilityAction', {
    nativeEvent: { actionName: 'export' },
  });
  expect(await screen.findByText('Not saved to Files')).toBeOnTheScreen();
  await waitFor(() => expect(hub.countOf('post', path)).toBe(1));
});

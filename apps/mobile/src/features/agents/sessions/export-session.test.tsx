import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { giveText } from '@/features/files/on-device/give-text';

import { idOf, installFakeAgents } from '../testing/fake-agents';

jest.mock('@/features/files/on-device/give-text', () => ({
  giveText: jest.fn(() => Promise.resolve()),
}));

const agents = installFakeAgents();
const { hub } = agents;
const reading = '/agent-sessions/{sessionId}/markdown';
const saving = '/agent-sessions/{sessionId}/export';
const inPlace = { kept: false, pinned: false, archived: false };
const written = { name: 'Fix the cart: 1/2.md', text: '# Fix the cart: 1/2', keysLeftOut: 2 };
const saved = { state: 'saved', name: 'Fix the cart.md', fileId: idOf(900) } as const;

async function openFromMenu() {
  agents.session({ title: 'Fix the cart', state: 'idle', ...inPlace });
  await agents.open('/agents');
  fireEvent(await screen.findByRole('button', { name: /^Fix the cart/ }), 'accessibilityAction', {
    nativeEvent: { actionName: 'export' },
  });
}

test('says what can be in the document before it leaves the device', async () => {
  hub.answer('get', reading, written);
  await openFromMenu();
  expect(await screen.findByText('2 places that look like keys are left out')).toBeOnTheScreen();
  expect(
    screen.getByText(/^Passwords, names and private texts can still be in it/),
  ).toBeOnTheScreen();
  expect(giveText).not.toHaveBeenCalled();
  fireEvent.press(screen.getByRole('button', { name: 'Share' }));
  await waitFor(() =>
    expect(giveText).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'Fix the cart_ 1_2.md', text: written.text }),
    ),
  );
  expect(hub.countOf('post', saving)).toBe(0);
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Share' })).not.toBeOnTheScreen(),
  );
});

test('a session is saved to Files from its details', async () => {
  const session = agents.session({ title: 'Fix the cart', state: 'idle', ...inPlace });
  hub.answer('get', reading, { ...written, keysLeftOut: 0 });
  hub.answer('post', saving, saved);
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  fireEvent.press(await screen.findByRole('button', { name: 'Export as Markdown' }));
  expect(await screen.findByText('Nothing in it looks like a key')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Save to Files' }));
  expect(await screen.findByText('Saved to Files')).toBeOnTheScreen();
  expect(screen.getByText('Fix the cart.md')).toBeOnTheScreen();
  expect(hub.countOf('post', saving)).toBe(1);
});

test('an older hub says so', async () => {
  hub.fail('get', reading, 404, { detail: 'no route for GET /api' });
  await openFromMenu();
  expect(await screen.findByText(/The hub needs an update for this/)).toBeOnTheScreen();
});

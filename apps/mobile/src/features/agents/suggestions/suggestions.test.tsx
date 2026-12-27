import type { AgentFile } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const commandsPath = '/agent-sessions/{sessionId}/commands';
const filesPath = '/agent-sessions/{sessionId}/files';
const field = () => screen.getByLabelText('Message to the agent');
const option = (name: string) => screen.findByRole('option', { name });

function type(text: string, caret = text.length) {
  fireEvent.changeText(field(), text);
  fireEvent(field(), 'selectionChange', {
    nativeEvent: { selection: { start: caret, end: caret } },
  });
}

async function openSession(offers: readonly string[] = ['commands', 'files']) {
  const [desk] = agents.known.providers.items;
  if (desk) agents.known.providers = { items: [{ ...desk, offers }], problems: [] };
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  fireEvent(await screen.findByLabelText('Message to the agent'), 'focus');
  await agents.wait(100);
  return session;
}

const file = (path: string): AgentFile => ({ path, insert: `@${path}` });

beforeEach(() => {
  hub.answer('get', commandsPath, {
    items: [
      { name: 'compact', about: 'Shorten the conversation', insert: '/compact' },
      { name: 'review', insert: '/review' },
    ],
  });
  hub.answer('get', filesPath, ({ query: { query = '' } }) => ({
    items: [file('src/composer.tsx'), file('readme.md')].filter(({ path }) => path.includes(query)),
    complete: true,
  }));
});

test('a slash lists the commands of the agent, and a press writes one', async () => {
  await openSession();
  type('/');
  expect(await option('/review')).toHaveStyle({ height: 48 });
  type('/com');
  await waitFor(() =>
    expect(screen.queryByRole('option', { name: '/review' })).not.toBeOnTheScreen(),
  );
  fireEvent.press(await option('/compact, Shorten the conversation'));
  expect(field().props['value']).toBe('/compact ');
  expect(field().props['selection']).toEqual({ start: 9, end: 9 });
  await agents.wait(100);
  expect(field().props['selection']).toBeUndefined();
  expect(screen.queryByRole('option')).toBeNull();
  expect(hub.countOf('get', commandsPath)).toBe(1);
});

test('an at sign finds files while the message is written', async () => {
  await openSession();
  type('see @comp please', 9);
  fireEvent.press(await option('composer.tsx, src'));
  expect(field().props['value']).toBe('see @src/composer.tsx please');
  expect(hub.requests.find(({ path }) => path.endsWith('/files'))?.query).toMatchObject({
    limit: '20',
  });
});

test('fast typing asks only for the word it ends with', async () => {
  await openSession();
  type('@');
  await option('readme.md');
  const asked = hub.countOf('get', filesPath);
  for (const text of ['@r', '@re', '@rea']) type(text);
  await agents.wait(500);
  expect(hub.countOf('get', filesPath)).toBe(asked + 1);
  expect(hub.requests[hub.requests.length - 1]?.query).toMatchObject({ query: 'rea' });
});

test('a name with hidden characters shows them', async () => {
  hub.answer('get', filesPath, { items: [file('safe\u202egnp.exe')], complete: true });
  await openSession();
  type('@');
  expect(await screen.findByText('safe\\u{202E}gnp.exe')).toBeOnTheScreen();
});

test('nothing opens without a match, without the field, or after the word', async () => {
  await openSession();
  type('/nothing-like-it');
  await agents.wait(500);
  expect(screen.queryByRole('option')).toBeNull();
  type('/compact now');
  await agents.wait(500);
  expect(screen.queryByRole('option')).toBeNull();
  type('/');
  expect(await option('/review')).toBeOnTheScreen();
  fireEvent(field(), 'blur');
  expect(screen.queryByRole('option')).toBeNull();
});

test('a computer that does not answer says so', async () => {
  hub.fail('get', filesPath, 422);
  await openSession();
  type('@a');
  expect(await screen.findByText('The files could not be loaded.')).toBeOnTheScreen();
});

test('an older computer is never asked', async () => {
  await openSession([]);
  type('/');
  await agents.wait(500);
  type('@a');
  await agents.wait(500);
  expect(screen.queryByRole('option')).toBeNull();
  expect(hub.countOf('get', commandsPath) + hub.countOf('get', filesPath)).toBe(0);
});

import { firstWords, sessionName } from './session-name';

const session = {
  title: 'claude in shop',
  prompt: 'Fix the checkout test\nIt fails since Monday.',
  provider: 'claude',
  directory: '/home/me/projects/shop',
} as const;

test('a conversation that nobody named is called by what was asked first', () => {
  expect(sessionName(session)).toBe('Fix the checkout test');
  expect(sessionName({ ...session, prompt: ' \n ' })).toBe('claude in shop');
});

test('the name that the agent found comes before the first words', () => {
  const named = { ...session, suggestedTitle: 'Repair of the checkout' };
  expect(sessionName(named)).toBe('Repair of the checkout');
  expect(sessionName({ ...named, title: 'Checkout' })).toBe('Checkout');
});

test('a name that somebody gave stays, and so does the one of an agent that nobody asked', () => {
  expect(sessionName({ ...session, title: 'Checkout' })).toBe('Checkout');
  expect(sessionName({ ...session, begunBy: 'manager' })).toBe('claude in shop');
});

test.each([
  ['https://github.com/ada/garden-plans, build it', 'garden-plans, build it'],
  ['Look at https://example.com/a/page/?tab=2#top now', 'Look at page now'],
  ['https://example.com', 'example.com'],
  ['---\n# Plan of the garden', 'Plan of the garden'],
  ['word '.repeat(30), `${'word '.repeat(16).trimEnd()}…`],
])('%s becomes a short name', (prompt, name) => {
  expect(firstWords(prompt)).toBe(name);
});

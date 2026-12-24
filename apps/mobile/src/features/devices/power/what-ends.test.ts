import { sentenceAbout } from './what-ends';

test.each([
  [undefined, 'What runs there could not be checked.'],
  [{ agents: 0, terminals: 0, transfers: 0 }, 'No agent, terminal or transfer runs there.'],
  [{ agents: 1, terminals: 0, transfers: 0 }, 'This ends there: 1 running agent.'],
  [
    { agents: 1, terminals: 2, transfers: 3 },
    'This ends there: 1 running agent, 2 open terminals and 3 transfers.',
  ],
])('%j is said as %s', (ends, text) => {
  expect(sentenceAbout(ends)).toBe(text);
});

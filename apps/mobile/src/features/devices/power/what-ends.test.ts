import { sentenceAbout } from './what-ends';

test.each([
  ['restart', undefined, 'What runs there could not be checked.'],
  [
    'shut-down',
    { agents: 0, terminals: 0, transfers: 0 },
    'No agent, terminal or transfer runs there.',
  ],
  ['shut-down', { agents: 1, terminals: 0, transfers: 0 }, 'This ends there: 1 running agent.'],
  [
    'restart',
    { agents: 1, terminals: 2, transfers: 3 },
    'This ends there: 1 running agent, 2 open terminals and 3 transfers.',
  ],
  [
    'sleep',
    { agents: 2, terminals: 1, transfers: 0 },
    'This stands still until it wakes: 2 running agents and 1 open terminal.',
  ],
] as const)('before %s, %j is said as %s', (action, ends, text) => {
  expect(sentenceAbout(action, ends)).toBe(text);
});

import { computer } from '@/features/agents/testing/fake-agents';

import { areWorthATab, hostsIn } from './hosts';

const attic = computer('attic', { capabilities: [] });
const waits = computer('laptop', {
  capabilities: [],
  withheldCapabilities: [{ capability: 'explorer', reason: 'not yet' }],
});

test('the tab comes with a computer that waits for a yes, not with one that does not offer it', () => {
  expect(areWorthATab(hostsIn([attic]))).toBe(false);
  expect(areWorthATab(hostsIn([attic, waits]))).toBe(true);
  expect(hostsIn([attic, waits]).waiting.map(({ node }) => node.id)).toEqual(['attic', 'laptop']);
});

test('a computer with an older version is told to update, and that alone is no reason for the tab', () => {
  const older = { ...attic, update: { state: 'waiting' as const } };
  const { waiting } = hostsIn([older, { ...attic, update: { state: 'current' as const } }]);
  expect(waiting.map(({ obstacle }) => obstacle.title)).toEqual([
    'tsynapse there needs an update first',
    'Not turned on there',
  ]);
  expect(areWorthATab(hostsIn([older]))).toBe(false);
});

test('a computer that turned updates off is not said to be old, because nobody knows', () => {
  const alone = { ...attic, update: { state: 'off' as const } };
  const held = { ...attic, update: { state: 'off' as const, automatic: false } };
  const { waiting } = hostsIn([alone, held]);
  expect(waiting.map(({ obstacle }) => obstacle.title)).toEqual([
    'Not turned on there',
    'tsynapse there needs an update first',
  ]);
  expect(waiting[0]?.obstacle.help).toMatch(/^Update tsynapse there if it is older/);
  expect(areWorthATab(hostsIn([alone]))).toBe(false);
});

test('a computer that is off and not allowed is left out', () => {
  expect(hostsIn([{ ...waits, connected: false }])).toMatchObject({ away: [], waiting: [] });
});

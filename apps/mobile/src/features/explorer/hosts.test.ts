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

test('a computer that is off and not allowed is left out', () => {
  expect(hostsIn([{ ...waits, connected: false }])).toMatchObject({ away: [], waiting: [] });
});

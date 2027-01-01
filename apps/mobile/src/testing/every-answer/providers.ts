import type { AgentAccount, AgentProvider } from '@tsynapse/api';

import { at } from './basics.ts';

export const providerOf = (name: string, nodeId: string): AgentProvider => ({
  name,
  nodeId,
  version: '2.1.0',
  directories: ['/projects/shop', '/projects/site'],
  offers: [
    'settings',
    'room',
    'commands',
    'files',
    'queue',
    'auto',
    'fork',
    'fork_earlier',
    'rewind',
    'new_folder',
    'clone',
  ],
  plans: true,
  efforts: ['low', 'medium', 'high'],
  models: [
    { id: `${name}-example`, name: 'Example', efforts: ['low', 'medium', 'high'], cost: 2 },
    { id: `${name}-small`, name: 'Example Small', cost: 1 },
  ],
  limits: [{ name: '5 hours', used: 42, resetsAt: at(90) }],
});

export const accountOf = (index: number, provider: string, nodeId: string): AgentAccount => ({
  id: `account-${index}`,
  provider,
  name: `someone${index}@example.com`,
  plan: 'max',
  limits: [
    { name: '5 hours', used: 42, resetsAt: at(90), windowMinutes: 300 },
    { name: '7 days', used: 81, resetsAt: at(2_000), windowMinutes: 10_080 },
  ],
  measuredAt: at(-2),
  places: [{ nodeId, provider, state: 'read', checkedAt: at(-2) }],
});

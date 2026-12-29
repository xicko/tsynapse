import type { AgentSession } from '@tsynapse/api';

import { at, ids } from './basics.ts';

export const tokens = { input: 48_000, output: 9_200, cacheRead: 910_000, cacheWrite: 61_000 };

export const sessionOf = (
  id: string,
  title: string,
  more: Partial<AgentSession> = {},
): AgentSession => ({
  id,
  title,
  prompt: title,
  nodeId: 'laptop',
  directory: '/projects/shop',
  provider: 'claude',
  approvalPolicy: 'ask',
  begunPolicy: 'ask',
  state: 'idle',
  kept: false,
  archived: false,
  createdBy: 'someone@example.com',
  createdAt: at(-240),
  updatedAt: at(-12),
  projectId: ids.project,
  lastSequence: 24,
  seenThrough: 24,
  tokens,
  model: 'claude-example',
  room: { size: 200_000, used: 84_000 },
  ...more,
});

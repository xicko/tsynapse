import type { AgentApprovalRule } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf } from './basics.ts';

const tests: AgentApprovalRule = {
  id: idOf(720),
  line: 'pnpm test',
  place: 'shop',
  repository: 'example.com/me/shop',
  folder: '.',
  nodeIds: ['desktop', 'laptop'],
  madeBy: 'phone',
  madeAt: at(-9_000),
  usedAt: at(-25),
  uses: 48,
};

const vet: AgentApprovalRule = {
  id: idOf(721),
  line: 'go vet ./... 2>&1 | tail -20',
  place: 'notes',
  folder: 'server',
  nodeIds: ['desktop'],
  madeBy: 'phone',
  madeAt: at(-60),
  uses: 0,
};

export const alwaysAnswers = {
  '/agent-approval-rules': { items: [tests, vet] },
} satisfies Partial<EveryAnswer>;

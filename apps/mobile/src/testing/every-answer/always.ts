import type { AgentApprovalRule } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf } from './basics.ts';

const tests: AgentApprovalRule = {
  id: idOf(720),
  line: 'pnpm test',
  place: 'shop',
  repository: 'example.com/me/shop',
  folder: '.',
  nodeId: 'desktop',
  policy: 'edit',
  madeBy: 'phone',
  madeAt: at(-9_000),
  endsAt: at(120_600),
  usedAt: at(-25),
  uses: 48,
};

const vet: AgentApprovalRule = {
  id: idOf(721),
  line: 'go vet ./... 2>&1 | tail -20',
  place: 'notes',
  folder: 'server',
  nodeId: 'laptop',
  policy: 'ask',
  madeBy: 'phone',
  madeAt: at(-60),
  endsAt: at(129_540),
  uses: 0,
};

const off: AgentApprovalRule = {
  ...tests,
  id: idOf(722),
  line: 'pnpm lint',
  off: true,
};

export const alwaysAnswers = {
  '/agent-approval-rules': { items: [tests, vet, off] },
} satisfies Partial<EveryAnswer>;

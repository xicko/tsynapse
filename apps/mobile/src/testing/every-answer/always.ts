import type { AgentApproval, AgentApprovalRule, AgentWorkerRule } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, ids, idOf } from './basics.ts';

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

const workers: AgentWorkerRule = {
  id: idOf(723),
  projectId: idOf(400),
  project: 'shop',
  nodeId: 'desktop',
  madeBy: 'phone',
  madeAt: at(-1_500),
  usedAt: at(-40),
  uses: 6,
};

export const alwaysAnswers = {
  '/agent-approval-rules': { items: [tests, vet, off], workers: [workers] },
} satisfies Partial<EveryAnswer>;

const workerAsk: AgentApproval = {
  id: ids.workerAsk,
  sessionId: ids.session,
  projectId: ids.project,
  role: 'manager',
  status: 'pending',
  kind: 'permission',
  tool: 'Start a worker on another computer',
  summary: [
    'computer: desktop',
    'project: shop',
    'counts for: every worker of this project on this computer, until you take it back',
    'agent: Claude',
    'worker: Test the cart',
    'task: Run the tests of the cart on Windows and repair what fails.',
  ].join('\n'),
  worker: { name: 'Test the cart', project: 'shop', nodeId: 'desktop' },
  createdAt: at(-2),
  expiresAt: at(58),
};

export const answersOfOneApproval = {
  [`/agent-approvals/${ids.workerAsk}`]: workerAsk,
};

import type { Rule, RuleRun } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, ids } from './basics.ts';

const ran: RuleRun = {
  id: idOf(700),
  state: 'done',
  message: 'Waking desktop\nSent a message',
  at: at(-45),
};

const skipped: RuleRun = {
  id: idOf(701),
  state: 'skipped',
  message: 'It ran as often in the last hour as it may',
  at: at(-12),
  count: 3,
};

const arrive: Rule = {
  id: idOf(710),
  name: 'Coming home',
  trigger: { kind: 'home', deviceId: 'phone' },
  triggerName: 'phone',
  actions: [
    { kind: 'wake', deviceId: 'desktop', targetName: 'desktop' },
    { kind: 'message', text: 'The desktop starts', targetName: 'The desktop starts' },
  ],
  mostPerHour: 6,
  enabled: true,
  lastRanAt: ran.at,
  lastRun: ran,
  createdAt: at(-9_000),
};

const lost: Rule = {
  id: idOf(711),
  name: 'Check the shop',
  trigger: { kind: 'device-off', deviceId: 'desktop' },
  triggerName: 'desktop',
  actions: [{ kind: 'run-job', jobId: ids.job, targetName: 'The shop answers' }],
  mostPerHour: 2,
  enabled: false,
  lastRanAt: at(-60),
  lastRun: skipped,
  createdAt: at(-8_000),
};

const urgent: Rule = {
  id: idOf(712),
  name: 'When a message with “urgent” comes, ring phone',
  trigger: { kind: 'message', words: 'urgent' },
  actions: [{ kind: 'ring', deviceId: 'phone', targetName: 'phone' }],
  mostPerHour: 6,
  enabled: true,
  createdAt: at(-7_000),
};

const full: Rule = {
  id: idOf(713),
  name: 'When the disk of a computer is full, run The shop answers and pause all agents',
  trigger: { kind: 'problem', problem: 'computer-disk' },
  triggerName: 'The disk of a computer is full',
  actions: [
    { kind: 'run-job', jobId: ids.job, targetName: 'The shop answers' },
    { kind: 'pause-agents', targetName: 'all agents' },
  ],
  mostPerHour: 6,
  enabled: true,
  createdAt: at(-6_000),
};

export const ruleAnswers = {
  '/rules': { items: [arrive, urgent, full, lost] },
  '/rules/{ruleId}': arrive,
  '/rules/{ruleId}/runs': { items: [ran] },
} satisfies Partial<EveryAnswer>;

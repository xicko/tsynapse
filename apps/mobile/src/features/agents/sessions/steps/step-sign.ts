import type { RingState } from '@tsynapse/ui';

import { statusOf, type Step, type StepStatus } from './step';

type Sign = { readonly state: RingState; readonly tone?: 'warningText' };

const signs = {
  running: { state: 'working' },
  waiting: { state: 'waiting', tone: 'warningText' },
  done: { state: 'done' },
  failed: { state: 'failed' },
  unknown: { state: 'stopped' },
} as const satisfies Record<StepStatus, Sign>;

export function signOf(step: Step): Sign {
  return signs[statusOf(step)];
}

export function signOfGroup(steps: readonly Step[]): Sign {
  const statuses = new Set(steps.map(statusOf));
  if (statuses.has('running')) return signs.running;
  if (statuses.has('waiting')) return signs.waiting;
  const [only] = statuses;
  return only && statuses.size === 1 ? signs[only] : signs.done;
}

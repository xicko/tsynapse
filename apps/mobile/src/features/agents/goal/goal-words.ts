import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

export type Goal = NonNullable<AgentSession['goal']>;

const nowWords: Record<Goal['state'], () => string> = {
  active: () => t`Goal`,
  paused: () => t`Goal paused`,
  blocked: () => t`Goal needs your help`,
  limited: () => t`Goal stopped by the usage limit`,
  halted: () => t`Goal stopped`,
  reached: () => t`Goal reached`,
  failed: () => t`Goal not reached`,
};

const goesOnLater = () => t`The agent continues with it when you send a message.`;

const nextWords: Partial<Record<Goal['state'], () => string>> = {
  active: goesOnLater,
  halted: goesOnLater,
  paused: () => t`Send /goal resume to continue.`,
  blocked: () => t`Answer the agent, then send /goal resume.`,
  limited: () => t`Send /goal resume after the reset.`,
};

export function goalState({ state }: Goal): string {
  return nowWords[state]();
}

export function whatIsNext({ state }: Goal, isAtWork: boolean): string | undefined {
  return isAtWork ? undefined : nextWords[state]?.();
}

export function hasEndedGoal({ state }: Goal): boolean {
  return state === 'reached' || state === 'failed';
}

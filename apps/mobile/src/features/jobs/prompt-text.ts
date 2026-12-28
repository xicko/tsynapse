import { plural, t } from '@lingui/core/macro';
import type { AgentPrompt, Job, JobRun } from '@tsynapse/api';

import { dateWithYear } from '@/time/format-time';

import { folderName, policyInShort, providerName } from '../agents/names';

const overTexts = {
  done: t`Done`,
  ended: t`Finished, because its last day is over`,
  runs: t`Finished, because it ran as often as you wanted`,
  failures: t`Stopped, because 3 runs in a row failed`,
  gone: t`Finished, because its session was deleted`,
} as const;

export function newSessionText(
  { nodeId = '', provider = '', directory = '', approvalPolicy }: AgentPrompt,
  nameOf: (nodeId: string) => string,
): string {
  const agent = [providerName(provider), approvalPolicy && policyInShort(approvalPolicy)];
  return [nameOf(nodeId), folderName(directory), agent.filter(Boolean).join(', ')].join(' · ');
}

export function overText({ over }: Pick<Job, 'over'>): string | undefined {
  return over && overTexts[over];
}

export function isDone({ over }: Pick<Job, 'over'>): boolean {
  return over === 'done';
}

type Runnable = Pick<Job, 'kind' | 'parameters' | 'waitsForYes'>;

export function canRun({ kind, parameters, waitsForYes }: Runnable): boolean {
  if (waitsForYes) return false;
  return kind !== 'agent_prompt' || Boolean(parameters.agent?.text);
}

type Open = Pick<JobRun, 'status' | 'message' | 'asksSince'>;

export function waitText({ status, message, asksSince }: Open) {
  if (status !== 'running' || asksSince) return undefined;
  return message ? t`waits, because ${message}` : t`running now`;
}

export function wokenText({ status, message, wokenAt }: JobRun): string | undefined {
  const isWaiting = status === 'running' && Boolean(message);
  return wokenAt && !isWaiting && status !== 'skipped' ? t`Woke the computer` : undefined;
}

export function limitText({ limits, runsMade = 0 }: Pick<Job, 'limits' | 'runsMade'>) {
  const { endsAt, mostRuns } = limits ?? {};
  if (mostRuns) {
    return plural(mostRuns, {
      one: `Ran ${runsMade} of # time`,
      other: `Ran ${runsMade} of # times`,
    });
  }
  const day = endsAt && dateWithYear(endsAt);
  return day && t`Until ${day}`;
}

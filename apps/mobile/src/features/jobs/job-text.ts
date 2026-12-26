import type { Job, JobRun } from '@tsynapse/api';

import { exactTime, timeAgo } from '@/time/format-time';

import type { JobKind } from './job-draft';

export const jobKinds = [
  { value: 'reminder', label: 'Reminder' },
  { value: 'day_count', label: 'Day count' },
  { value: 'health_check', label: 'Health check' },
  { value: 'agent_prompt', label: 'Prompt for an agent' },
] as const satisfies readonly { readonly value: JobKind; readonly label: string }[];

const allKinds = [...jobKinds, { value: 'command', label: 'Command' }] as const;

const runStates = {
  running: { label: 'Running…', color: '$textMuted' },
  succeeded: { label: 'Succeeded', color: '$successText' },
  failed: { label: 'Failed', color: '$dangerText' },
  skipped: { label: 'Not sent', color: '$warningText' },
} as const;

export function kindLabel(kind: JobKind): string {
  return allKinds.find(({ value }) => value === kind)?.label ?? kind;
}

export function runState({ status }: Pick<JobRun, 'status'>) {
  return runStates[status];
}

export function runLabel(run: Pick<JobRun, 'status' | 'count'>): string {
  const { label } = runState(run);
  return run.count ? `${label} ${run.count.toLocaleString('en')} times` : label;
}

export function runTime({ startedAt, lastStartedAt }: JobRun, now: number): string {
  if (!lastStartedAt) return `${exactTime(startedAt, now)} (${timeAgo(startedAt, now)})`;
  return `${exactTime(startedAt, now)} to ${exactTime(lastStartedAt, now)} (${timeAgo(lastStartedAt, now)})`;
}

export function isFailing({ enabled, lastRun }: Pick<Job, 'enabled' | 'lastRun'>): boolean {
  return enabled && lastRun?.status === 'failed';
}

export function jobGroups(jobs: readonly Job[]) {
  return [
    { label: 'Failing', items: jobs.filter(isFailing) },
    { label: 'On', items: jobs.filter((job) => job.enabled && !isFailing(job)) },
    { label: 'Off', items: jobs.filter(({ enabled, over }) => !enabled && !over) },
    { label: 'Over', items: jobs.filter(({ enabled, over }) => !enabled && over) },
  ];
}

export function subjectOf({ kind, parameters }: Pick<Job, 'kind' | 'parameters'>): string {
  const { message = '', since = '', url = '' } = parameters;
  if (kind === 'health_check') return url;
  if (kind === 'reminder') return message;
  if (kind === 'agent_prompt') return parameters.agent?.text ?? '';
  if (kind === 'command') return parameters.command?.line ?? '';
  return message ? `Since ${since}: ${message}` : `Since ${since}`;
}

export function runLength({ startedAt, finishedAt, count }: JobRun): string | undefined {
  if (!finishedAt || count) return undefined;
  const milliseconds = Math.max(0, Date.parse(finishedAt) - Date.parse(startedAt));
  if (milliseconds < 1_000) return `${milliseconds} ms`;
  return `${(milliseconds / 1_000).toFixed(1)} s`;
}

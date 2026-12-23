import type { Job, JobRun } from '@tsynapse/api';

import type { JobKind } from './job-draft';

export const jobKinds = [
  { value: 'reminder', label: 'Reminder' },
  { value: 'day_count', label: 'Day count' },
  { value: 'health_check', label: 'Health check' },
] as const satisfies readonly { readonly value: JobKind; readonly label: string }[];

const runStates = {
  running: { label: 'Running…', color: '$textMuted' },
  succeeded: { label: 'Succeeded', color: '$successText' },
  failed: { label: 'Failed', color: '$dangerText' },
} as const;

export function kindLabel(kind: JobKind): string {
  return jobKinds.find(({ value }) => value === kind)?.label ?? kind;
}

export function runState({ status }: Pick<JobRun, 'status'>) {
  return runStates[status];
}

export function isFailing({ enabled, lastRun }: Pick<Job, 'enabled' | 'lastRun'>): boolean {
  return enabled && lastRun?.status === 'failed';
}

export function jobGroups(jobs: readonly Job[]) {
  return [
    { label: 'Failing', items: jobs.filter(isFailing) },
    { label: 'On', items: jobs.filter((job) => job.enabled && !isFailing(job)) },
    { label: 'Off', items: jobs.filter(({ enabled }) => !enabled) },
  ];
}

export function subjectOf({ kind, parameters }: Pick<Job, 'kind' | 'parameters'>): string {
  const { message = '', since = '', url = '' } = parameters;
  if (kind === 'health_check') return url;
  if (kind === 'reminder') return message;
  return message ? `Since ${since}: ${message}` : `Since ${since}`;
}

export function runLength({ startedAt, finishedAt }: JobRun): string | undefined {
  if (!finishedAt) return undefined;
  const milliseconds = Math.max(0, Date.parse(finishedAt) - Date.parse(startedAt));
  if (milliseconds < 1_000) return `${milliseconds} ms`;
  return `${(milliseconds / 1_000).toFixed(1)} s`;
}

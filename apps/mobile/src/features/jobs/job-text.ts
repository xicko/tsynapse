import type { Job, JobRun } from '@tsynapse/api';

import { exactTime, spanUntil, timeAgo } from '@/time/format-time';

import { isPressed } from './commands';
import type { JobKind } from './job-draft';

export const jobKinds = [
  { value: 'reminder', label: 'Reminder' },
  { value: 'day_count', label: 'Day count' },
  { value: 'health_check', label: 'Health check' },
  { value: 'command', label: 'Command' },
  { value: 'agent_prompt', label: 'Prompt for an agent' },
] as const satisfies readonly { readonly value: JobKind; readonly label: string }[];

const runStates = {
  running: { label: 'Running…', color: '$textMuted' },
  succeeded: { label: 'Succeeded', color: '$successText' },
  failed: { label: 'Failed', color: '$dangerText' },
  skipped: { label: 'Not sent', color: '$warningText' },
} as const;

export function kindLabel(kind: JobKind): string {
  return jobKinds.find(({ value }) => value === kind)?.label ?? kind;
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

type Failing = Pick<Job, 'enabled' | 'lastRun' | 'kind' | 'schedule'>;

export function isFailing(job: Failing): boolean {
  return job.enabled && !isPressed(job) && job.lastRun?.status === 'failed';
}

export function lastEndOf({ lastRun }: Pick<Job, 'lastRun'>, now: number): string | undefined {
  if (!lastRun) return 'Never ran';
  if (lastRun.status === 'running') return lastRun.message ? 'Waking the computer…' : 'Running…';
  return lastRun.status === 'failed' ? undefined : `Done ${timeAgo(lastRun.startedAt, now)}`;
}

export function problemOfCommand(job: Job, now: number): string | undefined {
  if (job.waitsForYes) return 'Waits for your yes';
  const { lastRun } = job;
  if (lastRun?.status !== 'failed') return undefined;
  return [`Failed ${timeAgo(lastRun.startedAt, now)}`, lastRun.message].filter(Boolean).join(' · ');
}

export function jobGroups(jobs: readonly Job[]) {
  const waiting = jobs.filter(({ waitsForYes }) => waitsForYes);
  const pressed = jobs.filter((job) => isPressed(job) && !job.waitsForYes);
  const timed = jobs.filter((job) => !isPressed(job) && !job.waitsForYes);
  return [
    { label: 'Waiting for your yes', items: waiting },
    { label: 'Failing', items: timed.filter(isFailing) },
    { label: 'On', items: timed.filter((job) => job.enabled && !isFailing(job)) },
    { label: 'When you press them', items: pressed },
    { label: 'Off', items: timed.filter(({ enabled, over }) => !enabled && !over) },
    { label: 'Over', items: timed.filter(({ enabled, over }) => !enabled && over) },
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
  if (milliseconds >= 60_000) return spanUntil(finishedAt, Date.parse(startedAt));
  return `${(milliseconds / 1_000).toFixed(1)} s`;
}

import { t } from '@lingui/core/macro';
import type { Job, JobRun } from '@tsynapse/api';

import { exactTime, spanUntil, timeAgo, untilTime } from '@/time/format-time';

import { isPressed } from './commands';
import type { JobKind } from './job-draft';

export const jobKinds = [
  { value: 'reminder', label: t`Reminder` },
  { value: 'day_count', label: t`Day count` },
  { value: 'health_check', label: t`Health check` },
  { value: 'command', label: t`Command` },
  { value: 'agent_prompt', label: t`Prompt for an agent` },
] as const satisfies readonly { readonly value: JobKind; readonly label: string }[];

const runStates = {
  running: { label: t`Running…`, color: '$textMuted' },
  succeeded: { label: t`Succeeded`, color: '$successText' },
  failed: { label: t`Failed`, color: '$dangerText' },
  skipped: { label: t`Not sent`, color: '$warningText' },
} as const;

export function kindLabel(kind: JobKind): string {
  return jobKinds.find(({ value }) => value === kind)?.label ?? kind;
}

type Shown = Pick<JobRun, 'status' | 'waitUntil'>;

export function runState({ status, waitUntil }: Shown, kind: JobKind) {
  if (waitUntil) return { label: t`Waiting`, color: '$textMuted' } as const;
  const state = runStates[status];
  return status === 'skipped' && kind === 'command' ? { ...state, label: t`Did not run` } : state;
}

export function runLabel(run: Shown & Pick<JobRun, 'count'>, kind: JobKind): string {
  const { label } = runState(run, kind);
  if (!run.count) return label;
  const count = run.count.toLocaleString('en');
  return t`${label} ${count} times`;
}

export function runTime({ startedAt, lastStartedAt }: JobRun, now: number): string {
  const first = exactTime(startedAt, now);
  if (!lastStartedAt) return `${first} (${timeAgo(startedAt, now)})`;
  const last = exactTime(lastStartedAt, now);
  const ago = timeAgo(lastStartedAt, now);
  return t`${first} to ${last} (${ago})`;
}

type Failing = Pick<Job, 'enabled' | 'lastRun' | 'kind' | 'schedule'>;

export function isFailing(job: Failing): boolean {
  return job.enabled && !isPressed(job) && job.lastRun?.status === 'failed';
}

type Ending = Pick<Job, 'lastRun' | 'parameters'>;

export function lastEndOf({ lastRun, parameters }: Ending, now: number): string | undefined {
  if (!lastRun) return t`Never ran`;
  const { status, message, startedAt, waitUntil, asksSince } = lastRun;
  if (status === 'failed' || asksSince) return undefined;
  if (status === 'skipped') return message ? t`Did not run: ${message}` : t`Did not run`;
  if (waitUntil) {
    const time = untilTime(waitUntil, now);
    return parameters.command?.asksFirst
      ? t`Asks again when it is back, until ${time}`
      : t`Runs when it is back, until ${time}`;
  }
  if (status === 'running') return message ? t`Waking the computer…` : t`Running…`;
  const time = timeAgo(startedAt, now);
  return t`Done ${time}`;
}

export function failedText(
  { startedAt, message }: Pick<JobRun, 'startedAt' | 'message'>,
  now: number,
) {
  const time = timeAgo(startedAt, now);
  return [t`Failed ${time}`, message].filter(Boolean).join(' · ');
}

export function problemOfCommand(job: Job, now: number): string | undefined {
  if (job.waitsForYes) return t`Waits for your yes`;
  const { lastRun } = job;
  if (lastRun?.asksSince) return t`The computer is back. Press to run it`;
  if (lastRun?.status !== 'failed') return undefined;
  return failedText(lastRun, now);
}

export function jobGroups(jobs: readonly Job[]) {
  const waiting = jobs.filter(({ waitsForYes }) => waitsForYes);
  const pressed = jobs.filter((job) => isPressed(job) && !job.waitsForYes);
  const timed = jobs.filter((job) => !isPressed(job) && !job.waitsForYes);
  return [
    { label: t`Waiting for your yes`, items: waiting },
    { label: t`Failing`, items: timed.filter(isFailing) },
    {
      label: t({ message: 'On', context: 'switched on' }),
      items: timed.filter((job) => job.enabled && !isFailing(job)),
    },
    { label: t`When you press them`, items: pressed },
    { label: t`Off`, items: timed.filter(({ enabled, over }) => !enabled && !over) },
    { label: t`Finished`, items: timed.filter(({ enabled, over }) => !enabled && over) },
  ];
}

export function subjectOf({ kind, parameters }: Pick<Job, 'kind' | 'parameters'>): string {
  const { message = '', since = '', url = '' } = parameters;
  if (kind === 'health_check') return url;
  if (kind === 'reminder') return message;
  if (kind === 'agent_prompt') return parameters.agent?.text ?? '';
  if (kind === 'command') return parameters.command?.line ?? '';
  return message ? t`Since ${since}: ${message}` : t`Since ${since}`;
}

export function runLength({ startedAt, finishedAt, count }: JobRun): string | undefined {
  if (!finishedAt || count) return undefined;
  const milliseconds = Math.max(0, Date.parse(finishedAt) - Date.parse(startedAt));
  if (milliseconds < 1_000) return t`${milliseconds} ms`;
  if (milliseconds >= 60_000) return spanUntil(finishedAt, Date.parse(startedAt));
  const seconds = (milliseconds / 1_000).toFixed(1);
  return t`${seconds} s`;
}

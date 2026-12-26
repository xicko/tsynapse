import type { AgentPrompt, Job, JobLimits, UpdateJobInputBody } from '@tsynapse/api';

import { deviceTimeZone } from '@/time/format-time';

import { realDate } from '../jobs/real-date';
import { formatClock, parseClock } from '../jobs/schedule/clock-time';
import {
  defaultSchedule,
  toDraft,
  toExpression,
  type ScheduleDraft,
  type ScheduleField,
} from '../jobs/schedule/schedule';

import { dateText, quickTimes, type Moment } from './moments';

const usualWait = 12;
const usualRuns = 5;
const usualEnd = 7;
const mostRuns = 1_000;

export type Ending = 'never' | 'date' | 'runs';
export type WhenOff = 'skip' | `${number}`;

export type LaterDraft = {
  readonly text: string;
  readonly moment: Moment;
  readonly day: string;
  readonly clock: string;
  readonly schedule: ScheduleDraft;
  readonly timeZone: string;
  readonly whenOff: WhenOff;
  readonly wakes: boolean;
  readonly ending: Ending;
  readonly endsOn: string;
  readonly runs: string;
};

export type LaterField = ScheduleField | 'text' | 'clock' | 'timeZone' | 'endsOn' | 'runs';
export type LaterProblems = Partial<Record<LaterField, string>>;

export const laterFields = [
  'text',
  'clock',
  'time',
  'days',
  'dayOfMonth',
  'minute',
  'schedule',
  'timeZone',
  'endsOn',
  'runs',
] as const satisfies readonly LaterField[];

type Times = { readonly runAt: string } | { readonly schedule: string; readonly limits: JobLimits };
export type LaterPlan = {
  readonly text: string;
  readonly timeZone: string;
  readonly times: Times;
  readonly whenAway: NonNullable<AgentPrompt['whenAway']>;
  readonly waitHours?: number;
  readonly wake: boolean;
};

type Checked = { readonly plan: LaterPlan } | { readonly problems: LaterProblems };

function inDays(now: number, days: number): string {
  const time = new Date(now);
  time.setDate(time.getDate() + days);
  return dateText(time);
}

export function newLater(text: string, now: number): LaterDraft {
  const [first] = quickTimes(now, undefined);
  return {
    text,
    moment: first?.value ?? 'pick',
    day: inDays(now, 0),
    clock: '',
    schedule: { ...defaultSchedule, time: '23:30' },
    timeZone: deviceTimeZone(),
    whenOff: `${usualWait}`,
    wakes: true,
    ending: 'never',
    endsOn: inDays(now, usualEnd),
    runs: String(usualRuns),
  };
}

function timesIn({ runAt, schedule, limits }: Job, now: number): Partial<LaterDraft> {
  if (!runAt) {
    const { endsAt, mostRuns: most } = limits ?? {};
    return {
      moment: 'repeat',
      schedule: toDraft(schedule),
      ending: endsAt ? 'date' : most ? 'runs' : 'never',
      ...(endsAt ? { endsOn: dateText(new Date(endsAt)) } : {}),
      ...(most ? { runs: String(most) } : {}),
    };
  }
  const at = new Date(runAt);
  if (at.getTime() <= now) return {};
  const clock = formatClock({ hour: at.getHours(), minute: at.getMinutes() });
  return { moment: 'pick', day: dateText(at), clock };
}

export function laterOf(job: Job, now: number): LaterDraft {
  const { text = '', whenAway, waitHours = usualWait, wake = false } = job.parameters.agent ?? {};
  return {
    ...newLater(text, now),
    timeZone: job.timeZone,
    whenOff: whenAway === 'skip' ? 'skip' : `${waitHours}`,
    wakes: wake,
    ...timesIn(job, now),
  };
}

function pickedTime({ day, clock }: LaterDraft, now: number, problems: LaterProblems) {
  const time = parseClock(clock);
  if (!time) {
    problems.clock = 'Enter a time, such as 23:30.';
    return undefined;
  }
  const at = new Date(`${day}T${formatClock(time)}:00`);
  if (at.getTime() <= now) {
    problems.clock = 'This time is over. Pick a later one.';
    return undefined;
  }
  return { runAt: at.toISOString() };
}

function limitsIn({ ending, endsOn, runs }: LaterDraft, now: number, problems: LaterProblems) {
  if (ending === 'date') {
    const date = realDate(endsOn);
    const endsAt = date ? new Date(`${date}T23:59:59`) : undefined;
    if (endsAt && endsAt.getTime() > now) return { endsAt: endsAt.toISOString() };
    problems.endsOn = date ? 'This day is over.' : 'Enter a date, such as 2026-01-31.';
  }
  if (ending === 'runs') {
    const count = /^\d+$/.test(runs.trim()) ? Number(runs) : 0;
    if (count >= 1 && count <= mostRuns) return { mostRuns: count };
    problems.runs = `Enter a number from 1 to ${mostRuns}.`;
  }
  return {};
}

function repeated(draft: LaterDraft, now: number, problems: LaterProblems) {
  const schedule = toExpression(draft.schedule);
  const limits = limitsIn(draft, now, problems);
  if (!draft.timeZone.trim()) problems.timeZone = 'Enter a time zone, such as Europe/London.';
  if ('expression' in schedule) return { schedule: schedule.expression, limits };
  problems[schedule.problem.field] = schedule.problem.message;
  return undefined;
}

function timesOf(
  draft: LaterDraft,
  now: number,
  reset: Date | undefined,
  problems: LaterProblems,
): Times | undefined {
  if (draft.moment === 'repeat') return repeated(draft, now, problems);
  if (draft.moment === 'pick') return pickedTime(draft, now, problems);
  const quick = quickTimes(now, reset).find(({ value }) => value === draft.moment);
  if (quick) return { runAt: quick.at.toISOString() };
  problems.clock = 'This time is over. Pick a later one.';
  return undefined;
}

export function checkLater(draft: LaterDraft, now: number, reset: Date | undefined): Checked {
  const problems: LaterProblems = {};
  if (!draft.text.trim()) problems.text = 'Write what the agent should do.';
  const times = timesOf(draft, now, reset, problems);
  if (!times || Object.keys(problems).length > 0) return { problems };
  const isSkipped = draft.whenOff === 'skip';
  return {
    plan: {
      text: draft.text,
      timeZone: draft.timeZone.trim(),
      times,
      whenAway: isSkipped ? 'skip' : 'wait',
      ...(isSkipped ? {} : { waitHours: Number(draft.whenOff) }),
      wake: draft.wakes,
    },
  };
}

export function promptWith(agent: AgentPrompt, plan: LaterPlan): AgentPrompt {
  const { waitHours: _hours, wake: _wake, ...kept } = agent;
  const { text, whenAway, waitHours, wake } = plan;
  return {
    ...kept,
    text,
    whenAway,
    ...(waitHours ? { waitHours } : {}),
    ...(wake ? { wake } : {}),
  };
}

function minuteOf(time: string): number {
  return Math.floor(Date.parse(time) / 60_000);
}

function isSameTime(job: Job, { times }: LaterPlan): boolean {
  if ('runAt' in times) {
    return job.runAt !== undefined && minuteOf(job.runAt) === minuteOf(times.runAt);
  }
  const { endsAt, mostRuns: most } = job.limits ?? {};
  const isSameEnd =
    endsAt === undefined || times.limits.endsAt === undefined
      ? endsAt === times.limits.endsAt
      : dateText(new Date(endsAt)) === dateText(new Date(times.limits.endsAt));
  return job.schedule === times.schedule && most === times.limits.mostRuns && isSameEnd;
}

export function changesIn(job: Job, plan: LaterPlan): UpdateJobInputBody {
  const before = job.parameters.agent ?? { text: '' };
  const agent = promptWith(before, plan);
  const isSamePrompt =
    before.text === agent.text &&
    before.whenAway === agent.whenAway &&
    before.wake === agent.wake &&
    (before.waitHours ?? usualWait) === (agent.waitHours ?? before.waitHours ?? usualWait);
  return {
    ...(isSamePrompt ? {} : { parameters: { agent } }),
    ...(job.timeZone === plan.timeZone ? {} : { timeZone: plan.timeZone }),
    ...(isSameTime(job, plan) ? {} : plan.times),
    ...(job.over && !job.enabled ? { enabled: true } : {}),
  };
}

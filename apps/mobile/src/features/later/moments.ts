import type { AgentProvider, AgentSession, Job } from '@tsynapse/api';

import { clockOf } from '@/time/format-time';

import { describeSchedule } from '../jobs/schedule/schedule';

const day = 24 * 60 * 60_000;
const afterReset = 60_000;
const daysOffered = 7;
const smallHours = 5;
const full = 100;

const weekdays = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'] as const;

export type Moment = 'tonight' | 'morning' | 'reset' | 'pick' | 'repeat';

type QuickTime = { readonly value: Moment; readonly label: string; readonly at: Date };

export function atClock(now: number, daysLater: number, hours: number, minutes: number): Date {
  const time = new Date(now);
  time.setDate(time.getDate() + daysLater);
  time.setHours(hours, minutes, 0, 0);
  return time;
}

function daysUntil(time: Date, now: number): number {
  const today = new Date(now);
  const from = Date.UTC(today.getFullYear(), today.getMonth(), today.getDate());
  const to = Date.UTC(time.getFullYear(), time.getMonth(), time.getDate());
  return Math.round((to - from) / day);
}

function dayWords(time: Date, now: number): string {
  const ahead = daysUntil(time, now);
  if (ahead === 0) return 'Today';
  if (ahead === 1) return 'Tomorrow';
  const weekday = weekdays[time.getDay()];
  if (ahead > 0 && ahead < daysOffered) return `${weekday}`;
  return `${weekday} ${dateText(time)}`;
}

export function momentWords(at: string | Date, now: number): string {
  const time = new Date(at);
  const isTonight = daysUntil(time, now) === 0 && time.getHours() >= 18;
  return `${isTonight ? 'Tonight' : dayWords(time, now)} ${clockOf(time)}`;
}

export function dateText(time: Date): string {
  const parts = [time.getFullYear(), time.getMonth() + 1, time.getDate()];
  return parts.map((part) => String(part).padStart(2, '0')).join('-');
}

export function coming(now: number): readonly { readonly value: string; readonly label: string }[] {
  return Array.from({ length: daysOffered }, (_, ahead) => {
    const time = atClock(now, ahead, 12, 0);
    return { value: dateText(time), label: dayWords(time, now) };
  });
}

export function resetOf(
  provider: Pick<AgentProvider, 'limits'> | undefined,
  now: number,
  session?: Pick<AgentSession, 'continues' | 'continuesAt'>,
): Date | undefined {
  const limits = (provider?.limits ?? []).flatMap(({ used, resetsAt }) => {
    const at = resetsAt ? Date.parse(resetsAt) : 0;
    return at > now ? [{ used, at }] : [];
  });
  const reached = limits.filter(({ used }) => used >= full).map(({ at }) => at);
  const waits = session?.continues === 'limit' && session.continuesAt;
  if (waits && Date.parse(waits) > now) reached.push(Date.parse(waits));
  if (reached.length > 0) return new Date(Math.max(...reached) + afterReset);
  if (limits.length === 0) return undefined;
  return new Date(Math.min(...limits.map(({ at }) => at)) + afterReset);
}

export function quickTimes(now: number, reset: Date | undefined): readonly QuickTime[] {
  const tonight = atClock(now, 0, 23, 30);
  const isEarly = new Date(now).getHours() < smallHours;
  const morning = atClock(now, isEarly ? 0 : 1, 7, 0);
  const times: QuickTime[] = [];
  if (tonight.getTime() > now) {
    times.push({ value: 'tonight', label: `Tonight ${clockOf(tonight)}`, at: tonight });
  }
  times.push({ value: 'morning', label: momentWords(morning, now), at: morning });
  if (reset) {
    const words = momentWords(reset, now);
    times.push({ value: 'reset', label: `When the limit resets, ${words}`, at: reset });
  }
  return times;
}

export function whenWords({ runAt, schedule }: Pick<Job, 'runAt' | 'schedule'>, now: number) {
  if (runAt) return momentWords(runAt, now);
  return schedule ? describeSchedule(schedule) : 'When you press it';
}

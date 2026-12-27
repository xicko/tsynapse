import {
  readMomentSpan,
  type MomentSpan,
  type QuickSpan,
} from '@tsynapse/ui/dates/moment-span-field';

import { dateText, momentText } from '@/features/later/moments';
import { startOfDay } from '@/time/start-of-day';

const anHour = 60 * 60_000;
const lastOfAMinute = 59_999;

export const dayAgo = (now: number, days: number): string => dateText(startOfDay(now, days));

const today = (now: number): MomentSpan => ({ from: dayAgo(now, 0), until: dayAgo(now, 0) });
const yesterday = (now: number): MomentSpan => ({ from: dayAgo(now, 1), until: dayAgo(now, 1) });
const week = (now: number): MomentSpan => ({ from: dayAgo(now, 6), until: dayAgo(now, 0) });

export const quickRanges = (now: number): readonly QuickSpan[] => [
  { label: 'Last hour', span: { from: momentText(now - anHour) } },
  { label: 'Today', span: today(now) },
  { label: 'Yesterday', span: yesterday(now) },
  { label: '7 days', name: 'Past 7 days', span: week(now) },
];

const named = new Map(Object.entries({ today, yesterday, week }));

export function rangeIn(address: string, now: number): MomentSpan {
  return named.get(address)?.(now) ?? readMomentSpan(address) ?? {};
}

function firstOf(moment: string): number {
  return new Date(moment.includes('T') ? moment : `${moment}T00:00`).getTime();
}

function lastOf(moment: string): number {
  return new Date(moment.includes('T') ? moment : `${moment}T23:59`).getTime() + lastOfAMinute;
}

export function boundsOf({ from, until }: MomentSpan) {
  return {
    ...(from ? { since: new Date(firstOf(from)).toISOString() } : {}),
    ...(until ? { until: new Date(lastOf(until)).toISOString() } : {}),
  };
}

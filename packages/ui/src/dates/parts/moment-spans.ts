import { t } from '@lingui/core/macro';

import { parseClock } from './clock-text';
import { dayInWords, nearDay, parseDay } from './day-text';
import type { DayLimits } from './writings';

export type End = 'from' | 'until';
export type MomentSpan = { readonly [Which in End]?: string | undefined };
export type QuickSpan = {
  readonly label: string;
  readonly name?: string;
  readonly span: MomentSpan;
};

const between = '/';
const momentParts = /^(\d{4}-\d{2}-\d{2})(?:T(\d{2}:\d{2}))?$/;
const firstMinute = '00:00';
const lastMinute = '23:59';

export const dayOf = (moment: string): string => moment.slice(0, 10);
export const clockIn = (moment: string): string | undefined => moment.slice(11) || undefined;

const startOf = (moment: string) => `${dayOf(moment)}T${clockIn(moment) ?? firstMinute}`;
const endOf = (moment: string) => `${dayOf(moment)}T${clockIn(moment) ?? lastMinute}`;

function readMoment(text: string): string | undefined {
  const [, day = '', clock] = momentParts.exec(text) ?? [];
  if (!parseDay(day)) return undefined;
  return clock === undefined || parseClock(clock) === clock ? text : undefined;
}

const isTurned = ({ from, until }: MomentSpan) =>
  from !== undefined && until !== undefined && startOf(from) > endOf(until);

export function momentSpanText({ from = '', until = '' }: MomentSpan): string {
  return from || until ? `${from}${between}${until}` : '';
}

export function readMomentSpan(text: string): MomentSpan | undefined {
  const [first, last, ...rest] = text.split(between);
  if (first === undefined || last === undefined || rest.length > 0) return undefined;
  const [from, until] = [readMoment(first), readMoment(last)];
  if ((first && !from) || (last && !until)) return undefined;
  return isTurned({ from, until }) ? undefined : { from, until };
}

export function limitsOf(end: End, { from, until }: MomentSpan, latest?: string): DayLimits {
  if (end === 'until') return { earliest: from && startOf(from), latest };
  const last = until && endOf(until);
  return { latest: last && (!latest || last < latest) ? last : latest };
}

export function clockLimits(day: string, { earliest, latest }: DayLimits): DayLimits {
  const onThisDay = (limit?: string) =>
    limit && dayOf(limit) === day ? clockIn(limit) : undefined;
  return { earliest: onThisDay(earliest), latest: onThisDay(latest) };
}

export function isOutside(moment: string, { earliest, latest }: DayLimits): boolean {
  const isEarly = earliest !== undefined && moment < earliest;
  return isEarly || (latest !== undefined && moment > latest);
}

export function onDay(day: string, before: string | undefined, limits: DayLimits): string {
  const clock = before && clockIn(before);
  const moment = `${day}T${clock}`;
  return clock && !isOutside(moment, limits) ? moment : day;
}

const nothingChosen = { from: t`Any time`, until: t`Now` } as const satisfies Record<End, string>;

export function endWords(end: End, moment: string | undefined, today: string): string {
  if (!moment) return nothingChosen[end];
  return [nearDay(dayOf(moment), today), clockIn(moment)].filter(Boolean).join(' ');
}

export function saidEnd(end: End, moment: string | undefined): string {
  if (!moment) return nothingChosen[end];
  return [dayInWords(dayOf(moment)), clockIn(moment)].filter(Boolean).join(', ');
}

const insideOfALine = (words: string) =>
  words.replace(/^(?:Today|Yesterday)/, (word) => word.toLowerCase());

export function momentSpanWords({ from, until }: MomentSpan, today: string): string {
  const [first, last] = [endWords('from', from, today), endWords('until', until, today)];
  if (!from) return until ? t`Until ${{ last: insideOfALine(last) }}` : first;
  if (!until) return from === today ? first : t`${first} to now`;
  if (dayOf(from) !== dayOf(until)) return t`${first} to ${{ last: insideOfALine(last) }}`;
  const [start, end] = [clockIn(from), clockIn(until)];
  if (!end) return start ? t`${{ day: nearDay(dayOf(from), today) }} from ${start}` : first;
  return start ? t`${first} to ${{ last: end }}` : t`${first} until ${end}`;
}

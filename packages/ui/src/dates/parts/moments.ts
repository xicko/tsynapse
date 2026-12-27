import { plural, t } from '@lingui/core/macro';
import { parseClock } from './clock-text';
import { monthInWords, parseDay, parseMonth, shortDay, weekdayAndDay } from './day-text';
import type { Writing } from './typed-value';
import type { DayLimits } from './writings';

const beforeTheClock = /^(.+?)(?:,\s*|T|\s+(?:at\s+)?)(\d{1,2}(?:[:.h]\d{2})?\s*(?:am|pm)?)$/i;

export const asMonth: Writing = {
  example: t`Dec 2026`,
  parse: parseMonth,
  shown: (month) => monthInWords(Number(month.slice(0, 4)), Number(month.slice(5, 7))),
};

export const asMoment: Writing = {
  example: t`26 Dec 2026, 07:30`,
  parse: (text) => {
    const [, typedDay = '', typedClock = ''] = beforeTheClock.exec(text.trim()) ?? [];
    const [day, clock] = [parseDay(typedDay), parseClock(typedClock)];
    return day && clock ? `${day}T${clock}` : undefined;
  },
  shown: (moment) => `${shortDay(moment.slice(0, 10))}, ${moment.slice(11, 16)}`,
};

export function outsideMonths({ earliest, latest }: DayLimits) {
  return (month: string): string | undefined => {
    if (earliest && month < earliest.slice(0, 7))
      return t`Not before ${{ earliest: asMonth.shown(earliest) }}`;
    if (latest && month > latest.slice(0, 7))
      return t`Not after ${{ latest: asMonth.shown(latest) }}`;
    return undefined;
  };
}

export function outsideMoments({ earliest, latest }: DayLimits) {
  return (moment: string): string | undefined => {
    if (earliest && moment < earliest)
      return t`Not before ${{ earliest: asMoment.shown(earliest) }}`;
    if (latest && moment > latest) return t`Not after ${{ latest: asMoment.shown(latest) }}`;
    return undefined;
  };
}

const daysOf = (value: string) => value.split(',');

export const countOfDays = (value: string) =>
  plural(daysOf(value).length, { one: '# day', other: '# days' });

const listedDays = 3;

export const asDays: Writing = {
  example: '',
  parse: () => undefined,
  shown: (value) => {
    const days = daysOf(value);
    const listed = days.length > listedDays ? days.slice(0, listedDays - 1) : days;
    const names = listed.map((day, place) => {
      const isSameYear = listed[place + 1]?.slice(0, 4) === day.slice(0, 4);
      return isSameYear ? weekdayAndDay(day) : shortDay(day);
    });
    const first = names.join(', ');
    const more = days.length - listed.length;
    return more > 0 ? t`${first} and ${more} more` : first;
  },
};

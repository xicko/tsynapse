import { CalendarDate, GregorianCalendar, parseDate } from '@internationalized/date';
import { useState } from 'react';

import { locale, type AnyCalendarState } from './keys-in-calendar';
import type { DayLimits } from './writings';

const createCalendar = () => new GregorianCalendar();

export const dateOf = (day: string | undefined) => (day ? parseDate(day) : null);

export function dayNow(): CalendarDate {
  const now = new Date();
  return new CalendarDate(now.getFullYear(), now.getMonth() + 1, now.getDate());
}

type Options = DayLimits & { readonly disabled: boolean; readonly first: string | undefined };

export function calendarOptions({ earliest, latest, disabled, first }: Options) {
  return {
    locale,
    createCalendar,
    firstDayOfWeek: 'mon',
    defaultFocusedValue: dateOf(first) ?? dayNow(),
    minValue: dateOf(earliest),
    maxValue: dateOf(latest),
    isDisabled: disabled,
  } as const;
}

export function useFollowedDay(state: AnyCalendarState, first?: string, last = first) {
  const [followed, setFollowed] = useState(first);
  if (followed === first) return;
  setFollowed(first);
  if (!first || !last) return;
  const shown = state.focusedDate.toString();
  if (shown < first || shown > last) state.setFocusedDate(parseDate(first));
}

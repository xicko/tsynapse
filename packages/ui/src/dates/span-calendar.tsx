import type { CalendarDate } from '@internationalized/date';
import { Platform } from 'react-native';
import { useRangeCalendarState } from 'react-stately/useRangeCalendarState';

import { CalendarFrame } from './parts/calendar-frame';
import { calendarOptions, dateOf, useFollowedDay } from './parts/calendar-options';
import type { DayLook } from './parts/days-of-month';
import type { DateSpan } from './parts/spans';
import type { DayLimits } from './parts/writings';

type SpanCalendarProps = DayLimits & {
  readonly label: string;
  readonly value: DateSpan | undefined;
  readonly disabled?: boolean;
  readonly takesFocus?: boolean;
  readonly onFirstDay?: () => void;
  readonly onChange: (span: DateSpan) => void;
};

type Ends = { readonly start: CalendarDate; readonly end: CalendarDate };

const hasAPointer = Platform.OS === 'web';

function lookInside(ends: Ends | null, day: CalendarDate): DayLook {
  if (!ends) return { chosen: false };
  const [fromFirst, toLast] = [day.compare(ends.start), ends.end.compare(day)];
  if (fromFirst < 0 || toLast < 0) return { chosen: false };
  if (fromFirst === 0) return { chosen: true, span: toLast === 0 ? 'only' : 'first' };
  return toLast === 0 ? { chosen: true, span: 'last' } : { chosen: false, span: 'between' };
}

export function SpanCalendar({
  label,
  value,
  earliest,
  latest,
  disabled = false,
  takesFocus = false,
  onFirstDay,
  onChange,
}: SpanCalendarProps) {
  const [start, end] = [dateOf(value?.first), dateOf(value?.last)];
  const chosen = start && end ? { start, end } : null;
  const state = useRangeCalendarState({
    ...calendarOptions({ earliest, latest, disabled, first: value?.first }),
    value: chosen,
    onChange: (span) => onChange({ first: span.start.toString(), last: span.end.toString() }),
  });
  useFollowedDay(state, value?.first, value?.last);
  const { anchorDate, highlightedRange } = state;
  const onlyFirst = anchorDate && { start: anchorDate, end: anchorDate };
  const ends = anchorDate ? (hasAPointer ? highlightedRange : onlyFirst) : chosen;
  return (
    <CalendarFrame
      label={label}
      state={state}
      disabled={disabled}
      takesFocus={takesFocus}
      lookOf={(day) => lookInside(ends, day)}
      onReach={(day) => state.highlightDate(day)}
      onChoose={(day) => {
        if (!anchorDate) onFirstDay?.();
        state.selectDate(day);
      }}
    />
  );
}

import { isSameDay } from '@internationalized/date';
import { useCalendarState } from 'react-stately/useCalendarState';

import { CalendarFrame } from './calendar-frame';
import { calendarOptions, dateOf, useFollowedDay } from './calendar-options';
import type { DayLimits } from './writings';

export type CalendarProps = DayLimits & {
  readonly label: string;
  readonly value: string | undefined;
  readonly disabled?: boolean;
  readonly takesFocus?: boolean;
  readonly onChange: (day: string) => void;
};

export function DayCalendar({
  label,
  value,
  earliest,
  latest,
  disabled = false,
  takesFocus = false,
  onChange,
}: CalendarProps) {
  const chosen = dateOf(value);
  const state = useCalendarState({
    ...calendarOptions({ earliest, latest, disabled, first: value }),
    value: chosen,
    onChange: (day) => onChange(day.toString()),
  });
  useFollowedDay(state, value);
  return (
    <CalendarFrame
      label={label}
      state={state}
      disabled={disabled}
      takesFocus={takesFocus}
      lookOf={(day) => ({ chosen: chosen !== null && isSameDay(day, chosen) })}
      onChoose={(day) => state.selectDate(day)}
    />
  );
}

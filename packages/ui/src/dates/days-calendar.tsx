import { useCalendarState } from 'react-stately/useCalendarState';

import { CalendarFrame } from './parts/calendar-frame';
import { calendarOptions } from './parts/calendar-options';
import { parseDate, type CalendarDate } from '@internationalized/date';
import type { DayLimits } from './parts/writings';

type DaysCalendarProps = DayLimits & {
  readonly label: string;
  readonly value: readonly string[];
  readonly disabled?: boolean;
  readonly takesFocus?: boolean;
  readonly onChange: (days: readonly string[]) => void;
};

export function DaysCalendar({
  label,
  value,
  earliest,
  latest,
  disabled = false,
  takesFocus = false,
  onChange,
}: DaysCalendarProps) {
  const state = useCalendarState<CalendarDate, 'multiple'>({
    ...calendarOptions({ earliest, latest, disabled, first: value[0] }),
    selectionMode: 'multiple',
    value: value.map((day) => parseDate(day)),
    onChange: (days) => onChange(days.map((day) => day.toString()).sort()),
  });
  return (
    <CalendarFrame
      label={label}
      state={state}
      disabled={disabled}
      takesFocus={takesFocus}
      lookOf={(day) => ({ chosen: value.includes(day.toString()) })}
      onChoose={(day) => state.selectDate(day)}
    />
  );
}

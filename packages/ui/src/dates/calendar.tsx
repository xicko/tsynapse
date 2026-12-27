import {
  CalendarDate,
  GregorianCalendar,
  isSameDay,
  parseDate,
  toCalendarDate,
} from '@internationalized/date';
import { useState } from 'react';
import { useCalendarState } from 'react-stately/useCalendarState';
import { YStack } from 'tamagui';

import { Swap } from '../components/swap';
import { ChoiceGrid } from './parts/choice-grid';
import { monthInWords, shortMonths } from './parts/day-text';
import { DaysOfMonth } from './parts/days-of-month';
import { locale, useKeysInCalendar } from './parts/keys-in-calendar';
import { MonthHead } from './parts/month-head';
import type { DayLimits } from './parts/writings';

type CalendarProps = DayLimits & {
  readonly label: string;
  readonly value: string | undefined;
  readonly disabled?: boolean;
  readonly takesFocus?: boolean;
  readonly onChange: (day: string) => void;
};

const createCalendar = () => new GregorianCalendar();
const dateOf = (day: string | undefined) => (day ? parseDate(day) : null);

function dayNow(): CalendarDate {
  const now = new Date();
  return new CalendarDate(now.getFullYear(), now.getMonth() + 1, now.getDate());
}

export function Calendar({
  label,
  value,
  earliest,
  latest,
  disabled = false,
  takesFocus = false,
  onChange,
}: CalendarProps) {
  const today = dayNow();
  const chosen = dateOf(value);
  const [showsMonths, setShowsMonths] = useState(false);
  const [roomOfDays, setRoomOfDays] = useState(0);
  const state = useCalendarState({
    locale,
    createCalendar,
    firstDayOfWeek: 'mon',
    value: chosen,
    defaultFocusedValue: chosen ?? today,
    minValue: dateOf(earliest),
    maxValue: dateOf(latest),
    isDisabled: disabled,
    onChange: (day) => onChange(toCalendarDate(day).toString()),
  });
  const { keys, focusTheDay } = useKeysInCalendar({ state, showsDays: !showsMonths, takesFocus });
  const [lastValue, setLastValue] = useState(value);
  if (lastValue !== value) {
    setLastValue(value);
    if (chosen) state.setFocusedDate(chosen);
  }

  const { start, end } = state.visibleRange;
  const isOutside = (day: CalendarDate) => state.isInvalid(day);
  const title = showsMonths ? String(start.year) : monthInWords(start.year, start.month);
  const goTo = (month: number) => {
    state.setFocusedDate(state.focusedDate.set({ month }));
    focusTheDay();
    setShowsMonths(false);
  };

  return (
    <YStack gap="$2">
      <MonthHead
        title={title}
        unit={showsMonths ? 'year' : 'month'}
        hasBefore={
          !isOutside((showsMonths ? start.set({ month: 1 }) : start).subtract({ days: 1 }))
        }
        hasAfter={
          !isOutside((showsMonths ? end.set({ month: 12, day: 31 }) : end).add({ days: 1 }))
        }
        disabled={disabled}
        onBefore={() => state.focusPreviousSection(showsMonths)}
        onAfter={() => state.focusNextSection(showsMonths)}
        onTitle={() => setShowsMonths((shows) => !shows)}
      />
      <YStack {...keys}>
        <YStack
          minH={showsMonths ? roomOfDays : undefined}
          onLayout={({ nativeEvent }) => {
            if (!showsMonths) setRoomOfDays(nativeEvent.layout.height);
          }}
        >
          <Swap quick at={showsMonths ? `months of ${start.year}` : start.toString()}>
            {showsMonths ? (
              <ChoiceGrid
                label={`Months of ${start.year}`}
                columns={3}
                chosen={start.month}
                marked={start.year === today.year ? today.month : undefined}
                choices={shortMonths.map((text, place) => {
                  const first = start.set({ month: place + 1, day: 1 });
                  return {
                    value: place + 1,
                    text,
                    said: monthInWords(start.year, place + 1),
                    disabled:
                      disabled ||
                      (isOutside(first) &&
                        isOutside(first.add({ months: 1 }).subtract({ days: 1 }))),
                  };
                })}
                onChoose={goTo}
              />
            ) : (
              <DaysOfMonth
                label={`${label}, ${title}`}
                state={state}
                today={today}
                isChosen={(day) => chosen !== null && isSameDay(day, chosen)}
                onChoose={(day) => state.selectDate(day)}
              />
            )}
          </Swap>
        </YStack>
      </YStack>
    </YStack>
  );
}

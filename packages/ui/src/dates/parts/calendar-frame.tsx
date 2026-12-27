import { isSameDay, type CalendarDate } from '@internationalized/date';
import { t } from '@lingui/core/macro';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { Swap } from '../../components/swap';
import { monthAndYear, shortMonths } from '../names';
import { dayNow } from './calendar-options';
import { monthInWords } from './day-text';
import { DaysOfMonth, type DayLook } from './days-of-month';
import { KeptRoom } from './kept-room';
import { useKeysInCalendar, type AnyCalendarState } from './keys-in-calendar';
import { MonthHead } from './month-head';
import { MonthsOfYear } from './months-of-year';

type CalendarFrameProps = {
  readonly label: string;
  readonly state: AnyCalendarState;
  readonly disabled: boolean;
  readonly takesFocus: boolean;
  readonly lookOf: (day: CalendarDate) => DayLook;
  readonly onReach?: (day: CalendarDate) => void;
  readonly onChoose: (day: CalendarDate) => void;
};

export function CalendarFrame({
  label,
  state,
  disabled,
  takesFocus,
  lookOf,
  onReach,
  onChoose,
}: CalendarFrameProps) {
  const [showsMonths, setShowsMonths] = useState(false);
  const { keys, focusTheDay } = useKeysInCalendar({ state, showsDays: !showsMonths, takesFocus });
  const { start, end } = state.visibleRange;
  const isInside = (day: CalendarDate) => !state.isInvalid(day);
  const dayBefore = (showsMonths ? start.set({ month: 1 }) : start).subtract({ days: 1 });
  const dayAfter = (showsMonths ? end.set({ month: 12, day: 31 }) : end).add({ days: 1 });
  const title = showsMonths ? String(start.year) : monthInWords(start.year, start.month);

  return (
    <YStack gap="$2">
      <MonthHead
        title={title}
        short={showsMonths ? title : monthAndYear(shortMonths[start.month - 1] ?? '', start.year)}
        unit={showsMonths ? 'year' : 'month'}
        hasBefore={isInside(dayBefore)}
        hasAfter={isInside(dayAfter)}
        disabled={disabled}
        onBefore={() => state.focusPreviousSection(showsMonths)}
        onAfter={() => state.focusNextSection(showsMonths)}
        onTitle={() => setShowsMonths((shows) => !shows)}
      />
      <YStack {...keys}>
        <KeptRoom>
          <Swap quick at={showsMonths ? `months of ${start.year}` : start.toString()}>
            {showsMonths ? (
              <MonthsOfYear
                label={t`Months of ${{ year: start.year }}`}
                year={start.year}
                chosen={start.toString()}
                earliest={state.minValue?.toString()}
                latest={state.maxValue?.toString()}
                disabled={disabled}
                onChoose={(month) => {
                  state.setFocusedDate(state.focusedDate.set({ month: Number(month.slice(5, 7)) }));
                  focusTheDay();
                  setShowsMonths(false);
                }}
              />
            ) : (
              <DaysOfMonth
                label={`${label}, ${title}`}
                state={state}
                today={dayNow()}
                lookOf={lookOf}
                onReach={onReach}
                onChoose={(day) => {
                  if (!isSameDay(day, state.focusedDate)) state.setFocusedDate(day);
                  onChoose(day);
                }}
              />
            )}
          </Swap>
        </KeptRoom>
      </YStack>
    </YStack>
  );
}
